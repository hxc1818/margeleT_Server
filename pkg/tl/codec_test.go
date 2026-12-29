package tl

import (
	"bytes"
	"testing"
)

func TestAllRPCMethodsCount(t *testing.T) {
	if Layer != 237 {
		t.Fatalf("expected Layer 237, got %d", Layer)
	}
	if len(AllRPCMethods) != 913 {
		t.Fatalf("expected 913 RPC methods, got %d", len(AllRPCMethods))
	}
}

func TestBufferPrimitives(t *testing.T) {
	b := NewBuffer()
	b.PutInt32(-123456)
	b.PutInt64(9876543210987)
	b.PutFloat64(3.14159265)
	b.PutBool(true)
	b.PutBool(false)
	if err := b.PutString("hello"); err != nil {
		t.Fatal(err)
	}
	longBytes := bytes.Repeat([]byte{0xab, 0xcd}, 200) // 400 bytes (>= 254 boundary)
	if err := b.PutBytes(longBytes); err != nil {
		t.Fatal(err)
	}

	r := NewBufferFromBytes(b.Bytes())
	if v, err := r.Int32(); err != nil || v != -123456 {
		t.Fatalf("int32 mismatch: %d %v", v, err)
	}
	if v, err := r.Int64(); err != nil || v != 9876543210987 {
		t.Fatalf("int64 mismatch: %d %v", v, err)
	}
	if v, err := r.Float64(); err != nil || v != 3.14159265 {
		t.Fatalf("float64 mismatch: %v %v", v, err)
	}
	if v, err := r.Bool(); err != nil || !v {
		t.Fatalf("bool true mismatch: %v %v", v, err)
	}
	if v, err := r.Bool(); err != nil || v {
		t.Fatalf("bool false mismatch: %v %v", v, err)
	}
	if v, err := r.String(); err != nil || v != "hello" {
		t.Fatalf("string mismatch: %q %v", v, err)
	}
	if v, err := r.ReadBytes(); err != nil || !bytes.Equal(v, longBytes) {
		t.Fatalf("long bytes mismatch: len=%d err=%v", len(v), err)
	}
	if r.Remaining() != 0 {
		t.Fatalf("expected 0 remaining bytes, got %d", r.Remaining())
	}
}

func roundTrip(t *testing.T, obj Object) Object {
	t.Helper()
	raw, err := Marshal(obj)
	if err != nil {
		t.Fatalf("marshal %T: %v", obj, err)
	}
	decoded, err := Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal %T: %v", obj, err)
	}
	raw2, err := Marshal(decoded)
	if err != nil {
		t.Fatalf("re-marshal %T: %v", decoded, err)
	}
	if !bytes.Equal(raw, raw2) {
		t.Fatalf("wire bytes mismatch on %T:\ngot:  %x\nwant: %x", obj, raw2, raw)
	}
	return decoded
}

func TestUserFlagsAndFlags2RoundTrip(t *testing.T) {
	u := &User{
		Self:              true,
		Verified:          true,
		Premium:           true,
		CloseFriend:       true, // flags2.2
		StoriesHidden:     true, // flags2.3
		Id:                100001,
		AccessHash:        Ptr(int64(99887766)),
		FirstName:         Ptr("Alice"),
		Username:          Ptr("alice"),
		Phone:             Ptr("15550001001"),
		LangCode:          Ptr("zh-hans"),
		SendPaidMessagesStars: Ptr(int64(42)), // flags2.15
	}
	dec := roundTrip(t, u).(*User)
	if !dec.Self || !dec.Verified || !dec.Premium || !dec.CloseFriend || !dec.StoriesHidden {
		t.Fatalf("flags/flags2 bools lost: %+v", dec)
	}
	if dec.Id != 100001 || *dec.AccessHash != 99887766 || *dec.FirstName != "Alice" || *dec.Username != "alice" || *dec.SendPaidMessagesStars != 42 {
		t.Fatalf("decoded fields mismatch: %+v", dec)
	}
}

func TestMessageSharedFlagBitRoundTrip(t *testing.T) {
	// Test shared flag bit 10 (views + forwards), where only views is explicitly set.
	m := &Message{
		Out:     true,
		Id:      77,
		PeerId:  &PeerUser{UserId: 123},
		Date:    1700000000,
		Message: "hello world",
		Views:   Ptr(int32(55)),
		// Forwards left nil intentionally: shared flags.10 must encode 0 cleanly!
	}
	dec := roundTrip(t, m).(*Message)
	if !dec.Out || dec.Id != 77 || dec.Message != "hello world" {
		t.Fatalf("message mismatch: %+v", dec)
	}
	if dec.Views == nil || *dec.Views != 55 || dec.Forwards == nil || *dec.Forwards != 0 {
		t.Fatalf("shared flag bit views/forwards mismatch: views=%v forwards=%v", dec.Views, dec.Forwards)
	}
}

func TestInputMediaUploadedPhotoSharedFlagBit(t *testing.T) {
	p := &InputMediaUploadedPhoto{
		Spoiler:   true,
		LivePhoto: true,
		File:      &InputFile{Id: 1, Parts: 2, Name: "a.jpg", Md5Checksum: "abc"},
		Video:     &InputDocumentEmpty{},
	}
	dec := roundTrip(t, p).(*InputMediaUploadedPhoto)
	if !dec.Spoiler || !dec.LivePhoto {
		t.Fatalf("flags mismatch: %+v", dec)
	}
	if _, ok := dec.Video.(*InputDocumentEmpty); !ok {
		t.Fatalf("expected InputDocumentEmpty, got %T", dec.Video)
	}

	// Verify that setting LivePhoto=true with nil Video returns an explicit error instead of corrupting wire bytes.
	bad := &InputMediaUploadedPhoto{
		LivePhoto: true,
		File:      &InputFile{Id: 1, Parts: 1, Name: "a.jpg"},
	}
	if _, err := Marshal(bad); err == nil {
		t.Fatal("expected error when shared flag bit is set with nil boxed Video")
	}
}

func TestInvokeWithLayerInitConnectionAndContainers(t *testing.T) {
	req := &InvokeWithLayerRequest{
		Layer: Layer,
		Query: &InitConnectionRequest{
			ApiId:          17349,
			DeviceModel:    "PC",
			SystemVersion:  "Windows 11",
			AppVersion:     "6.0",
			SystemLangCode: "zh-hans",
			LangPack:       "tdesktop",
			LangCode:       "zh-hans",
			Query:          &HelpGetConfigRequest{},
		},
	}
	dec := roundTrip(t, req).(*InvokeWithLayerRequest)
	initConn := dec.Query.(*InitConnectionRequest)
	if initConn.ApiId != 17349 {
		t.Fatalf("api_id mismatch: %d", initConn.ApiId)
	}
	if _, ok := initConn.Query.(*HelpGetConfigRequest); !ok {
		t.Fatalf("expected HelpGetConfigRequest, got %T", initConn.Query)
	}

	// FutureSalts (bare vector<future_salt>)
	fs := &FutureSalts{
		ReqMsgId: 12345,
		Now:      1700000100,
		Salts: []FutureSalt{
			{ValidSince: 100, ValidUntil: 200, Salt: 999},
			{ValidSince: 200, ValidUntil: 300, Salt: 1000},
		},
	}
	decFS := roundTrip(t, fs).(*FutureSalts)
	if len(decFS.Salts) != 2 || decFS.Salts[1].Salt != 1000 {
		t.Fatalf("FutureSalts mismatch: %+v", decFS)
	}

	// MsgContainer + GzipPacked + RPCResult
	mc := &MsgContainer{
		Messages: []ContainerMessage{
			{MsgID: 1001, SeqNo: 1, Body: &PingRequest{PingId: 42}},
			{MsgID: 1002, SeqNo: 3, Body: &GzipPacked{Inner: &RPCResult{ReqMsgID: 1001, Result: &Pong{MsgId: 1001, PingId: 42}}}},
		},
	}
	raw, err := Marshal(mc)
	if err != nil {
		t.Fatal(err)
	}
	decMC, err := Unmarshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	gotMC := decMC.(*MsgContainer)
	if len(gotMC.Messages) != 2 {
		t.Fatalf("expected 2 container messages, got %d", len(gotMC.Messages))
	}
	gz := gotMC.Messages[1].Body.(*GzipPacked)
	res := gz.Inner.(*RPCResult)
	pong := res.Result.(*Pong)
	if pong.PingId != 42 {
		t.Fatalf("pong ping_id mismatch: %d", pong.PingId)
	}
}
