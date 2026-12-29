package tl

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
)

// Legacy Android constructor IDs still emitted by DrKLO/Telegram.
const (
	LegacyLangpackGetLangPackID   uint32 = 0x9ab5c58e
	LegacyLangpackGetStringsID    uint32 = 0x2e1ee318
	LegacyLangpackGetLanguagesID  uint32 = 0x800fd57d
	LegacyUpdatesGetDifferenceID  uint32 = 0x25939651
	LegacyAccountRegisterDeviceID uint32 = 0x637ea878
)

// ManualConstructors holds MTProto core container constructors parsed manually.
var ManualConstructors = map[uint32]func() Object{
	MsgContainerID:                func() Object { return &MsgContainer{} },
	MsgCopyID:                     func() Object { return &MsgCopy{} },
	GzipPackedID:                  func() Object { return &GzipPacked{} },
	RPCResultID:                   func() Object { return &RPCResult{} },
	VectorConstructorID:           func() Object { return &VectorObject[Object]{} },
	LegacyLangpackGetLangPackID:   func() Object { return &LegacyLangpackGetLangPackRequest{} },
	LegacyLangpackGetStringsID:    func() Object { return &LegacyLangpackGetStringsRequest{} },
	LegacyLangpackGetLanguagesID:  func() Object { return &LegacyLangpackGetLanguagesRequest{} },
	LegacyUpdatesGetDifferenceID:  func() Object { return &LegacyUpdatesGetDifferenceRequest{} },
	LegacyAccountRegisterDeviceID: func() Object { return &LegacyAccountRegisterDeviceRequest{} },
}

// LegacyAccountRegisterDeviceRequest implements legacy Android account.registerDevice#637ea878.
type LegacyAccountRegisterDeviceRequest struct {
	TokenType int32
	Token     string
}

func (*LegacyAccountRegisterDeviceRequest) TypeID() uint32     { return LegacyAccountRegisterDeviceID }
func (*LegacyAccountRegisterDeviceRequest) MethodName() string { return "account.registerDevice" }
func (x *LegacyAccountRegisterDeviceRequest) Encode(b *Buffer) error {
	b.PutInt32(x.TokenType)
	return b.PutString(x.Token)
}
func (x *LegacyAccountRegisterDeviceRequest) Decode(b *Buffer) error {
	var err error
	if x.TokenType, err = b.Int32(); err != nil {
		return err
	}
	if x.Token, err = b.String(); err != nil {
		return err
	}
	return nil
}

// LegacyUpdatesGetDifferenceRequest implements legacy Android updates.getDifference#25939651.
type LegacyUpdatesGetDifferenceRequest struct {
	Pts           int32
	PtsTotalLimit *int32
	Date          int32
	Qts           int32
}

func (*LegacyUpdatesGetDifferenceRequest) TypeID() uint32     { return LegacyUpdatesGetDifferenceID }
func (*LegacyUpdatesGetDifferenceRequest) MethodName() string { return "updates.getDifference" }
func (x *LegacyUpdatesGetDifferenceRequest) Encode(b *Buffer) error {
	var flags uint32
	if x.PtsTotalLimit != nil {
		flags |= 1 << 0
	}
	b.PutUint32(flags)
	b.PutInt32(x.Pts)
	if x.PtsTotalLimit != nil {
		b.PutInt32(*x.PtsTotalLimit)
	}
	b.PutInt32(x.Date)
	b.PutInt32(x.Qts)
	return nil
}
func (x *LegacyUpdatesGetDifferenceRequest) Decode(b *Buffer) error {
	flags, err := b.Uint32()
	if err != nil {
		return err
	}
	if x.Pts, err = b.Int32(); err != nil {
		return err
	}
	if flags&(1<<0) != 0 {
		v, err := b.Int32()
		if err != nil {
			return err
		}
		x.PtsTotalLimit = &v
	}
	if x.Date, err = b.Int32(); err != nil {
		return err
	}
	if x.Qts, err = b.Int32(); err != nil {
		return err
	}
	return nil
}

// LegacyLangpackGetLangPackRequest implements legacy Android langpack.getLangPack#9ab5c58e.
type LegacyLangpackGetLangPackRequest struct {
	LangCode string
}

func (*LegacyLangpackGetLangPackRequest) TypeID() uint32     { return LegacyLangpackGetLangPackID }
func (*LegacyLangpackGetLangPackRequest) MethodName() string { return "langpack.getLangPack" }
func (x *LegacyLangpackGetLangPackRequest) Encode(b *Buffer) error {
	return b.PutString(x.LangCode)
}
func (x *LegacyLangpackGetLangPackRequest) Decode(b *Buffer) error {
	v, err := b.String()
	if err != nil {
		return err
	}
	x.LangCode = v
	return nil
}

// LegacyLangpackGetStringsRequest implements legacy Android langpack.getStrings#2e1ee318.
type LegacyLangpackGetStringsRequest struct {
	LangCode string
	Keys     []string
}

func (*LegacyLangpackGetStringsRequest) TypeID() uint32     { return LegacyLangpackGetStringsID }
func (*LegacyLangpackGetStringsRequest) MethodName() string { return "langpack.getStrings" }
func (x *LegacyLangpackGetStringsRequest) Encode(b *Buffer) error {
	if err := b.PutString(x.LangCode); err != nil {
		return err
	}
	EncodeVectorHeader(b, len(x.Keys))
	for _, k := range x.Keys {
		if err := b.PutString(k); err != nil {
			return err
		}
	}
	return nil
}
func (x *LegacyLangpackGetStringsRequest) Decode(b *Buffer) error {
	v, err := b.String()
	if err != nil {
		return err
	}
	x.LangCode = v
	n, err := DecodeVectorHeader(b)
	if err != nil {
		return err
	}
	x.Keys = make([]string, n)
	for i := 0; i < n; i++ {
		s, err := b.String()
		if err != nil {
			return err
		}
		x.Keys[i] = s
	}
	return nil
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
