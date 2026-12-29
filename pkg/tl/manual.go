package tl

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
)

// LegacyLangpackGetLanguagesID is the Android parameterless langpack.getLanguages#800fd57d constructor ID.
const LegacyLangpackGetLanguagesID uint32 = 0x800fd57d

// ManualConstructors holds MTProto core container constructors parsed manually.
var ManualConstructors = map[uint32]func() Object{
	MsgContainerID:               func() Object { return &MsgContainer{} },
	MsgCopyID:                    func() Object { return &MsgCopy{} },
	GzipPackedID:                 func() Object { return &GzipPacked{} },
	RPCResultID:                  func() Object { return &RPCResult{} },
	VectorConstructorID:          func() Object { return &VectorObject[Object]{} },
	LegacyLangpackGetLanguagesID: func() Object { return &LegacyLangpackGetLanguagesRequest{} },
}

// LegacyLangpackGetLanguagesRequest implements legacy Android langpack.getLanguages#800fd57d.
type LegacyLangpackGetLanguagesRequest struct{}

func (*LegacyLangpackGetLanguagesRequest) TypeID() uint32     { return LegacyLangpackGetLanguagesID }
func (*LegacyLangpackGetLanguagesRequest) MethodName() string { return "langpack.getLanguages" }
func (*LegacyLangpackGetLanguagesRequest) Encode(*Buffer) error {
	return nil
}
func (*LegacyLangpackGetLanguagesRequest) Decode(*Buffer) error {
	return nil
}

// ContainerMessage is a bare `message msg_id:long seqno:int bytes:int body:Object` item.
type ContainerMessage struct {
	MsgID int64
	SeqNo int32
	Bytes int32
	Body  Object
}

// Encode writes a bare ContainerMessage.
func (m *ContainerMessage) Encode(b *Buffer) error {
	bodyBuf := NewBuffer()
	if err := EncodeObject(bodyBuf, m.Body); err != nil {
		return err
	}
	bodyBytes := bodyBuf.Bytes()
	b.PutInt64(m.MsgID)
	b.PutInt32(m.SeqNo)
	b.PutInt32(int32(len(bodyBytes)))
	b.PutRaw(bodyBytes)
	return nil
}

// Decode reads a bare ContainerMessage.
func (m *ContainerMessage) Decode(b *Buffer) error {
	var err error
	if m.MsgID, err = b.Int64(); err != nil {
		return err
	}
	if m.SeqNo, err = b.Int32(); err != nil {
		return err
	}
	if m.Bytes, err = b.Int32(); err != nil {
		return err
	}
	if m.Bytes < 0 {
		return fmt.Errorf("tl: negative container message bytes: %d", m.Bytes)
	}
	raw, err := b.Raw(int(m.Bytes))
	if err != nil {
		return err
	}
	body, err := Unmarshal(raw)
	if err != nil {
		return err
	}
	m.Body = body
	return nil
}

// MsgContainer implements msg_container#73f1f8dc.
type MsgContainer struct {
	Messages []ContainerMessage
}

func (m *MsgContainer) TypeID() uint32 { return MsgContainerID }

func (m *MsgContainer) Encode(b *Buffer) error {
	b.PutInt32(int32(len(m.Messages)))
	for i := range m.Messages {
		if err := m.Messages[i].Encode(b); err != nil {
			return err
		}
	}
	return nil
}

func (m *MsgContainer) Decode(b *Buffer) error {
	count, err := b.Int32()
	if err != nil {
		return err
	}
	if count < 0 || count > 10000 {
		return fmt.Errorf("tl: invalid msg_container count: %d", count)
	}
	m.Messages = make([]ContainerMessage, count)
	for i := range m.Messages {
		if err := m.Messages[i].Decode(b); err != nil {
			return err
		}
	}
	return nil
}

// MsgCopy implements msg_copy#e06046b2.
type MsgCopy struct {
	OrigMessage ContainerMessage
}

func (m *MsgCopy) TypeID() uint32 { return MsgCopyID }

func (m *MsgCopy) Encode(b *Buffer) error {
	return m.OrigMessage.Encode(b)
}

func (m *MsgCopy) Decode(b *Buffer) error {
	return m.OrigMessage.Decode(b)
}

// GzipPacked implements gzip_packed#3072cfa1.
type GzipPacked struct {
	PackedData []byte
	Inner      Object
}

func (g *GzipPacked) TypeID() uint32 { return GzipPackedID }

func (g *GzipPacked) Encode(b *Buffer) error {
	data := g.PackedData
	if len(data) == 0 && g.Inner != nil {
		raw, err := Marshal(g.Inner)
		if err != nil {
			return err
		}
		var gzBuf bytes.Buffer
		w := gzip.NewWriter(&gzBuf)
		if _, err := w.Write(raw); err != nil {
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		data = gzBuf.Bytes()
	}
	return b.PutBytes(data)
}

func (g *GzipPacked) Decode(b *Buffer) error {
	packed, err := b.ReadBytes()
	if err != nil {
		return err
	}
	g.PackedData = packed
	r, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return fmt.Errorf("tl: gzip_packed header: %w", err)
	}
	defer r.Close()
	// Limit decompressed size to 64 MiB to protect against gzip bombs.
	raw, err := io.ReadAll(io.LimitReader(r, 64<<20))
	if err != nil {
		return fmt.Errorf("tl: gzip_packed read: %w", err)
	}
	obj, err := Unmarshal(raw)
	if err != nil {
		return err
	}
	g.Inner = obj
	return nil
}

// RPCResult implements rpc_result#f35c6d01.
type RPCResult struct {
	ReqMsgID int64
	Result   Object
}

func (r *RPCResult) TypeID() uint32 { return RPCResultID }

func (r *RPCResult) Encode(b *Buffer) error {
	b.PutInt64(r.ReqMsgID)
	return EncodeObject(b, r.Result)
}

func (r *RPCResult) Decode(b *Buffer) error {
	var err error
	if r.ReqMsgID, err = b.Int64(); err != nil {
		return err
	}
	r.Result, err = DecodeObject(b)
	return err
}

// EncodeVectorHeader writes the boxed Vector constructor ID and element count.
func EncodeVectorHeader(b *Buffer, count int) {
	b.PutUint32(VectorConstructorID)
	b.PutInt32(int32(count))
}

// DecodeVectorHeader reads and verifies the boxed Vector constructor ID and returns element count.
func DecodeVectorHeader(b *Buffer) (int, error) {
	id, err := b.Uint32()
	if err != nil {
		return 0, err
	}
	if id != VectorConstructorID {
		return 0, fmt.Errorf("tl: expected Vector constructor 0x%08x, got 0x%08x", VectorConstructorID, id)
	}
	n, err := b.Int32()
	if err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, fmt.Errorf("tl: negative vector count: %d", n)
	}
	return int(n), nil
}
