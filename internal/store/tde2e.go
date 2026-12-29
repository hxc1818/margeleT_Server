package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"golang.org/x/crypto/curve25519"
)

const (
	// WalletSeedLength is the fixed byte width used by Telegram Desktop/Android
	// when XOR-splitting and reconstructing wallet recovery phrases (space-padded).
	WalletSeedLength = 215

	// DecryptedKeyPartTLID is TL constructor mnemonic.decryptedKeyPart#8b90dd08.
	DecryptedKeyPartTLID uint32 = 0x8b90dd08
)

var ed25519Prime = func() *big.Int {
	p := new(big.Int).Lsh(big.NewInt(1), 255)
	return p.Sub(p, big.NewInt(19))
}()

// Ed25519ToX25519Private derives the clamped X25519 private scalar from an
// Ed25519 32-byte seed (or 64-byte crypto/ed25519 private key) matching libsodium/TDLib.
func Ed25519ToX25519Private(edSeedOrPriv []byte) ([32]byte, error) {
	var out [32]byte
	if len(edSeedOrPriv) != ed25519.SeedSize && len(edSeedOrPriv) != ed25519.PrivateKeySize {
		return out, fmt.Errorf("expected 32-byte seed or 64-byte private key, got %d", len(edSeedOrPriv))
	}
	h := sha512.Sum512(edSeedOrPriv[:ed25519.SeedSize])
	copy(out[:], h[:32])
	out[0] &= 248
	out[31] &= 127
	out[31] |= 64
	return out, nil
}

// Ed25519ToX25519Public maps a 32-byte compressed Ed25519 Edwards public key y
// to its birationally equivalent Montgomery X25519 coordinate u = (1+y)/(1-y) mod (2^255-19).
func Ed25519ToX25519Public(edPub []byte) ([32]byte, error) {
	var out [32]byte
	if len(edPub) != ed25519.PublicKeySize {
		return out, fmt.Errorf("expected 32-byte Ed25519 public key, got %d", len(edPub))
	}
	var le [32]byte
	copy(le[:], edPub)
	le[31] &= 0x7f

	var be [32]byte
	for i := 0; i < 32; i++ {
		be[i] = le[31-i]
	}
	y := new(big.Int).SetBytes(be[:])

	num := new(big.Int).Add(big.NewInt(1), y)
	num.Mod(num, ed25519Prime)

	den := new(big.Int).Sub(big.NewInt(1), y)
	den.Mod(den, ed25519Prime)
	denInv := new(big.Int).ModInverse(den, ed25519Prime)
	if denInv == nil {
		return out, errors.New("degenerate Ed25519 public key (y == 1)")
	}

	u := new(big.Int).Mul(num, denInv)
	u.Mod(u, ed25519Prime)

	var uBE [32]byte
	u.FillBytes(uBE[:])
	for i := 0; i < 32; i++ {
		out[i] = uBE[31-i]
	}
	return out, nil
}

// TdE2ESharedSecret computes the 32-byte tde2e symmetric ECDH secret:
// HMAC-SHA512(key="tde2e_shared_secret", msg=X25519(priv, pub))[:32].
func TdE2ESharedSecret(privSeedOrKey, peerEdPub []byte) ([32]byte, error) {
	var secret [32]byte
	xPriv, err := Ed25519ToX25519Private(privSeedOrKey)
	if err != nil {
		return secret, err
	}
	xPub, err := Ed25519ToX25519Public(peerEdPub)
	if err != nil {
		return secret, err
	}
	xShared, err := curve25519.X25519(xPriv[:], xPub[:])
	if err != nil {
		return secret, err
	}
	mac := hmac.New(sha512.New, []byte("tde2e_shared_secret"))
	mac.Write(xShared)
	sum := mac.Sum(nil)
	copy(secret[:], sum[:32])
	return secret, nil
}

// TdE2EEncryptForOne encrypts plaintext with TDLib tde2e MessageEncryption::encrypt_data
// (min_padding=16, empty additional_data).
func TdE2EEncryptForOne(secret [32]byte, plaintext []byte) ([]byte, error) {
	padLen := ((16 + 15 + len(plaintext)) & ^15) - len(plaintext)
	padded := make([]byte, padLen+len(plaintext))
	if _, err := rand.Read(padded[:padLen]); err != nil {
		return nil, err
	}
	padded[0] = byte(padLen)
	copy(padded[padLen:], plaintext)

	exp := hmac.New(sha512.New, secret[:])
	exp.Write([]byte("tde2e_encrypt_data"))
	large := exp.Sum(nil)
	encSecret := large[:32]
	hmacSecret := large[32:64]

	mac := hmac.New(sha256.New, hmacSecret)
	mac.Write(padded)
	mac.Write([]byte{0, 0, 0, 0}) // additional_data.size() == 0 (int32 LE)
	msgID := mac.Sum(nil)[:16]

	kivMac := hmac.New(sha512.New, encSecret)
	kivMac.Write(msgID)
	keyIV := kivMac.Sum(nil)

	block, err := aes.NewCipher(keyIV[:32])
	if err != nil {
		return nil, err
	}
	out := make([]byte, 16+len(padded))
	copy(out[:16], msgID)
	cipher.NewCBCEncrypter(block, keyIV[32:48]).CryptBlocks(out[16:], padded)
	return out, nil
}

// TdE2EDecryptForOne decrypts and authenticates a TDLib tde2e MessageEncryption ciphertext
// produced with empty additional_data.
func TdE2EDecryptForOne(secret [32]byte, encrypted []byte) ([]byte, error) {
	if len(encrypted) < 32 || len(encrypted)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("invalid tde2e ciphertext length %d", len(encrypted))
	}

	exp := hmac.New(sha512.New, secret[:])
	exp.Write([]byte("tde2e_encrypt_data"))
	large := exp.Sum(nil)
	encSecret := large[:32]
	hmacSecret := large[32:64]

	msgID := encrypted[:16]
	ciphertext := encrypted[16:]

	kivMac := hmac.New(sha512.New, encSecret)
	kivMac.Write(msgID)
	keyIV := kivMac.Sum(nil)

	block, err := aes.NewCipher(keyIV[:32])
	if err != nil {
		return nil, err
	}
	padded := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, keyIV[32:48]).CryptBlocks(padded, ciphertext)

	mac := hmac.New(sha256.New, hmacSecret)
	mac.Write(padded)
	mac.Write([]byte{0, 0, 0, 0})
	expectedID := mac.Sum(nil)[:16]
	if subtle.ConstantTimeCompare(expectedID, msgID) != 1 {
		return nil, errors.New("tde2e msg_id HMAC verification failed")
	}

	padLen := int(padded[0])
	if padLen < 16 || padLen > len(padded) {
		return nil, fmt.Errorf("invalid tde2e padding prefix %d", padLen)
	}
	return padded[padLen:], nil
}

func marshalDecryptedKeyPart(share []byte) []byte {
	var hdr [4]byte
	binary.LittleEndian.PutUint32(hdr[:], DecryptedKeyPartTLID)

	n := len(share)
	var out []byte
	if n < 254 {
		pad := (4 - ((1 + n) & 3)) & 3
		out = make([]byte, 4+1+n+pad)
		copy(out[:4], hdr[:])
		out[4] = byte(n)
		copy(out[5:], share)
	} else {
		pad := (4 - ((4 + n) & 3)) & 3
		out = make([]byte, 4+4+n+pad)
		copy(out[:4], hdr[:])
		out[4] = 254
		out[5] = byte(n)
		out[6] = byte(n >> 8)
		out[7] = byte(n >> 16)
		copy(out[8:], share)
	}
	return out
}

func unmarshalDecryptedKeyPart(plain []byte) ([]byte, error) {
	if len(plain) < 8 || len(plain)%4 != 0 {
		return nil, fmt.Errorf("invalid decryptedKeyPart TL length %d", len(plain))
	}
	if binary.LittleEndian.Uint32(plain[:4]) != DecryptedKeyPartTLID {
		return nil, errors.New("unexpected TL constructor in decryptedKeyPart")
	}
	off := 4
	var length int
	var totalBytes int
	if plain[off] < 254 {
		length = int(plain[off])
		off++
		totalBytes = 1 + length
	} else if plain[off] == 254 {
		if off+4 > len(plain) {
			return nil, errors.New("truncated extended TL bytes length")
		}
		length = int(plain[off+1]) | (int(plain[off+2]) << 8) | (int(plain[off+3]) << 16)
		off += 4
		totalBytes = 4 + length
	} else {
		return nil, errors.New("invalid TL bytes prefix 255")
	}
	pad := (4 - (totalBytes & 3)) & 3
	if off+length+pad != len(plain) {
		return nil, fmt.Errorf("decryptedKeyPart trailing data: off=%d len=%d pad=%d total=%d", off, length, pad, len(plain))
	}
	out := make([]byte, length)
	copy(out, plain[off:off+length])
	return out, nil
}

// SealWalletPhrasePart encrypts share for holderEdPub using an ephemeral Ed25519 key
// pair and tde2e, returning ephemeralPub[32] || TdE2EEncryptForOne(TL(decryptedKeyPart)).
func SealWalletPhrasePart(holderEdPub []byte, share []byte) ([]byte, error) {
	var ephSeed [ed25519.SeedSize]byte
	if _, err := rand.Read(ephSeed[:]); err != nil {
		return nil, err
	}
	ephPriv := ed25519.NewKeyFromSeed(ephSeed[:])
	ephPub := ephPriv.Public().(ed25519.PublicKey)

	secret, err := TdE2ESharedSecret(ephSeed[:], holderEdPub)
	if err != nil {
		return nil, err
	}
	cipherBytes, err := TdE2EEncryptForOne(secret, marshalDecryptedKeyPart(share))
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(ephPub)+len(cipherBytes))
	copy(out[:len(ephPub)], ephPub)
	copy(out[len(ephPub):], cipherBytes)
	return out, nil
}

// OpenWalletPhrasePart opens a sealed holder share using holderEdSeedOrPriv and
// unwraps mnemonic.decryptedKeyPart#8b90dd08.
func OpenWalletPhrasePart(holderEdSeedOrPriv []byte, sealed []byte) ([]byte, error) {
	if len(sealed) <= ed25519.PublicKeySize+16 {
		return nil, fmt.Errorf("sealed share too short (%d bytes)", len(sealed))
	}
	ephPub := sealed[:ed25519.PublicKeySize]
	enc := sealed[ed25519.PublicKeySize:]
	secret, err := TdE2ESharedSecret(holderEdSeedOrPriv, ephPub)
	if err != nil {
		return nil, err
	}
	plain, err := TdE2EDecryptForOne(secret, enc)
	if err != nil {
		return nil, err
	}
	return unmarshalDecryptedKeyPart(plain)
}

// FormatWalletPhraseSeed215 normalizes mnemonic words with single spaces and
// right-pads with ASCII spaces to the 215-byte wallet seed width.
func FormatWalletPhraseSeed215(mnemonic string) ([]byte, error) {
	joined := strings.Join(strings.Fields(strings.TrimSpace(mnemonic)), " ")
	if joined == "" || len(joined) > WalletSeedLength {
		return nil, fmt.Errorf("invalid mnemonic length %d (must be 1..%d)", len(joined), WalletSeedLength)
	}
	seed := make([]byte, WalletSeedLength)
	for i := range seed {
		seed[i] = ' '
	}
	copy(seed, joined)
	return seed, nil
}

// SplitWalletSeedXOR splits seed into count shares whose bitwise XOR equals seed.
func SplitWalletSeedXOR(seed []byte, count int) ([][]byte, error) {
	if count < 2 || len(seed) == 0 {
		return nil, fmt.Errorf("invalid XOR split parameters: count=%d len=%d", count, len(seed))
	}
	shares := make([][]byte, count)
	last := make([]byte, len(seed))
	copy(last, seed)
	for i := 0; i < count-1; i++ {
		share := make([]byte, len(seed))
		if _, err := rand.Read(share); err != nil {
			return nil, err
		}
		for j := range seed {
			last[j] ^= share[j]
		}
		shares[i] = share
	}
	shares[count-1] = last
	return shares, nil
}

// CombineWalletSeedXOR XOR-combines shares of equal length into the original seed.
func CombineWalletSeedXOR(shares [][]byte) ([]byte, error) {
	if len(shares) == 0 || len(shares[0]) == 0 {
		return nil, errors.New("no shares to combine")
	}
	n := len(shares[0])
	out := make([]byte, n)
	for idx, s := range shares {
		if len(s) != n {
			return nil, fmt.Errorf("share %d length %d != %d", idx, len(s), n)
		}
		for i := 0; i < n; i++ {
			out[i] ^= s[i]
		}
	}
	return out, nil
}
