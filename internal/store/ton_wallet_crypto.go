package store

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"golang.org/x/crypto/pbkdf2"
)

const (
	// WalletTrampolineCodeB64 is the canonical TON rev00 wallet trampoline contract BOC
	// from i582/wallet-engine (code hash 9149ae51c1e4689710cebf7830297b16acfbadb363a920a537893e7ffeeca768).
	WalletTrampolineCodeB64 = "te6ccgEBAQEAGgAAMP8AIJgh10mDCLnyQN+Ahfgz0O0eIO1T2Q=="
	// WalletSubwalletIDDefault is WALLET_SUBWALLET_ID_DEFAULT on mainnet (0x7FFF7F11).
	WalletSubwalletIDDefault uint32 = 0x7FFF7F11
)

var (
	bip39IndexOnce sync.Once
	bip39WordIndex map[string]uint16

	walletCodeOnce sync.Once
	walletCodeHash [32]byte
	walletCodeDep  uint16
	walletCodeErr  error
)

func getBIP39IndexMap() map[string]uint16 {
	bip39IndexOnce.Do(func() {
		m := make(map[string]uint16, len(bip39Wordlist))
		for i, w := range bip39Wordlist {
			m[w] = uint16(i)
		}
		bip39WordIndex = m
	})
	return bip39WordIndex
}

// Mnemonic12FromEntropy encodes 16 random bytes with a 4-bit SHA-256 checksum
// into a standard 12-word BIP-39 mnemonic phrase.
func Mnemonic12FromEntropy(entropy []byte) (string, error) {
	if len(entropy) != 16 {
		return "", fmt.Errorf("mnemonic entropy must be 16 bytes, got %d", len(entropy))
	}
	sum := sha256.Sum256(entropy)
	buf := make([]byte, 17)
	copy(buf[:16], entropy)
	buf[16] = sum[0] & 0xf0

	words := make([]string, 12)
	for i := 0; i < 12; i++ {
		bitOff := i * 11
		var idx uint16
		for b := 0; b < 11; b++ {
			pos := bitOff + b
			bit := (buf[pos/8] >> (7 - (pos % 8))) & 1
			idx = (idx << 1) | uint16(bit)
		}
		words[i] = bip39Wordlist[idx]
	}
	return strings.Join(words, " "), nil
}

// DeterministicRotationMnemonic12 returns a deterministic valid 12-word BIP-39
// mnemonic for initial wallet provisioning of userID.
func DeterministicRotationMnemonic12(userID int64) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("margelet-rotation-mnemonic-v1:%d", userID)))
	phrase, err := Mnemonic12FromEntropy(sum[:16])
	if err != nil {
		// Unreachable since sum[:16] is always 16 bytes.
		panic(err)
	}
	return phrase
}

// RandomRotationMnemonic12 returns a fresh CSPRNG-backed 12-word BIP-39 mnemonic.
func RandomRotationMnemonic12() (string, error) {
	entropy := make([]byte, 16)
	if _, err := rand.Read(entropy); err != nil {
		return "", err
	}
	return Mnemonic12FromEntropy(entropy)
}

// ValidateMnemonic validates that phrase contains 12 or 24 valid BIP-39 words
// (and verifies the 4-bit checksum when len == 12).
func ValidateMnemonic(phrase string) bool {
	words := strings.Fields(strings.ToLower(strings.TrimSpace(phrase)))
	if len(words) != 12 && len(words) != 24 {
		return false
	}
	idxMap := getBIP39IndexMap()
	indices := make([]uint16, len(words))
	for i, w := range words {
		idx, ok := idxMap[w]
		if !ok {
			return false
		}
		indices[i] = idx
	}
	if len(words) == 24 {
		return true
	}
	buf := make([]byte, 17)
	for i, idx := range indices {
		bitOff := i * 11
		for b := 0; b < 11; b++ {
			pos := bitOff + b
			if (idx>>(10-b))&1 != 0 {
				buf[pos/8] |= 1 << (7 - (pos % 8))
			}
		}
	}
	sum := sha256.Sum256(buf[:16])
	return (buf[16] & 0xf0) == (sum[0] & 0xf0)
}

// DeriveRotationHalfKey implements TEP-0003 §3.3 / i582/wallet-engine Rotation
// BIP-39 PBKDF2-HMAC-SHA512("mnemonic", 2048) followed by SLIP-0010 Ed25519
// derivation along path m/44'/607'/0'.
func DeriveRotationHalfKey(mnemonic string) (seed32 [32]byte, pub ed25519.PublicKey, priv ed25519.PrivateKey, err error) {
	words := strings.Fields(strings.TrimSpace(mnemonic))
	if len(words) != 12 && len(words) != 24 {
		return seed32, nil, nil, fmt.Errorf("expected 12 or 24 mnemonic words, got %d", len(words))
	}
	normalized := strings.Join(words, " ")
	masterSeed := pbkdf2.Key([]byte(normalized), []byte("mnemonic"), 2048, 64, sha512.New)

	mac := hmac.New(sha512.New, []byte("ed25519 seed"))
	mac.Write(masterSeed)
	iBytes := mac.Sum(nil)
	k := slices.Clone(iBytes[:32])
	c := slices.Clone(iBytes[32:64])

	var buf [37]byte
	for _, index := range []uint32{44, 607, 0} {
		buf[0] = 0x00
		copy(buf[1:33], k)
		binary.BigEndian.PutUint32(buf[33:37], index|0x80000000)

		childMac := hmac.New(sha512.New, c)
		childMac.Write(buf[:])
		childI := childMac.Sum(nil)
		k = slices.Clone(childI[:32])
		c = slices.Clone(childI[32:64])
	}

	copy(seed32[:], k)
	priv = ed25519.NewKeyFromSeed(seed32[:])
	pub = priv.Public().(ed25519.PublicKey)
	return seed32, pub, priv, nil
}

func readBEUint(b []byte) uint64 {
	var v uint64
	for _, x := range b {
		v = (v << 8) | uint64(x)
	}
	return v
}

// DecodeBOCRootHash parses a TON Bag-of-Cells (magic 0xb5ee9c72) base64 string
// and returns the TVM level-0 representation hash and depth of its first root cell.
func DecodeBOCRootHash(b64 string) ([32]byte, uint16, error) {
	var zero [32]byte
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil {
		return zero, 0, err
	}
	if len(raw) < 10 || raw[0] != 0xb5 || raw[1] != 0xee || raw[2] != 0x9c || raw[3] != 0x72 {
		return zero, 0, errors.New("invalid BOC magic")
	}
	flags := raw[4]
	hasIdx := (flags & 0x80) != 0
	hasCRC32 := (flags & 0x40) != 0
	sizeBytes := int(flags & 0x07)
	offBytes := int(raw[5])
	if sizeBytes < 1 || sizeBytes > 4 || offBytes < 1 || offBytes > 8 {
		return zero, 0, fmt.Errorf("unsupported BOC size=%d off=%d", sizeBytes, offBytes)
	}
	off := 6
	need := 3*sizeBytes + offBytes
	if off+need > len(raw) {
		return zero, 0, errors.New("truncated BOC header")
	}
	cells := int(readBEUint(raw[off : off+sizeBytes]))
	off += sizeBytes
	roots := int(readBEUint(raw[off : off+sizeBytes]))
	off += sizeBytes
	_ = readBEUint(raw[off : off+sizeBytes]) // absent
	off += sizeBytes
	totCellsSize := int(readBEUint(raw[off : off+offBytes]))
	off += offBytes

	if cells < 1 || roots < 1 || off+roots*sizeBytes > len(raw) {
		return zero, 0, errors.New("invalid BOC counts")
	}
	root0 := int(readBEUint(raw[off : off+sizeBytes]))
	off += roots * sizeBytes
	if root0 < 0 || root0 >= cells {
		return zero, 0, errors.New("root index out of range")
	}
	if hasIdx {
		if off+cells*offBytes > len(raw) {
			return zero, 0, errors.New("truncated BOC index")
		}
		off += cells * offBytes
	}
	endCells := off + totCellsSize
	if hasCRC32 {
		if endCells+4 > len(raw) {
			return zero, 0, errors.New("truncated BOC CRC32")
		}
	} else if endCells > len(raw) {
		return zero, 0, errors.New("truncated BOC cell payload")
	}

	type parsedCell struct {
		d1   byte
		d2   byte
		data []byte
		refs []int
	}
	parsed := make([]parsedCell, cells)
	p := off
	for i := 0; i < cells; i++ {
		if p+2 > endCells {
			return zero, 0, errors.New("truncated cell descriptors")
		}
		d1 := raw[p]
		d2 := raw[p+1]
		p += 2
		if (d1 & 0x10) != 0 {
			return zero, 0, errors.New("stored cell hashes not supported")
		}
		refsCnt := int(d1 & 0x07)
		if refsCnt > 4 {
			return zero, 0, fmt.Errorf("invalid cell refs count %d", refsCnt)
		}
		dataLen := int(d2>>1) + int(d2&1)
		if p+dataLen+refsCnt*sizeBytes > endCells {
			return zero, 0, errors.New("truncated cell body")
		}
		dataSlice := raw[p : p+dataLen]
		p += dataLen
		var refs []int
		if refsCnt > 0 {
			refs = make([]int, refsCnt)
			for r := 0; r < refsCnt; r++ {
				idx := int(readBEUint(raw[p : p+sizeBytes]))
				p += sizeBytes
				if idx <= i || idx >= cells {
					return zero, 0, fmt.Errorf("invalid child cell index %d from parent %d", idx, i)
				}
				refs[r] = idx
			}
		}
		parsed[i] = parsedCell{d1: d1, d2: d2, data: dataSlice, refs: refs}
	}

	hashes := make([][32]byte, cells)
	depths := make([]uint16, cells)
	for i := cells - 1; i >= 0; i-- {
		c := parsed[i]
		var maxDepth uint16
		for _, r := range c.refs {
			if depths[r]+1 > maxDepth {
				maxDepth = depths[r] + 1
			}
		}
		depths[i] = maxDepth
		repr := make([]byte, 0, 2+len(c.data)+len(c.refs)*34)
		repr = append(repr, c.d1&0x1f, c.d2)
		repr = append(repr, c.data...)
		for _, r := range c.refs {
			var db [2]byte
			binary.BigEndian.PutUint16(db[:], depths[r])
			repr = append(repr, db[:]...)
		}
		for _, r := range c.refs {
			repr = append(repr, hashes[r][:]...)
		}
		hashes[i] = sha256.Sum256(repr)
	}
	return hashes[root0], depths[root0], nil
}

// DecodeWalletTrampolineCodeHash returns the TVM representation hash and depth
// of the canonical TON rev00 wallet trampoline contract code cell.
func DecodeWalletTrampolineCodeHash() ([32]byte, uint16, error) {
	walletCodeOnce.Do(func() {
		walletCodeHash, walletCodeDep, walletCodeErr = DecodeBOCRootHash(WalletTrampolineCodeB64)
	})
	return walletCodeHash, walletCodeDep, walletCodeErr
}

// WalletTrampolineCodeHashB64 returns the base64 representation hash of the
// canonical TON rev00 wallet trampoline code cell.
func WalletTrampolineCodeHashB64() string {
	codeHash, _, err := DecodeWalletTrampolineCodeHash()
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(codeHash[:])
}

func buildWalletRev00DataCell(seqno uint32, anchorPub []byte) ([41]byte, [43]byte, [32]byte) {
	var dataCell [41]byte
	dataCell[0] = 0x00 // rev 0
	binary.BigEndian.PutUint32(dataCell[1:5], seqno)
	binary.BigEndian.PutUint32(dataCell[5:9], WalletSubwalletIDDefault)
	copy(dataCell[9:41], anchorPub)

	var dataRepr [43]byte
	dataRepr[0] = 0x00 // d1: 0 refs, ordinary, level 0
	dataRepr[1] = 0x52 // d2: 328 bits -> floor(41) + ceil(41) = 82 = 0x52
	copy(dataRepr[2:], dataCell[:])
	dataHash := sha256.Sum256(dataRepr[:])
	return dataCell, dataRepr, dataHash
}

// BuildWalletRev00DataBOC encodes the canonical TON rev00 wallet data cell for
// the given seqno and 32-byte anchor Ed25519 public key into a single-cell
// standard BOC and returns both base64 BOC and base64 representation hash.
func BuildWalletRev00DataBOC(seqno uint32, pubKey []byte) (bocB64 string, hashB64 string, err error) {
	if len(pubKey) != ed25519.PublicKeySize {
		return "", "", fmt.Errorf("anchor public key must be 32 bytes, got %d", len(pubKey))
	}
	_, dataRepr, dataHash := buildWalletRev00DataCell(seqno, pubKey)

	// Single-cell standard TON BOC (magic 0xb5ee9c72, size_bytes=1, off_bytes=1).
	var boc [11 + 43]byte
	binary.BigEndian.PutUint32(boc[0:4], 0xb5ee9c72)
	boc[4] = 0x01 // flags=0, size_bytes=1
	boc[5] = 0x01 // off_bytes=1
	boc[6] = 1    // cells=1
	boc[7] = 1    // roots=1
	boc[8] = 0    // absent=0
	boc[9] = byte(len(dataRepr))
	boc[10] = 0 // root[0]=0
	copy(boc[11:], dataRepr[:])

	return base64.StdEncoding.EncodeToString(boc[:]), base64.StdEncoding.EncodeToString(dataHash[:]), nil
}

// DeriveWalletRev00Address derives the canonical TON Wallet rev00 (trampoline)
// non-bounceable friendly (UQ...) and raw (0:<hex>) addresses for a 32-byte
// anchor Ed25519 public key using WALLET_SUBWALLET_ID_DEFAULT.
func DeriveWalletRev00Address(anchorPub []byte) (uq string, raw string, err error) {
	if len(anchorPub) != ed25519.PublicKeySize {
		return "", "", fmt.Errorf("anchor public key must be 32 bytes, got %d", len(anchorPub))
	}
	codeHash, codeDepth, err := DecodeWalletTrampolineCodeHash()
	if err != nil {
		return "", "", err
	}

	_, _, dataHash := buildWalletRev00DataCell(0, anchorPub)

	var stateInitRepr [71]byte
	stateInitRepr[0] = 0x02 // d1: 2 refs, ordinary, level 0
	stateInitRepr[1] = 0x01 // d2: 5 bits (split_depth=0, special=0, code=Just, data=Just, lib=Nothing)
	stateInitRepr[2] = 0x34 // 0b00110_100
	binary.BigEndian.PutUint16(stateInitRepr[3:5], codeDepth)
	binary.BigEndian.PutUint16(stateInitRepr[5:7], 0) // dataDepth = 0
	copy(stateInitRepr[7:39], codeHash[:])
	copy(stateInitRepr[39:71], dataHash[:])

	stateInitHash := sha256.Sum256(stateInitRepr[:])
	raw = "0:" + hex.EncodeToString(stateInitHash[:])
	uq = encodeFriendlyTONAddress(0x51, 0, stateInitHash[:])
	return uq, raw, nil
}
