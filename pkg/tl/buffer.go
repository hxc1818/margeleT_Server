package tl

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

const (
	// VectorConstructorID is the boxed constructor ID for Vector<T>.
	VectorConstructorID uint32 = 0x1cb5c415
	// MsgContainerID is the constructor ID for msg_container.
	MsgContainerID uint32 = 0x73f1f8dc
	// MsgCopyID is the constructor ID for msg_copy.
	MsgCopyID uint32 = 0xe06046b2
	// GzipPackedID is the constructor ID for gzip_packed.
	GzipPackedID uint32 = 0x3072cfa1
	// RPCResultID is the constructor ID for rpc_result.
	RPCResultID uint32 = 0xf35c6d01
	// BoolFalseID is boolFalse#bc799737.
	BoolFalseID uint32 = 0xbc799737
	// BoolTrueID is boolTrue#997275b5.
	BoolTrueID uint32 = 0x997275b5
	// TrueID is true#3fedd339.
	TrueID uint32 = 0x3fedd339
	// NullID is null#56730bcc.
	NullID uint32 = 0x56730bcc
	// ErrorID is error#c4b9f9bb.
	ErrorID uint32 = 0xc4b9f9bb
)

// Object is implemented by every boxed TL constructor and RPC function.
type Object interface {
	TypeID() uint32
	Encode(b *Buffer) error
	Decode(b *Buffer) error
}

// Function is implemented by every TL RPC method request struct.
type Function interface {
	Object
	MethodName() string
}

// Buffer provides little-endian TL binary serialization and deserialization.
type Buffer struct {
	buf []byte
	off int
}

// NewBuffer creates an empty Buffer for encoding.
func NewBuffer() *Buffer {
	return &Buffer{buf: make([]byte, 0, 256)}
}

// NewBufferFromBytes wraps an existing byte slice for decoding.
func NewBufferFromBytes(data []byte) *Buffer {
	return &Buffer{buf: data, off: 0}
}

// Bytes returns the underlying encoded bytes (from start to end of written buffer).
func (b *Buffer) Bytes() []byte {
	return b.buf
}

// Remaining returns the number of unread bytes left in the buffer.
func (b *Buffer) Remaining() int {
	if b.off >= len(b.buf) {
		return 0
	}
	return len(b.buf) - b.off
}

// Offset returns the current read offset.
func (b *Buffer) Offset() int {
	return b.off
}

// Reset clears the buffer for reuse.
func (b *Buffer) Reset() {
	b.buf = b.buf[:0]
	b.off = 0
}

// PutRaw appends raw bytes without any TL length prefix or alignment padding.
func (b *Buffer) PutRaw(data []byte) {
	b.buf = append(b.buf, data...)
}

// Raw reads exactly n raw bytes without length prefix or padding.
func (b *Buffer) Raw(n int) ([]byte, error) {
	if n < 0 || b.off+n > len(b.buf) {
		return nil, fmt.Errorf("tl: unexpected EOF reading %d raw bytes (remaining %d): %w", n, b.Remaining(), io.ErrUnexpectedEOF)
	}
	out := make([]byte, n)
	copy(out, b.buf[b.off:b.off+n])
	b.off += n
	return out, nil
}

// PutInt32 encodes a little-endian signed 32-bit integer.
func (b *Buffer) PutInt32(v int32) {
	b.PutUint32(uint32(v))
}

// PutUint32 encodes a little-endian unsigned 32-bit integer.
func (b *Buffer) PutUint32(v uint32) {
	var tmp [4]byte
	binary.LittleEndian.PutUint32(tmp[:], v)
	b.buf = append(b.buf, tmp[:]...)
}

// PutInt64 encodes a little-endian signed 64-bit integer.
func (b *Buffer) PutInt64(v int64) {
	var tmp [8]byte
	binary.LittleEndian.PutUint64(tmp[:], uint64(v))
	b.buf = append(b.buf, tmp[:]...)
}

// PutFloat64 encodes a little-endian IEEE-754 float64.
func (b *Buffer) PutFloat64(v float64) {
	var tmp [8]byte
	binary.LittleEndian.PutUint64(tmp[:], math.Float64bits(v))
	b.buf = append(b.buf, tmp[:]...)
}

// PutInt128 encodes a 16-byte int128.
func (b *Buffer) PutInt128(v [16]byte) {
	b.buf = append(b.buf, v[:]...)
}

// PutInt256 encodes a 32-byte int256.
func (b *Buffer) PutInt256(v [32]byte) {
	b.buf = append(b.buf, v[:]...)
}

// PutBool encodes a boxed TL Bool (boolTrue#997275b5 or boolFalse#bc799737).
func (b *Buffer) PutBool(v bool) {
	if v {
		b.PutUint32(BoolTrueID)
	} else {
		b.PutUint32(BoolFalseID)
	}
}

// PutBytes encodes a TL byte array with 1-byte or 4-byte length prefix and 4-byte alignment padding.
func (b *Buffer) PutBytes(v []byte) error {
	l := len(v)
	if l >= 1<<24 {
		return fmt.Errorf("tl: byte slice too large: %d", l)
	}
	var total int
	if l < 254 {
		b.buf = append(b.buf, byte(l))
		total = 1 + l
	} else {
		b.buf = append(b.buf, 0xfe, byte(l), byte(l>>8), byte(l>>16))
		total = 4 + l
	}
	b.buf = append(b.buf, v...)
	if rem := total % 4; rem != 0 {
		pad := 4 - rem
		var zeros [3]byte
		b.buf = append(b.buf, zeros[:pad]...)
	}
	return nil
}

// PutString encodes a TL UTF-8 string using TL bytes framing.
func (b *Buffer) PutString(v string) error {
	return b.PutBytes([]byte(v))
}

// PeekUint32 reads the next uint32 without advancing the read offset.
func (b *Buffer) PeekUint32() (uint32, error) {
	if b.off+4 > len(b.buf) {
		return 0, fmt.Errorf("tl: peek uint32: %w", io.ErrUnexpectedEOF)
	}
	return binary.LittleEndian.Uint32(b.buf[b.off : b.off+4]), nil
}

// Uint32 decodes a little-endian unsigned 32-bit integer.
func (b *Buffer) Uint32() (uint32, error) {
	if b.off+4 > len(b.buf) {
		return 0, fmt.Errorf("tl: read uint32: %w", io.ErrUnexpectedEOF)
	}
	v := binary.LittleEndian.Uint32(b.buf[b.off : b.off+4])
	b.off += 4
	return v, nil
}

// Int32 decodes a little-endian signed 32-bit integer.
func (b *Buffer) Int32() (int32, error) {
	v, err := b.Uint32()
	return int32(v), err
}

// Int64 decodes a little-endian signed 64-bit integer.
func (b *Buffer) Int64() (int64, error) {
	if b.off+8 > len(b.buf) {
		return 0, fmt.Errorf("tl: read int64: %w", io.ErrUnexpectedEOF)
	}
	v := binary.LittleEndian.Uint64(b.buf[b.off : b.off+8])
	b.off += 8
	return int64(v), nil
}

// Float64 decodes a little-endian IEEE-754 float64.
func (b *Buffer) Float64() (float64, error) {
	if b.off+8 > len(b.buf) {
		return 0, fmt.Errorf("tl: read float64: %w", io.ErrUnexpectedEOF)
	}
	bits := binary.LittleEndian.Uint64(b.buf[b.off : b.off+8])
	b.off += 8
	return math.Float64frombits(bits), nil
}

// Int128 decodes a 16-byte int128.
func (b *Buffer) Int128() ([16]byte, error) {
	var out [16]byte
	if b.off+16 > len(b.buf) {
		return out, fmt.Errorf("tl: read int128: %w", io.ErrUnexpectedEOF)
	}
	copy(out[:], b.buf[b.off:b.off+16])
	b.off += 16
	return out, nil
}

// Int256 decodes a 32-byte int256.
func (b *Buffer) Int256() ([32]byte, error) {
	var out [32]byte
	if b.off+32 > len(b.buf) {
		return out, fmt.Errorf("tl: read int256: %w", io.ErrUnexpectedEOF)
	}
	copy(out[:], b.buf[b.off:b.off+32])
	b.off += 32
	return out, nil
}

// Bool decodes a boxed TL Bool constructor.
func (b *Buffer) Bool() (bool, error) {
	id, err := b.Uint32()
	if err != nil {
		return false, err
	}
	switch id {
	case BoolTrueID:
		return true, nil
	case BoolFalseID:
		return false, nil
	default:
		return false, fmt.Errorf("tl: invalid Bool constructor 0x%08x", id)
	}
}

// ReadBytes decodes a TL byte slice with length prefix and 4-byte alignment padding.
func (b *Buffer) ReadBytes() ([]byte, error) {
	if b.off >= len(b.buf) {
		return nil, fmt.Errorf("tl: read bytes length: %w", io.ErrUnexpectedEOF)
	}
	first := b.buf[b.off]
	var length int
	var hdr int
	if first < 254 {
		length = int(first)
		hdr = 1
	} else if first == 254 {
		if b.off+4 > len(b.buf) {
			return nil, fmt.Errorf("tl: read extended bytes length: %w", io.ErrUnexpectedEOF)
		}
		length = int(b.buf[b.off+1]) | (int(b.buf[b.off+2]) << 8) | (int(b.buf[b.off+3]) << 16)
		hdr = 4
	} else {
		return nil, fmt.Errorf("tl: invalid bytes length marker 0xff")
	}
	b.off += hdr
	if b.off+length > len(b.buf) {
		return nil, fmt.Errorf("tl: read bytes payload (%d): %w", length, io.ErrUnexpectedEOF)
	}
	out := make([]byte, length)
	copy(out, b.buf[b.off:b.off+length])
	b.off += length
	total := hdr + length
	if rem := total % 4; rem != 0 {
		pad := 4 - rem
		if b.off+pad > len(b.buf) {
			return nil, fmt.Errorf("tl: read bytes padding: %w", io.ErrUnexpectedEOF)
		}
		b.off += pad
	}
	return out, nil
}

// String decodes a TL string.
func (b *Buffer) String() (string, error) {
	data, err := b.ReadBytes()
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// EncodeObject writes a boxed Object to the buffer (constructor ID + fields).
func EncodeObject(b *Buffer, obj Object) error {
	if obj == nil {
		return fmt.Errorf("tl: cannot encode nil Object")
	}
	b.PutUint32(obj.TypeID())
	return obj.Encode(b)
}

// DecodeObject peeks the constructor ID, allocates the registered struct, and decodes its body.
func DecodeObject(b *Buffer) (Object, error) {
	id, err := b.Uint32()
	if err != nil {
		return nil, err
	}
	if fn, ok := ManualConstructors[id]; ok {
		obj := fn()
		if err := obj.Decode(b); err != nil {
			return nil, err
		}
		return obj, nil
	}
	if fn, ok := Constructors[id]; ok {
		obj := fn()
		if err := obj.Decode(b); err != nil {
			return nil, err
		}
		return obj, nil
	}
	return nil, fmt.Errorf("tl: unknown constructor id 0x%08x", id)
}

// Marshal encodes a boxed TL Object into bytes.
func Marshal(obj Object) ([]byte, error) {
	b := NewBuffer()
	if err := EncodeObject(b, obj); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Unmarshal decodes a boxed TL Object from bytes.
func Unmarshal(data []byte) (Object, error) {
	b := NewBufferFromBytes(data)
	return DecodeObject(b)
}
