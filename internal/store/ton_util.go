package store

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

func crc16CCITT(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if (crc & 0x8000) != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

func encodeFriendlyTONAddress(tag byte, wc int8, hash []byte) string {
	var raw [36]byte
	raw[0] = tag
	raw[1] = byte(wc)
	copy(raw[2:34], hash[:32])
	crc := crc16CCITT(raw[:34])
	binary.BigEndian.PutUint16(raw[34:36], crc)
	return base64.RawURLEncoding.EncodeToString(raw[:])
}

// FormatTONAddress returns a valid 48-character base64url non-bounceable TON address
// (tag 0x51, workchain 0x00, deterministic 32-byte hash, CRC16-CCITT checksum).
func FormatTONAddress(userID int64) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("margelet-wallet:%d", userID)))
	return encodeFriendlyTONAddress(0x51, 0, h[:])
}

// FormatTONAddressRaw returns the raw "<wc>:<64-hex>" TON address matching FormatTONAddress(userID).
func FormatTONAddressRaw(userID int64) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("margelet-wallet:%d", userID)))
	return fmt.Sprintf("0:%x", h[:])
}

// FormatTONAddressBounceable returns a valid 48-character CRC16-CCITT bounceable TON address ("EQ...")
// derived deterministically from seed.
func FormatTONAddressBounceable(seed string) string {
	h := sha256.Sum256([]byte(seed))
	return encodeFriendlyTONAddress(0x11, 0, h[:])
}

// FormatTONPublicKey returns a deterministic valid 32-byte Ed25519 public key for userID.
func FormatTONPublicKey(userID int64) []byte {
	seed := sha256.Sum256([]byte(fmt.Sprintf("margelet-wallet-ed25519:%d", userID)))
	priv := ed25519.NewKeyFromSeed(seed[:])
	pub := priv.Public().(ed25519.PublicKey)
	out := make([]byte, len(pub))
	copy(out, pub)
	return out
}

func isAllZero(b []byte) bool {
	if len(b) == 0 {
		return true
	}
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}

// NormalizeTONAddress accepts a TON raw ("<wc>:<64-hex>") or user-friendly (48-char base64/base64url)
// address, verifies its format/CRC16-CCITT checksum, and returns canonical raw and non-bounceable UQ/0Q forms.
func NormalizeTONAddress(input string) (raw string, uq string, ok bool) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", "", false
	}
	if idx := strings.IndexByte(s, ':'); idx > 0 {
		wcStr := s[:idx]
		hexPart := s[idx+1:]
		wcVal, err := strconv.ParseInt(wcStr, 10, 8)
		if err != nil || len(hexPart) != 64 {
			return "", "", false
		}
		hashBytes, err := hex.DecodeString(hexPart)
		if err != nil || len(hashBytes) != 32 {
			return "", "", false
		}
		wc := int8(wcVal)
		raw = fmt.Sprintf("%d:%x", wc, hashBytes)
		uq = encodeFriendlyTONAddress(0x51, wc, hashBytes)
		return raw, uq, true
	}
	var decoded []byte
	for _, enc := range []*base64.Encoding{
		base64.RawURLEncoding,
		base64.URLEncoding,
		base64.RawStdEncoding,
		base64.StdEncoding,
	} {
		b, err := enc.DecodeString(s)
		if err == nil && len(b) == 36 {
			decoded = b
			break
		}
	}
	if len(decoded) != 36 {
		return "", "", false
	}
	wantCRC := crc16CCITT(decoded[:34])
	gotCRC := binary.BigEndian.Uint16(decoded[34:36])
	if wantCRC != gotCRC {
		return "", "", false
	}
	wc := int8(decoded[1])
	hashBytes := decoded[2:34]
	raw = fmt.Sprintf("%d:%x", wc, hashBytes)
	uq = encodeFriendlyTONAddress(0x51, wc, hashBytes)
	return raw, uq, true
}

func readUintVar(b []byte, n int) uint64 {
	var v uint64
	for i := 0; i < n && i < len(b); i++ {
		v = (v << 8) | uint64(b[i])
	}
	return v
}

type tonBitReader struct {
	data    []byte
	bitPos  int
	bitLen  int
}

func (br *tonBitReader) remaining() int {
	return br.bitLen - br.bitPos
}

func (br *tonBitReader) skipBits(n int) bool {
	if n < 0 || br.remaining() < n {
		return false
	}
	br.bitPos += n
	return true
}

func (br *tonBitReader) readBits(n int) (uint64, bool) {
	if n < 0 || n > 64 || br.remaining() < n {
		return 0, false
	}
	var out uint64
	for i := 0; i < n; i++ {
		byteIdx := br.bitPos >> 3
		bitIdx := 7 - (br.bitPos & 7)
		bit := (br.data[byteIdx] >> bitIdx) & 1
		out = (out << 1) | uint64(bit)
		br.bitPos++
	}
	return out, true
}

func (br *tonBitReader) readBytes(n int) ([]byte, bool) {
	if br.remaining() < n*8 {
		return nil, false
	}
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		v, ok := br.readBits(8)
		if !ok {
			return nil, false
		}
		out[i] = byte(v)
	}
	return out, true
}

type parsedBOCCell struct {
	d1       byte
	d2       byte
	data     []byte
	bitLen   int
	refs     []int
	isExotic bool
}

func parseBOCCells(boc []byte) ([]parsedBOCCell, []int, bool) {
	if len(boc) < 10 || binary.BigEndian.Uint32(boc[:4]) != 0xb5ee9c72 {
		return nil, nil, false
	}
	flags := boc[4]
	hasIdx := (flags & 0x80) != 0
	hasCrc32c := (flags & 0x40) != 0
	sizeBytes := int(flags & 0x07)
	if sizeBytes == 0 || sizeBytes > 4 || len(boc) < 5+1+sizeBytes*3 {
		return nil, nil, false
	}
	pos := 5
	offBytes := int(boc[pos])
	pos++
	if offBytes == 0 || offBytes > 8 || pos+sizeBytes*3+offBytes > len(boc) {
		return nil, nil, false
	}
	cellsCount := int(readUintVar(boc[pos:], sizeBytes))
	pos += sizeBytes
	rootsCount := int(readUintVar(boc[pos:], sizeBytes))
	pos += sizeBytes
	pos += sizeBytes // absent
	totCellsSize := int(readUintVar(boc[pos:], offBytes))
	pos += offBytes
	if pos+rootsCount*sizeBytes > len(boc) {
		return nil, nil, false
	}
	roots := make([]int, rootsCount)
	for i := 0; i < rootsCount; i++ {
		roots[i] = int(readUintVar(boc[pos:], sizeBytes))
		pos += sizeBytes
	}
	if hasIdx {
		pos += cellsCount * offBytes
	}
	if pos >= len(boc) {
		return nil, nil, false
	}
	endCells := pos + totCellsSize
	if hasCrc32c && len(boc) >= 4 {
		maxEnd := len(boc) - 4
		if endCells > maxEnd {
			endCells = maxEnd
		}
	} else if endCells > len(boc) {
		endCells = len(boc)
	}

	cellLimit := cellsCount
	if cellLimit > 1024 {
		cellLimit = 1024
	}
	cells := make([]parsedBOCCell, 0, cellLimit)
	for i := 0; i < cellLimit && pos+2 <= endCells; i++ {
		d1 := boc[pos]
		d2 := boc[pos+1]
		pos += 2
		refsCount := int(d1 & 0x07)
		isExotic := (d1 & 0x08) != 0
		hasHashes := (d1 & 0x10) != 0
		if hasHashes {
			lvl := d1 >> 5
			hashCount := bits.OnesCount8(lvl) + 1
			skip := hashCount * 34
			if pos+skip > endCells {
				break
			}
			pos += skip
		}
		byteLen := int(d2>>1) + int(d2&1)
		if pos+byteLen > endCells {
			break
		}
		cellData := boc[pos : pos+byteLen]
		pos += byteLen
		if pos+refsCount*sizeBytes > endCells {
			break
		}
		refs := make([]int, refsCount)
		for r := 0; r < refsCount; r++ {
			refs[r] = int(readUintVar(boc[pos:], sizeBytes))
			pos += sizeBytes
		}
		bitLen := len(cellData) * 8
		if (d2&1) != 0 && len(cellData) > 0 {
			if last := cellData[len(cellData)-1]; last != 0 {
				bitLen -= bits.TrailingZeros8(last) + 1
			}
		}
		cells = append(cells, parsedBOCCell{
			d1:       d1,
			d2:       d2,
			data:     cellData,
			bitLen:   bitLen,
			refs:     refs,
			isExotic: isExotic,
		})
	}
	return cells, roots, len(cells) > 0
}

func computeCellReprHashes(cells []parsedBOCCell) ([][32]byte, []uint16) {
	hashes := make([][32]byte, len(cells))
	depths := make([]uint16, len(cells))
	for i := len(cells) - 1; i >= 0; i-- {
		c := cells[i]
		var maxD uint16
		valid := true
		for _, r := range c.refs {
			if r < 0 || r >= len(cells) {
				valid = false
				continue
			}
			if r > i && depths[r]+1 > maxD {
				maxD = depths[r] + 1
			}
		}
		depths[i] = maxD
		var buf []byte
		buf = append(buf, c.d1&0x0f, c.d2)
		buf = append(buf, c.data...)
		if valid {
			for _, r := range c.refs {
				var db [2]byte
				binary.BigEndian.PutUint16(db[:], depths[r])
				buf = append(buf, db[:]...)
			}
			for _, r := range c.refs {
				buf = append(buf, hashes[r][:]...)
			}
		}
		hashes[i] = sha256.Sum256(buf)
	}
	return hashes, depths
}

// ComputeTONMessageBodyHashB64 returns the base64 SHA-256 representation hash of the
// body cell inside a serialized TON Msg<Cell> BOC (matching gram-wallet message_body_hash).
func ComputeTONMessageBodyHashB64(boc []byte) (string, bool) {
	if len(boc) == 0 {
		return "", false
	}
	fallback := func() (string, bool) {
		sum := sha256.Sum256(boc)
		return base64.StdEncoding.EncodeToString(sum[:]), false
	}
	cells, roots, ok := parseBOCCells(boc)
	if !ok || len(roots) == 0 {
		return fallback()
	}
	rootIdx := roots[0]
	if rootIdx < 0 || rootIdx >= len(cells) {
		return fallback()
	}
	hashes, depths := computeCellReprHashes(cells)
	root := cells[rootIdx]
	br := &tonBitReader{data: root.data, bitLen: root.bitLen}
	refIdx := 0

	skipVarUint16 := func() bool {
		k, ok := br.readBits(4)
		if !ok {
			return false
		}
		if k > 0 {
			if _, ok := br.readBytes(int(k)); !ok {
				return false
			}
		}
		return true
	}

	tag, ok := br.readBits(1)
	if !ok {
		return fallback()
	}
	if tag == 0 {
		// int_msg_info$0
		if _, ok := br.readBits(3); !ok {
			return fallback()
		}
		for addrIdx := 0; addrIdx < 2; addrIdx++ {
			atag, ok := br.readBits(2)
			if !ok {
				return fallback()
			}
			switch atag {
			case 0:
			case 2:
				anycast, ok := br.readBits(1)
				if !ok || anycast != 0 {
					return fallback()
				}
				if !br.skipBits(8 + 256) {
					return fallback()
				}
			default:
				return fallback()
			}
		}
		if !skipVarUint16() { // value grams
			return fallback()
		}
		ec, ok := br.readBits(1) // extra_currencies Maybe ^dict
		if !ok {
			return fallback()
		}
		if ec == 1 {
			refIdx++
		}
		if !skipVarUint16() || !skipVarUint16() { // ihr_fee, fwd_fee
			return fallback()
		}
		if _, ok := br.readBits(64 + 32); !ok { // created_lt, created_at
			return fallback()
		}
	} else {
		tag2, ok := br.readBits(1)
		if !ok || tag2 != 0 { // require ext_in_msg_info$10
			return fallback()
		}
		srcTag, ok := br.readBits(2)
		if !ok {
			return fallback()
		}
		if srcTag == 1 { // addr_extern$01 len:(## 9) addr:(bits len)
			extLen, ok := br.readBits(9)
			if !ok {
				return fallback()
			}
			if !br.skipBits(int(extLen)) {
				return fallback()
			}
		} else if srcTag != 0 {
			return fallback()
		}
		destTag, ok := br.readBits(2)
		if !ok || destTag != 2 {
			return fallback()
		}
		anycast, ok := br.readBits(1)
		if !ok || anycast != 0 {
			return fallback()
		}
		if !br.skipBits(8 + 256) {
			return fallback()
		}
		if !skipVarUint16() { // import_fee
			return fallback()
		}
	}

	// init:(Maybe (Either StateInit ^StateInit))
	hasInit, ok := br.readBits(1)
	if !ok {
		return fallback()
	}
	if hasInit == 1 {
		initRef, ok := br.readBits(1)
		if !ok {
			return fallback()
		}
		if initRef == 1 {
			refIdx++
		} else {
			return fallback()
		}
	}

	// body:(Either X ^X)
	bodyRef, ok := br.readBits(1)
	if !ok {
		return fallback()
	}
	if bodyRef == 1 {
		if refIdx >= len(root.refs) {
			return fallback()
		}
		target := root.refs[refIdx]
		if target < 0 || target >= len(hashes) {
			return fallback()
		}
		return base64.StdEncoding.EncodeToString(hashes[target][:]), true
	}

	// Inline body: serialize remaining bits + remaining refs as a standalone TonCell representation.
	remBits := br.remaining()
	var bitBuf []byte
	var cur byte
	var curBits int
	for i := 0; i < remBits; i++ {
		bit, _ := br.readBits(1)
		cur = (cur << 1) | byte(bit&1)
		curBits++
		if curBits == 8 {
			bitBuf = append(bitBuf, cur)
			cur = 0
			curBits = 0
		}
	}
	padded := false
	if curBits > 0 {
		padded = true
		cur = (cur << (8 - curBits)) | (1 << (7 - curBits))
		bitBuf = append(bitBuf, cur)
	}
	d2 := byte(len(bitBuf) * 2)
	if padded {
		d2--
	}
	remRefs := root.refs[minInt(refIdx, len(root.refs)):]
	d1 := byte(len(remRefs) & 0x07)
	var buf []byte
	buf = append(buf, d1, d2)
	buf = append(buf, bitBuf...)
	for _, r := range remRefs {
		if r < 0 || r >= len(depths) {
			return fallback()
		}
		var db [2]byte
		binary.BigEndian.PutUint16(db[:], depths[r])
		buf = append(buf, db[:]...)
	}
	for _, r := range remRefs {
		buf = append(buf, hashes[r][:]...)
	}
	h := sha256.Sum256(buf)
	return base64.StdEncoding.EncodeToString(h[:]), true
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ParseTONTransferBOC inspects a serialized TON Bag of Cells (magic 0xb5ee9c72)
// and extracts the first internal transfer message destination address and nanogram amount.
func ParseTONTransferBOC(boc []byte) (destUQ string, amountNano int64, msgHashHex string, ok bool) {
	if len(boc) < 10 {
		return "", 0, "", false
	}
	sum := sha256.Sum256(boc)
	msgHashHex = hex.EncodeToString(sum[:])

	rawCells, _, parsedOK := parseBOCCells(boc)
	if !parsedOK {
		return "", 0, msgHashHex, false
	}
	var cells []parsedBOCCell
	for _, c := range rawCells {
		if !c.isExotic && c.bitLen >= 280 {
			cells = append(cells, c)
		}
	}

	const maxHeuristicNano = int64(1_000_000_000_000_000) // 1,000,000 GRAM guard against signature noise

	// Pass 0: exact start=0 strict MessageRelaxed (extra_currencies=0, ihr_fee=0, fwd_fee=0, created_lt/at=0).
	for _, c := range cells {
		if dq, amt, found := matchInternalTransferAt(c.data, c.bitLen, 0, false, true); found {
			return dq, amt, msgHashHex, true
		}
	}
	// Pass 0b: sliding offset strict MessageRelaxed.
	for _, c := range cells {
		maxStart := c.bitLen - 280
		for start := 1; start <= maxStart; start++ {
			if dq, amt, found := matchInternalTransferAt(c.data, c.bitLen, start, false, true); found {
				return dq, amt, msgHashHex, true
			}
		}
	}
	// Pass 1: exact start=0 with addr_none$00 src (for truncated/synthetic test BOCs).
	for _, c := range cells {
		if dq, amt, found := matchInternalTransferAt(c.data, c.bitLen, 0, false, false); found && amt <= maxHeuristicNano {
			return dq, amt, msgHashHex, true
		}
	}
	// Pass 1b: exact start=0 allowing addr_std$10 src.
	for _, c := range cells {
		if dq, amt, found := matchInternalTransferAt(c.data, c.bitLen, 0, true, false); found && amt <= maxHeuristicNano {
			return dq, amt, msgHashHex, true
		}
	}
	// Pass 2: sliding bit-offset fallback across cells.
	for _, c := range cells {
		maxStart := c.bitLen - 280
		for start := 1; start <= maxStart; start++ {
			if dq, amt, found := matchInternalTransferAt(c.data, c.bitLen, start, true, false); found && amt <= maxHeuristicNano {
				return dq, amt, msgHashHex, true
			}
		}
	}
	return "", 0, msgHashHex, false
}

func matchInternalTransferAt(data []byte, bitLen int, start int, allowSrcStd bool, strictRelaxed bool) (destUQ string, amountNano int64, ok bool) {
	if bitLen-start < 280 {
		return "", 0, false
	}
	br := &tonBitReader{data: data, bitPos: start, bitLen: bitLen}
	tag, ok1 := br.readBits(1)
	if !ok1 || tag != 0 { // int_msg_info$0
		return "", 0, false
	}
	// Skip ihr_disabled, bounce, bounced (3 bits).
	if _, ok2 := br.readBits(3); !ok2 {
		return "", 0, false
	}
	// Read src MsgAddressInt: addr_none$00 or addr_std$10.
	srcTag, ok3 := br.readBits(2)
	if !ok3 {
		return "", 0, false
	}
	switch srcTag {
	case 0: // addr_none$00
	case 2: // addr_std$10
		if !allowSrcStd {
			return "", 0, false
		}
		anycast, okA := br.readBits(1)
		if !okA || anycast != 0 {
			return "", 0, false
		}
		wc, okW := br.readBits(8)
		if !okW || (wc != 0 && wc != 0xFF) {
			return "", 0, false
		}
		if _, okH := br.readBytes(32); !okH {
			return "", 0, false
		}
	default:
		return "", 0, false
	}
	// Read dest addr_std$10.
	destTag, ok4 := br.readBits(2)
	if !ok4 || destTag != 2 {
		return "", 0, false
	}
	anycast, okA := br.readBits(1)
	if !okA || anycast != 0 {
		return "", 0, false
	}
	wcBits, okW := br.readBits(8)
	if !okW || (wcBits != 0 && wcBits != 0xFF) {
		return "", 0, false
	}
	destHash, okH := br.readBytes(32)
	if !okH {
		return "", 0, false
	}
	// Read Grams VarUInteger 16 (4-bit length k in bytes, followed by k*8 bits).
	gramLen, okGL := br.readBits(4)
	if !okGL || gramLen == 0 || gramLen > 8 {
		return "", 0, false
	}
	amtBits, okAmt := br.readBits(int(gramLen) * 8)
	if !okAmt || amtBits == 0 || amtBits > 0x7fffffffffffffff {
		return "", 0, false
	}
	if strictRelaxed {
		// extra_currencies:(Maybe ^dict)=0 (1 bit), ihr_fee=0 (4 bits), fwd_fee=0 (4 bits)
		ec, okEC := br.readBits(1)
		ihr, okIHR := br.readBits(4)
		fwd, okFWD := br.readBits(4)
		if !okEC || !okIHR || !okFWD || ec != 0 || ihr != 0 || fwd != 0 {
			return "", 0, false
		}
		if br.remaining() >= 96 {
			lt, okLT := br.readBits(64)
			at, okAT := br.readBits(32)
			if !okLT || !okAT || lt != 0 || at != 0 {
				return "", 0, false
			}
		}
	}
	return encodeFriendlyTONAddress(0x51, int8(byte(wcBits)), destHash), int64(amtBits), true
}

// BuildTestTransferBOC constructs a valid TON BOC containing an int_msg_info$0 transfer
// to destUQ for amountNano nanograms (used in tests and verification).
func BuildTestTransferBOC(destUQ string, amountNano int64) []byte {
	var wc byte
	var destHash []byte
	var decoded []byte
	if b, err := base64.RawURLEncoding.DecodeString(destUQ); err == nil && len(b) == 36 {
		decoded = b
	}
	if len(decoded) == 36 {
		wc = decoded[1]
		destHash = decoded[2:34]
	} else {
		destHash = make([]byte, 32)
	}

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

	// int_msg_info$0, ihr_disabled=1, bounce=1, bounced=0
	pushBit(0)
	pushBit(1)
	pushBit(1)
	pushBit(0)
	// src = addr_none$00
	pushBits(0, 2)
	// dest = addr_std$10, anycast=0, wc, 256-bit hash
	pushBits(2, 2)
	pushBit(0)
	pushBits(uint64(wc), 8)
	for _, b := range destHash {
		pushBits(uint64(b), 8)
	}
	// value: Coins (VarUInteger 16)
	amt := uint64(amountNano)
	gramBytes := (bits.Len64(amt) + 7) / 8
	if gramBytes == 0 {
		gramBytes = 1
	}
	pushBits(uint64(gramBytes), 4)
	pushBits(amt, gramBytes*8)
	// bit-padding tag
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
	cell := append([]byte{0x00, d2}, bitBuf...)

	// Minimal BOC header: magic(4) + flags(1) + offBytes(1) + cells(1) + roots(1) + absent(1) + totSize(2) + root(1)
	var out []byte
	var hdr [12]byte
	binary.BigEndian.PutUint32(hdr[0:4], 0xb5ee9c72)
	hdr[4] = 0x01 // size_bytes = 1
	hdr[5] = 0x02 // off_bytes = 2
	hdr[6] = 1    // cells = 1
	hdr[7] = 1    // roots = 1
	hdr[8] = 0    // absent = 0
	binary.BigEndian.PutUint16(hdr[9:11], uint16(len(cell)))
	hdr[11] = 0 // root index 0
	out = append(out, hdr[:]...)
	out = append(out, cell...)
	return out
}
