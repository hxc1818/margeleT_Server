package store

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"math/bits"
	"strings"
	"testing"

	"golang.org/x/crypto/curve25519"
)

func TestFormatTONAddress(t *testing.T) {
	addr := FormatTONAddress(1000002)
	if len(addr) != 48 {
		t.Fatalf("expected 48-char TON address, got %d (%q)", len(addr), addr)
	}
	if !strings.HasPrefix(addr, "UQ") {
		t.Fatalf("expected non-bounceable UQ prefix, got %q", addr)
	}
	raw, err := base64.RawURLEncoding.DecodeString(addr)
	if err != nil {
		t.Fatalf("invalid base64url: %v", err)
	}
	if len(raw) != 36 {
		t.Fatalf("expected 36 decoded bytes, got %d", len(raw))
	}
	if raw[0] != 0x51 || raw[1] != 0x00 {
		t.Fatalf("unexpected tag/workchain: 0x%02x 0x%02x", raw[0], raw[1])
	}
	gotCRC := binary.BigEndian.Uint16(raw[34:36])
	wantCRC := crc16CCITT(raw[:34])
	if gotCRC != wantCRC {
		t.Fatalf("CRC16 mismatch: got 0x%04x, want 0x%04x", gotCRC, wantCRC)
	}
	pub := FormatTONPublicKey(1000002)
	if len(pub) != 32 || isAllZero(pub) {
		t.Fatalf("expected non-zero 32-byte Ed25519 pubkey, got len=%d", len(pub))
	}

	rawAddr := FormatTONAddressRaw(1000002)
	if !strings.HasPrefix(rawAddr, "0:") || len(rawAddr) != 66 {
		t.Fatalf("unexpected raw TON address %q", rawAddr)
	}
	eqAddr := FormatTONAddressBounceable("margelet-pool")
	if !strings.HasPrefix(eqAddr, "EQ") || len(eqAddr) != 48 {
		t.Fatalf("unexpected EQ bounceable address %q", eqAddr)
	}

	normRaw, normUQ, ok := NormalizeTONAddress(rawAddr)
	if !ok || normRaw != rawAddr || normUQ != addr {
		t.Fatalf("NormalizeTONAddress(raw) got ok=%v raw=%q uq=%q", ok, normRaw, normUQ)
	}
	// Flipping bounceable tag from 0x51 ('UQ') -> 0x11 ('EQ') preserves canonical checksum & normalizes back to same UQ.
	normRaw2, normUQ2, ok2 := NormalizeTONAddress(eqAddr)
	if !ok2 || !strings.HasPrefix(normRaw2, "0:") || !strings.HasPrefix(normUQ2, "UQ") {
		t.Fatalf("NormalizeTONAddress(EQ) got ok=%v raw=%q uq=%q", ok2, normRaw2, normUQ2)
	}
	if _, _, badOK := NormalizeTONAddress("UQ_invalid_checksum_000"); badOK {
		t.Fatalf("expected invalid checksum TON address to fail normalization")
	}

	boc := BuildTestTransferBOC(addr, 2_500_000_000)
	destUQ, amt, hashHex, bocOK := ParseTONTransferBOC(boc)
	if !bocOK || destUQ != addr || amt != 2_500_000_000 || len(hashHex) != 64 {
		t.Fatalf("ParseTONTransferBOC mismatch: ok=%v dest=%q amt=%d hash=%q", bocOK, destUQ, amt, hashHex)
	}
}

func TestRotationWalletCryptoAndVectors(t *testing.T) {
	codeHash, codeDepth, err := DecodeWalletTrampolineCodeHash()
	if err != nil {
		t.Fatalf("DecodeWalletTrampolineCodeHash failed: %v", err)
	}
	if codeDepth != 0 {
		t.Fatalf("expected codeDepth 0, got %d", codeDepth)
	}
	const wantCodeHash = "9149ae51c1e4689710cebf7830297b16acfbadb363a920a537893e7ffeeca768"
	if got := hex.EncodeToString(codeHash[:]); got != wantCodeHash {
		t.Fatalf("trampoline code hash = %s, want %s", got, wantCodeHash)
	}

	// i582/wallet-engine vector #1: abandon ... about
	seed1, pub1, _, err := DeriveRotationHalfKey("abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about")
	if err != nil {
		t.Fatalf("DeriveRotationHalfKey(vector1) failed: %v", err)
	}
	if got := hex.EncodeToString(seed1[:]); got != "b477ef5ed17fb8a2b8faddd7a9835a227243a82c70b190c7af4896155aa7df9f" {
		t.Fatalf("vector1 seed = %s", got)
	}
	if got := hex.EncodeToString(pub1); got != "7952e94118f34607c75e23258dd9220d66ccac5a3ee074125c25068e8107bfbf" {
		t.Fatalf("vector1 pub = %s", got)
	}

	// i582/wallet-engine vector #2: zoo ... wrong
	_, pub2, _, err := DeriveRotationHalfKey("zoo zoo zoo zoo zoo zoo zoo zoo zoo zoo zoo wrong")
	if err != nil {
		t.Fatalf("DeriveRotationHalfKey(vector2) failed: %v", err)
	}
	if got := hex.EncodeToString(pub2); got != "5d6320a0546c2df0908f0477e1ade79226faf854d041548f846b58872de5213e" {
		t.Fatalf("vector2 pub = %s", got)
	}

	uq1, raw1, err := DeriveWalletRev00Address(pub1)
	if err != nil {
		t.Fatalf("DeriveWalletRev00Address failed: %v", err)
	}
	if !strings.HasPrefix(uq1, "UQ") || len(uq1) != 48 || !strings.HasPrefix(raw1, "0:") || len(raw1) != 66 {
		t.Fatalf("unexpected rev00 addresses uq=%q raw=%q", uq1, raw1)
	}
	normRaw, normUQ, ok := NormalizeTONAddress(uq1)
	if !ok || normRaw != raw1 || normUQ != uq1 {
		t.Fatalf("NormalizeTONAddress(rev00) mismatch ok=%v raw=%q uq=%q", ok, normRaw, normUQ)
	}

	det := DeterministicRotationMnemonic12(1000002)
	if !ValidateMnemonic(det) || len(strings.Fields(det)) != 12 {
		t.Fatalf("DeterministicRotationMnemonic12 invalid: %q", det)
	}
	rnd, err := RandomRotationMnemonic12()
	if err != nil || !ValidateMnemonic(rnd) {
		t.Fatalf("RandomRotationMnemonic12 invalid: err=%v phrase=%q", err, rnd)
	}
	if ValidateMnemonic("abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon") {
		t.Fatalf("expected invalid checksum mnemonic to fail validation")
	}
}

func TestTdE2EAndPhraseSharesRoundTrip(t *testing.T) {
	var seedA, seedB [ed25519.SeedSize]byte
	if _, err := rand.Read(seedA[:]); err != nil {
		t.Fatal(err)
	}
	if _, err := rand.Read(seedB[:]); err != nil {
		t.Fatal(err)
	}
	pubA := ed25519.NewKeyFromSeed(seedA[:]).Public().(ed25519.PublicKey)
	pubB := ed25519.NewKeyFromSeed(seedB[:]).Public().(ed25519.PublicKey)

	// Verify birational map matches scalar multiplication on Curve25519 basepoint.
	xPrivA, err := Ed25519ToX25519Private(seedA[:])
	if err != nil {
		t.Fatal(err)
	}
	xPubA, err := Ed25519ToX25519Public(pubA)
	if err != nil {
		t.Fatal(err)
	}
	derivedXPubA, err := curve25519.X25519(xPrivA[:], curve25519.Basepoint)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(xPubA[:], derivedXPubA) {
		t.Fatalf("Ed25519->X25519 public mismatch:\n  got:  %x\n  want: %x", xPubA, derivedXPubA)
	}

	secAB, err := TdE2ESharedSecret(seedA[:], pubB)
	if err != nil {
		t.Fatal(err)
	}
	secBA, err := TdE2ESharedSecret(seedB[:], pubA)
	if err != nil {
		t.Fatal(err)
	}
	if secAB != secBA {
		t.Fatalf("shared secret mismatch AB vs BA")
	}

	phrase := DeterministicRotationMnemonic12(42)
	seed215, err := FormatWalletPhraseSeed215(phrase)
	if err != nil || len(seed215) != WalletSeedLength {
		t.Fatalf("FormatWalletPhraseSeed215 err=%v len=%d", err, len(seed215))
	}
	parts, err := SplitWalletSeedXOR(seed215, 3)
	if err != nil {
		t.Fatal(err)
	}

	var holderSeeds [3][ed25519.SeedSize]byte
	var opened [][]byte
	for i := 0; i < 3; i++ {
		if _, err := rand.Read(holderSeeds[i][:]); err != nil {
			t.Fatal(err)
		}
		hPub := ed25519.NewKeyFromSeed(holderSeeds[i][:]).Public().(ed25519.PublicKey)
		sealed, err := SealWalletPhrasePart(hPub, parts[i])
		if err != nil {
			t.Fatalf("SealWalletPhrasePart[%d] failed: %v", i, err)
		}
		// Corrupting a byte must fail HMAC authentication.
		corrupt := bytes.Clone(sealed)
		corrupt[len(corrupt)-1] ^= 0xff
		if _, derr := OpenWalletPhrasePart(holderSeeds[i][:], corrupt); derr == nil {
			t.Fatalf("expected corrupted ciphertext to fail authentication")
		}
		plainPart, err := OpenWalletPhrasePart(holderSeeds[i][:], sealed)
		if err != nil {
			t.Fatalf("OpenWalletPhrasePart[%d] failed: %v", i, err)
		}
		opened = append(opened, plainPart)
	}

	combined, err := CombineWalletSeedXOR(opened)
	if err != nil {
		t.Fatal(err)
	}
	gotPhrase := strings.TrimSpace(string(combined))
	if gotPhrase != phrase {
		t.Fatalf("reconstructed phrase = %q, want %q", gotPhrase, phrase)
	}
}

func TestParseTONTransferBOCMultiCellRev00(t *testing.T) {
	// Extract the single-cell payload from BuildTestTransferBOC and wrap it inside a 2-cell BOC
	// (cell 0: signed rev00 external body with ref -> cell 1: internal_message_relaxed transfer).
	destUQ, _, err := DeriveWalletRev00Address(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	const wantAmount = int64(50_000_000_000)
	single := BuildTestTransferBOC(destUQ, wantAmount)
	// single header is 12 bytes, remaining is cell1 (d1=0x00, d2, data...).
	cell1 := single[12:]

	// cell0: 1 ref -> child 1, 64 bytes of dummy signature + header
	sig := make([]byte, 64)
	for i := range sig {
		sig[i] = byte(i + 1)
	}
	cell0 := append([]byte{0x01, byte(len(sig) * 2)}, sig...)
	cell0 = append(cell0, 0x01) // ref[0] = cell 1

	totSize := len(cell0) + len(cell1)
	var hdr [12]byte
	binary.BigEndian.PutUint32(hdr[0:4], 0xb5ee9c72)
	hdr[4] = 0x01 // size_bytes = 1
	hdr[5] = 0x02 // off_bytes = 2
	hdr[6] = 2    // cells = 2
	hdr[7] = 1    // roots = 1
	hdr[8] = 0    // absent = 0
	binary.BigEndian.PutUint16(hdr[9:11], uint16(totSize))
	hdr[11] = 0 // root = 0

	var multi []byte
	multi = append(multi, hdr[:]...)
	multi = append(multi, cell0...)
	multi = append(multi, cell1...)

	gotDest, gotAmt, gotHash, ok := ParseTONTransferBOC(multi)
	if !ok || gotDest != destUQ || gotAmt != wantAmount || len(gotHash) != 64 {
		t.Fatalf("ParseTONTransferBOC(multi-cell) got ok=%v dest=%q (want %q) amt=%d (want %d) hash=%q",
			ok, gotDest, destUQ, gotAmt, wantAmount, gotHash)
	}
}

func TestBuildWalletRev00DataBOC(t *testing.T) {
	pub := make([]byte, 32)
	for i := range pub {
		pub[i] = byte(i + 1)
	}
	if codeHash := WalletTrampolineCodeHashB64(); codeHash == "" {
		t.Fatal("WalletTrampolineCodeHashB64 returned empty string")
	}
	bocB64, hashB64, err := BuildWalletRev00DataBOC(42, pub)
	if err != nil {
		t.Fatalf("BuildWalletRev00DataBOC: %v", err)
	}
	if bocB64 == "" || hashB64 == "" {
		t.Fatalf("expected non-empty boc/hash, got %q / %q", bocB64, hashB64)
	}
	decodedHash, depth, err := DecodeBOCRootHash(bocB64)
	if err != nil {
		t.Fatalf("DecodeBOCRootHash(dataBOC): %v", err)
	}
	if depth != 0 {
		t.Fatalf("expected depth=0, got %d", depth)
	}
	if got := base64.StdEncoding.EncodeToString(decodedHash[:]); got != hashB64 {
		t.Fatalf("data hash mismatch: %s vs %s", got, hashB64)
	}
}

func TestParseTONTransferBOCPrioritizesStartZeroOverSignatureFalsePositive(t *testing.T) {
	destUQ, _, err := DeriveWalletRev00Address(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	decoyUQ, _, err := DeriveWalletRev00Address(bytesRepeatByte(0xAB, 32))
	if err != nil {
		t.Fatal(err)
	}
	const wantAmount = int64(12_345_678_900)
	realSingle := BuildTestTransferBOC(destUQ, wantAmount)
	cell1 := realSingle[12:]

	decoySingle := BuildTestTransferBOC(decoyUQ, 999_000_000)
	decoyPayload := decoySingle[14:] // strip d1, d2 of single-cell BOC
	// Put a 5-byte prefix + decoy payload into cell0 (making false-positive match at non-zero bit offset in signature cell).
	sig := append([]byte{0xFF, 0xAA, 0xBB, 0xCC, 0xDD}, decoyPayload...)
	cell0 := append([]byte{0x01, byte(len(sig) * 2)}, sig...)
	cell0 = append(cell0, 0x01) // ref -> cell1

	totSize := len(cell0) + len(cell1)
	var hdr [12]byte
	binary.BigEndian.PutUint32(hdr[0:4], 0xb5ee9c72)
	hdr[4] = 0x01
	hdr[5] = 0x02
	hdr[6] = 2
	hdr[7] = 1
	hdr[8] = 0
	binary.BigEndian.PutUint16(hdr[9:11], uint16(totSize))
	hdr[11] = 0

	var multi []byte
	multi = append(multi, hdr[:]...)
	multi = append(multi, cell0...)
	multi = append(multi, cell1...)

	gotDest, gotAmt, _, ok := ParseTONTransferBOC(multi)
	if !ok || gotDest != destUQ || gotAmt != wantAmount {
		t.Fatalf("expected real cell1 transfer (%s, %d), got ok=%v dest=%q amt=%d", destUQ, wantAmount, ok, gotDest, gotAmt)
	}
}

func buildStrictMessageRelaxedCell(destUQ string, amountNano int64) []byte {
	b, _ := base64.RawURLEncoding.DecodeString(destUQ)
	wc := b[1]
	destHash := b[2:34]
	var bitBuf []byte
	var cur byte
	var curBits int
	pushBit := func(bit uint64) {
		cur = (cur << 1) | byte(bit&1)
		curBits++
		if curBits == 8 {
			bitBuf = append(bitBuf, cur)
			cur = 0
			curBits = 0
		}
	}
	pushBits := func(val uint64, n int) {
		for i := n - 1; i >= 0; i-- {
			pushBit((val >> i) & 1)
		}
	}
	// int_msg_info$0, ihr_disabled=1, bounce=1, bounced=0, src=addr_none$00
	pushBits(0b011000, 6)
	// dest = addr_std$10, anycast=0, wc, 256-bit hash
	pushBits(0b100, 3)
	pushBits(uint64(wc), 8)
	for _, x := range destHash {
		pushBits(uint64(x), 8)
	}
	// value:Coins (50_000_000_000 = 5 bytes)
	amt := uint64(amountNano)
	gb := (bits.Len64(amt) + 7) / 8
	if gb == 0 {
		gb = 1
	}
	pushBits(uint64(gb), 4)
	pushBits(amt, gb*8)
	// extra_currencies=0(1), ihr_fee=0(4), fwd_fee=0(4), created_lt=0(64), created_at=0(32)
	pushBit(0)
	pushBits(0, 4)
	pushBits(0, 4)
	pushBits(0, 64)
	pushBits(0, 32)
	// init=0(1), body=0(1)
	pushBit(0)
	pushBit(0)
	padded := false
	if curBits > 0 {
		padded = true
		pushBit(1)
		for curBits != 0 {
			pushBit(0)
		}
	}
	d2 := byte(len(bitBuf) * 2)
	if padded {
		d2--
	}
	return append([]byte{0x00, d2}, bitBuf...)
}

func TestParseTONTransferBOCStrictMessageRelaxedAndBodyHash(t *testing.T) {
	destUQ, _, err := DeriveWalletRev00Address(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	senderUQ, _, err := DeriveWalletRev00Address(bytesRepeatByte(0x22, 32))
	if err != nil {
		t.Fatal(err)
	}
	senderRaw, _ := base64.RawURLEncoding.DecodeString(senderUQ)
	senderHash := senderRaw[2:34]

	// Build ext_in_msg_info$10 || addr_none$00 || addr_std$10(wc=0,senderHash) || import_fee=0(4) || hasInit=1(^Cell) || body=1(^Cell)
	var rBuf []byte
	var cur byte
	var cb int
	pBit := func(bit uint64) {
		cur = (cur << 1) | byte(bit&1)
		cb++
		if cb == 8 {
			rBuf = append(rBuf, cur)
			cur = 0
			cb = 0
		}
	}
	pBits := func(val uint64, n int) {
		for i := n - 1; i >= 0; i-- {
			pBit((val >> i) & 1)
		}
	}
	pBits(0b1000100, 7) // ext_in_msg_info$10 + src=addr_none$00 + dst=addr_std$10 + anycast=0
	pBits(0, 8)
	for _, x := range senderHash {
		pBits(uint64(x), 8)
	}
	pBits(0, 4)         // import_fee=0
	pBit(1)             // hasInit=1
	pBit(1)             // init=^StateInit
	pBit(1)             // body=^Body
	padded := cb > 0
	if cb > 0 {
		pBit(1)
		for cb != 0 {
			pBit(0)
		}
	}
	rd2 := byte(len(rBuf) * 2)
	if padded {
		rd2--
	}
	// cell0 refs: cell1(stateInit decoy), cell2(ext body with 64-byte sig + bogus bytes that look huge)
	cell0 := append([]byte{0x02, rd2}, rBuf...)
	cell0 = append(cell0, 1, 2)

	// cell1: StateInit decoy
	statePayload := bytesRepeatByte(0x11, 36)
	cell1 := append([]byte{0x00, byte(len(statePayload) * 2)}, statePayload...)

	// cell2: wallet external signed body -> contains 64-byte signature matching a huge bogus amount in heuristic pass + ref to cell3 (OutList/MessageRelaxed)
	decoySingle := BuildTestTransferBOC(destUQ, 900_000_000_000_000) // huge 900k GRAM at offset 0 of cell2
	cell2Data := append([]byte(nil), decoySingle[14:]...)
	cell2 := append([]byte{0x01, decoySingle[13]}, cell2Data...)
	cell2 = append(cell2, 3)

	// cell3: strict MessageRelaxed for exact 50 GRAM
	const wantNano = int64(50_000_000_000)
	cell3 := buildStrictMessageRelaxedCell(destUQ, wantNano)

	totSize := len(cell0) + len(cell1) + len(cell2) + len(cell3)
	var hdr [12]byte
	binary.BigEndian.PutUint32(hdr[0:4], 0xb5ee9c72)
	hdr[4] = 0x01
	hdr[5] = 0x02
	hdr[6] = 4
	hdr[7] = 1
	hdr[8] = 0
	binary.BigEndian.PutUint16(hdr[9:11], uint16(totSize))
	hdr[11] = 0

	var boc []byte
	boc = append(boc, hdr[:]...)
	boc = append(boc, cell0...)
	boc = append(boc, cell1...)
	boc = append(boc, cell2...)
	boc = append(boc, cell3...)

	gotDest, gotAmt, _, ok := ParseTONTransferBOC(boc)
	if !ok || gotDest != destUQ || gotAmt != wantNano {
		t.Fatalf("Pass 0 strict MessageRelaxed failed: ok=%v dest=%q (want %q) amt=%d (want %d)", ok, gotDest, destUQ, gotAmt, wantNano)
	}

	bodyHashB64, okBH := ComputeTONMessageBodyHashB64(boc)
	if !okBH || bodyHashB64 == "" {
		t.Fatalf("ComputeTONMessageBodyHashB64 failed: ok=%v hash=%q", okBH, bodyHashB64)
	}
	cells, _, _ := parseBOCCells(boc)
	hashes, _ := computeCellReprHashes(cells)
	wantHashB64 := base64.StdEncoding.EncodeToString(hashes[2][:])
	if bodyHashB64 != wantHashB64 {
		t.Fatalf("body hash mismatch: got %s, want %s", bodyHashB64, wantHashB64)
	}
}

func TestComputeTONMessageBodyHashB64InternalMessage(t *testing.T) {
	destUQ, _, err := DeriveWalletRev00Address(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	// Construct a strict internal message (int_msg_info$0) with body in ref cell1.
	relaxed := buildStrictMessageRelaxedCell(destUQ, 25_000_000_000)
	// Patch ref flag (body=^Cell at last bit) and add 1 ref pointing to cell1.
	relaxed[0] |= 0x01 // refsCount = 1
	// Toggle body=1 (last data bit before stop bit): in buildStrictMessageRelaxedCell, body=0 bit is at d2-derived bit before stop-bit.
	// Build explicitly cleanly with body=^Cell -> cell1:
	destRaw, _ := base64.RawURLEncoding.DecodeString(destUQ)
	destHash := destRaw[2:34]
	var buf []byte
	var cur byte
	var cb int
	pushBit := func(bit uint64) {
		cur = (cur << 1) | byte(bit&1)
		cb++
		if cb == 8 {
			buf = append(buf, cur)
			cur = 0
			cb = 0
		}
	}
	pushBits := func(val uint64, n int) {
		for i := n - 1; i >= 0; i-- {
			pushBit((val >> i) & 1)
		}
	}
	pushBits(0b011000, 6)
	pushBits(0b100, 3)
	pushBits(0, 8)
	for _, x := range destHash {
		pushBits(uint64(x), 8)
	}
	pushBits(5, 4)
	pushBits(25_000_000_000, 40)
	pushBit(0)      // extra_currencies
	pushBits(0, 4)  // ihr_fee
	pushBits(0, 4)  // fwd_fee
	pushBits(0, 64) // created_lt
	pushBits(0, 32) // created_at
	pushBit(0)      // init = none
	pushBit(1)      // body = right(^Cell)
	padded := cb > 0
	if cb > 0 {
		pushBit(1)
		for cb != 0 {
			pushBit(0)
		}
	}
	d2 := byte(len(buf) * 2)
	if padded {
		d2--
	}
	cell0 := append([]byte{0x01, d2}, buf...)
	cell0 = append(cell0, 1)

	bodyPayload := []byte{0xca, 0xfe, 0xba, 0xbe}
	cell1 := append([]byte{0x00, byte(len(bodyPayload) * 2)}, bodyPayload...)
	_ = relaxed

	totSize := len(cell0) + len(cell1)
	var hdr [12]byte
	binary.BigEndian.PutUint32(hdr[0:4], 0xb5ee9c72)
	hdr[4] = 0x01
	hdr[5] = 0x02
	hdr[6] = 2
	hdr[7] = 1
	hdr[8] = 0
	binary.BigEndian.PutUint16(hdr[9:11], uint16(totSize))
	hdr[11] = 0
	boc := append(hdr[:], cell0...)
	boc = append(boc, cell1...)

	gotHash, ok := ComputeTONMessageBodyHashB64(boc)
	if !ok || gotHash == "" {
		t.Fatalf("ComputeTONMessageBodyHashB64(int_msg_info$0) returned ok=%v hash=%q", ok, gotHash)
	}
	cells, _, _ := parseBOCCells(boc)
	hashes, _ := computeCellReprHashes(cells)
	wantHash := base64.StdEncoding.EncodeToString(hashes[1][:])
	if gotHash != wantHash {
		t.Fatalf("internal body hash mismatch: got %s, want %s", gotHash, wantHash)
	}
}

func bytesRepeatByte(b byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}
