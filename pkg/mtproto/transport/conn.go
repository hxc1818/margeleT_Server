package transport

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"net"
	"sync"
)

// Mode represents the underlying MTProto TCP framing protocol.
type Mode int

const (
	ModeAbridged Mode = iota + 1
	ModeIntermediate
	ModePaddedIntermediate
	ModeFull
)

const (
	magicIntermediate       uint32 = 0xeeeeeeee
	magicPaddedIntermediate uint32 = 0xdddddddd
	magicAbridgedObf        uint32 = 0xefefefef
	maxPacketSize           int    = 32 << 20
)

// Conn wraps a net.Conn with MTProto TCP framing (and optional Obfuscated2 CTR encryption).
type Conn struct {
	raw        net.Conn
	br         *bufio.Reader
	mode       Mode
	obfuscated bool
	dcID       int16

	decStream cipher.Stream
	encStream cipher.Stream

	readMu  sync.Mutex
	writeMu sync.Mutex

	recvSeq int32
	sendSeq int32
}

// AcceptServerConn auto-detects Abridged, Intermediate, Padded Intermediate, Full, or Obfuscated2
// from a newly accepted TCP connection.
func AcceptServerConn(raw net.Conn) (*Conn, error) {
	br := bufio.NewReaderSize(raw, 64*1024)
	b0, err := br.Peek(1)
	if err != nil {
		return nil, err
	}
	c := &Conn{raw: raw, br: br}

	if b0[0] == 0xef {
		if _, err := br.Discard(1); err != nil {
			return nil, err
		}
		c.mode = ModeAbridged
		return c, nil
	}

	b4, err := br.Peek(4)
	if err != nil {
		return nil, err
	}
	m4 := binary.LittleEndian.Uint32(b4)
	switch m4 {
	case magicIntermediate:
		if _, err := br.Discard(4); err != nil {
			return nil, err
		}
		c.mode = ModeIntermediate
		return c, nil
	case magicPaddedIntermediate:
		if _, err := br.Discard(4); err != nil {
			return nil, err
		}
		c.mode = ModePaddedIntermediate
		return c, nil
	}

	// Check Full protocol heuristic: length >= 12, multiple of 4, <= maxPacketSize, seqno == 0,
	// and does not match HTTP verb magics.
	if b8, err := br.Peek(8); err == nil {
		pktLen := int(binary.LittleEndian.Uint32(b8[:4]))
		seqNo := binary.LittleEndian.Uint32(b8[4:8])
		if pktLen >= 12 && pktLen <= maxPacketSize && pktLen%4 == 0 && seqNo == 0 {
			c.mode = ModeFull
			return c, nil
		}
	}

	// Otherwise, Obfuscated2: read 64-byte initialization header.
	var init [64]byte
	if _, err := io.ReadFull(br, init[:]); err != nil {
		return nil, fmt.Errorf("transport: read obfuscated2 header: %w", err)
	}

	decBlock, err := aes.NewCipher(init[8:40])
	if err != nil {
		return nil, err
	}
	decStream := cipher.NewCTR(decBlock, init[40:56])
	var decInit [64]byte
	decStream.XORKeyStream(decInit[:], init[:])

	protoMagic := binary.LittleEndian.Uint32(decInit[56:60])
	switch protoMagic {
	case magicAbridgedObf:
		c.mode = ModeAbridged
	case magicIntermediate:
		c.mode = ModeIntermediate
	case magicPaddedIntermediate:
		c.mode = ModePaddedIntermediate
	default:
		return nil, fmt.Errorf("transport: unknown obfuscated2 protocol magic 0x%08x", protoMagic)
	}

	// Reverse init[8:56] (48 bytes) for server->client encryption key & IV.
	var rev [48]byte
	for i := 0; i < 48; i++ {
		rev[i] = init[55-i]
	}
	encBlock, err := aes.NewCipher(rev[0:32])
	if err != nil {
		return nil, err
	}
	encStream := cipher.NewCTR(encBlock, rev[32:48])

	c.obfuscated = true
	c.dcID = int16(binary.LittleEndian.Uint16(decInit[60:62]))
	c.decStream = decStream
	c.encStream = encStream
	return c, nil
}

// DialClientConn wraps an outbound client net.Conn using the requested framing mode and optional Obfuscated2.
func DialClientConn(raw net.Conn, mode Mode, obfuscated bool, dcID int16) (*Conn, error) {
	c := &Conn{
		raw:        raw,
		br:         bufio.NewReaderSize(raw, 64*1024),
		mode:       mode,
		obfuscated: obfuscated,
		dcID:       dcID,
	}
	if !obfuscated {
		switch mode {
		case ModeAbridged:
			if _, err := raw.Write([]byte{0xef}); err != nil {
				return nil, err
			}
		case ModeIntermediate:
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], magicIntermediate)
			if _, err := raw.Write(b[:]); err != nil {
				return nil, err
			}
		case ModePaddedIntermediate:
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], magicPaddedIntermediate)
			if _, err := raw.Write(b[:]); err != nil {
				return nil, err
			}
		case ModeFull:
			// No prefix needed.
		default:
			return nil, fmt.Errorf("transport: unsupported mode %d", mode)
		}
		return c, nil
	}

	var magic uint32
	switch mode {
	case ModeAbridged:
		magic = magicAbridgedObf
	case ModeIntermediate:
		magic = magicIntermediate
	case ModePaddedIntermediate:
		magic = magicPaddedIntermediate
	default:
		return nil, fmt.Errorf("transport: obfuscated2 does not support mode %d", mode)
	}

	var nonce [64]byte
	for {
		if _, err := rand.Read(nonce[:]); err != nil {
			return nil, err
		}
		if isGoodStartNonce(nonce[:]) {
			break
		}
	}

	encBlock, err := aes.NewCipher(nonce[8:40])
	if err != nil {
		return nil, err
	}
	encStream := cipher.NewCTR(encBlock, nonce[40:56])

	var rev [48]byte
	for i := 0; i < 48; i++ {
		rev[i] = nonce[55-i]
	}
	decBlock, err := aes.NewCipher(rev[0:32])
	if err != nil {
		return nil, err
	}
	decStream := cipher.NewCTR(decBlock, rev[32:48])

	binary.LittleEndian.PutUint32(nonce[56:60], magic)
	binary.LittleEndian.PutUint16(nonce[60:62], uint16(dcID))

	var encNonce [64]byte
	encStream.XORKeyStream(encNonce[:], nonce[:])
	// First 56 bytes sent plaintext, last 8 bytes sent encrypted.
	copy(encNonce[:56], nonce[:56])

	if _, err := raw.Write(encNonce[:]); err != nil {
		return nil, err
	}
	c.encStream = encStream
	c.decStream = decStream
	return c, nil
}

func isGoodStartNonce(b []byte) bool {
	if b[0] == 0xef {
		return false
	}
	first := binary.LittleEndian.Uint32(b[:4])
	second := binary.LittleEndian.Uint32(b[4:8])
	switch first {
	case 0x44414548, 0x54534f50, 0x20544547, 0xeeeeeeee, 0xdddddddd, 0x02010316:
		return false
	}
	return second != 0
}

// Mode returns the negotiated transport framing mode.
func (c *Conn) Mode() Mode { return c.mode }

// Obfuscated reports whether Obfuscated2 CTR is active.
func (c *Conn) Obfuscated() bool { return c.obfuscated }

// DCID returns the DC ID extracted from Obfuscated2 handshake (or 0 if none).
func (c *Conn) DCID() int16 { return c.dcID }

// Close closes the underlying connection.
func (c *Conn) Close() error { return c.raw.Close() }

// RemoteAddr returns the remote network address.
func (c *Conn) RemoteAddr() net.Addr { return c.raw.RemoteAddr() }

func (c *Conn) readDecrypted(dst []byte) error {
	if _, err := io.ReadFull(c.br, dst); err != nil {
		return err
	}
	if c.decStream != nil {
		c.decStream.XORKeyStream(dst, dst)
	}
	return nil
}

func (c *Conn) writeEncrypted(src []byte) error {
	if c.encStream != nil {
		out := make([]byte, len(src))
		c.encStream.XORKeyStream(out, src)
		src = out
	}
	_, err := c.raw.Write(src)
	return err
}

// ReadPacket reads a single framed MTProto packet payload (stripping Padded Intermediate trailing bytes if applicable).
func (c *Conn) ReadPacket() ([]byte, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()

	switch c.mode {
	case ModeAbridged:
		var h [1]byte
		if err := c.readDecrypted(h[:]); err != nil {
			return nil, err
		}
		words := int(h[0] & 0x7f)
		if words == 0x7f {
			var ext [3]byte
			if err := c.readDecrypted(ext[:]); err != nil {
				return nil, err
			}
			words = int(ext[0]) | (int(ext[1]) << 8) | (int(ext[2]) << 16)
		}
		n := words * 4
		if n <= 0 || n > maxPacketSize {
			return nil, fmt.Errorf("transport: invalid abridged packet length %d", n)
		}
		pkt := make([]byte, n)
		if err := c.readDecrypted(pkt); err != nil {
			return nil, err
		}
		return pkt, nil

	case ModeIntermediate, ModePaddedIntermediate:
		var hdr [4]byte
		if err := c.readDecrypted(hdr[:]); err != nil {
			return nil, err
		}
		n := int(binary.LittleEndian.Uint32(hdr[:]))
		if n <= 0 || n > maxPacketSize {
			return nil, fmt.Errorf("transport: invalid intermediate packet length %d", n)
		}
		pkt := make([]byte, n)
		if err := c.readDecrypted(pkt); err != nil {
			return nil, err
		}
		if c.mode == ModePaddedIntermediate {
			pkt = stripPaddedTail(pkt)
		}
		return pkt, nil

	case ModeFull:
		var hdr [4]byte
		if err := c.readDecrypted(hdr[:]); err != nil {
			return nil, err
		}
		totalLen := int(binary.LittleEndian.Uint32(hdr[:]))
		if totalLen < 12 || totalLen > maxPacketSize {
			return nil, fmt.Errorf("transport: invalid full packet length %d", totalLen)
		}
		body := make([]byte, totalLen-4)
		if err := c.readDecrypted(body); err != nil {
			return nil, err
		}
		full := make([]byte, totalLen)
		copy(full[:4], hdr[:])
		copy(full[4:], body)

		gotCRC := binary.LittleEndian.Uint32(full[totalLen-4:])
		wantCRC := crc32.ChecksumIEEE(full[:totalLen-4])
		if gotCRC != wantCRC {
			return nil, fmt.Errorf("transport: full crc32 mismatch: got 0x%08x want 0x%08x", gotCRC, wantCRC)
		}
		seq := int32(binary.LittleEndian.Uint32(full[4:8]))
		if seq != c.recvSeq {
			return nil, fmt.Errorf("transport: full seqno mismatch: got %d want %d", seq, c.recvSeq)
		}
		c.recvSeq++
		return full[8 : totalLen-4], nil

	default:
		return nil, fmt.Errorf("transport: unsupported mode %d", c.mode)
	}
}

func stripPaddedTail(pkt []byte) []byte {
	if len(pkt) <= 4 {
		return pkt
	}
	authKeyID := binary.LittleEndian.Uint64(pkt[:8])
	if authKeyID == 0 && len(pkt) >= 20 {
		msgLen := int(binary.LittleEndian.Uint32(pkt[16:20]))
		if 20+msgLen <= len(pkt) && len(pkt)-(20+msgLen) < 16 {
			return pkt[:20+msgLen]
		}
	} else if authKeyID != 0 && len(pkt) >= 24 {
		encBytes := ((len(pkt) - 24) / 16) * 16
		return pkt[:24+encBytes]
	}
	return pkt
}

// WritePacket frames and sends a single MTProto payload.
func (c *Conn) WritePacket(payload []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	switch c.mode {
	case ModeAbridged:
		if len(payload)%4 != 0 {
			return fmt.Errorf("transport: abridged payload %d not 4-byte aligned", len(payload))
		}
		words := len(payload) / 4
		var frame []byte
		if words < 0x7f {
			frame = make([]byte, 1+len(payload))
			frame[0] = byte(words)
			copy(frame[1:], payload)
		} else {
			frame = make([]byte, 4+len(payload))
			frame[0] = 0x7f
			frame[1] = byte(words)
			frame[2] = byte(words >> 8)
			frame[3] = byte(words >> 16)
			copy(frame[4:], payload)
		}
		return c.writeEncrypted(frame)

	case ModeIntermediate:
		frame := make([]byte, 4+len(payload))
		binary.LittleEndian.PutUint32(frame[:4], uint32(len(payload)))
		copy(frame[4:], payload)
		return c.writeEncrypted(frame)

	case ModePaddedIntermediate:
		var rnd [16]byte
		_, _ = rand.Read(rnd[:])
		padLen := int(rnd[0] & 0x0f)
		total := len(payload) + padLen
		frame := make([]byte, 4+total)
		binary.LittleEndian.PutUint32(frame[:4], uint32(total))
		copy(frame[4:], payload)
		copy(frame[4+len(payload):], rnd[1:1+padLen])
		return c.writeEncrypted(frame)

	case ModeFull:
		totalLen := 12 + len(payload)
		frame := make([]byte, totalLen)
		binary.LittleEndian.PutUint32(frame[0:4], uint32(totalLen))
		binary.LittleEndian.PutUint32(frame[4:8], uint32(c.sendSeq))
		c.sendSeq++
		copy(frame[8:8+len(payload)], payload)
		crc := crc32.ChecksumIEEE(frame[:totalLen-4])
		binary.LittleEndian.PutUint32(frame[totalLen-4:], crc)
		return c.writeEncrypted(frame)

	default:
		return fmt.Errorf("transport: unsupported mode %d", c.mode)
	}
}

// WriteQuickError sends a 4-byte little-endian transport error (such as -404).
func (c *Conn) WriteQuickError(code int32) error {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(code))
	return c.WritePacket(b[:])
}
