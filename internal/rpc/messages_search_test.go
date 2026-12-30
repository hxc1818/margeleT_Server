package rpc

import (
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func mustEncodeDocAttrs(t *testing.T, attrs ...tl.DocumentAttributeClass) json.RawMessage {
	t.Helper()
	var attrB64 []string
	for _, a := range attrs {
		raw, err := tl.Marshal(a)
		if err != nil {
			t.Fatalf("tl.Marshal attr: %v", err)
		}
		attrB64 = append(attrB64, base64.StdEncoding.EncodeToString(raw))
	}
	meta := storedMediaMeta{
		FileID:       9001,
		AccessHash:   123,
		MimeType:     "application/octet-stream",
		AttributesTL: attrB64,
	}
	b, err := json.Marshal(meta)
	if err != nil {
		t.Fatalf("marshal meta: %v", err)
	}
	return b
}

func mustEncodeSvcAction(t *testing.T, act tl.MessageActionClass) json.RawMessage {
	t.Helper()
	raw, err := tl.Marshal(act)
	if err != nil {
		t.Fatalf("tl.Marshal action: %v", err)
	}
	b, err := json.Marshal(map[string]string{
		"action_tl": base64.StdEncoding.EncodeToString(raw),
	})
	if err != nil {
		t.Fatalf("marshal svc: %v", err)
	}
	return b
}

func TestMessageMatchesFilterPerTypeAndExcludesStickers(t *testing.T) {
	now := time.Unix(1700000000, 0)
	dur3 := int32(3)

	rows := []struct {
		name string
		row  store.MessageRow
	}{
		{"plain", store.MessageRow{MsgID: 1, Date: now, Message: "hello world"}},
		{"photo", store.MessageRow{MsgID: 2, Date: now, MediaType: "photo", MediaJSON: json.RawMessage(`{"file_id":100}`)}},
		{"videoDoc", store.MessageRow{MsgID: 3, Date: now, MediaType: "document", MediaJSON: mustEncodeDocAttrs(t, &tl.DocumentAttributeVideo{W: 640, H: 480, Duration: 5})}},
		{"roundDoc", store.MessageRow{MsgID: 4, Date: now, MediaType: "document", MediaJSON: mustEncodeDocAttrs(t, &tl.DocumentAttributeVideo{RoundMessage: true, W: 240, H: 240, Duration: 4})}},
		{"voiceDoc", store.MessageRow{MsgID: 5, Date: now, MediaType: "document", MediaJSON: mustEncodeDocAttrs(t, &tl.DocumentAttributeAudio{Voice: true, Duration: 2})}},
		{"musicDoc", store.MessageRow{MsgID: 6, Date: now, MediaType: "document", MediaJSON: mustEncodeDocAttrs(t, &tl.DocumentAttributeAudio{Voice: false, Duration: 180})}},
		{"gifDoc", store.MessageRow{MsgID: 7, Date: now, MediaType: "document", MediaJSON: mustEncodeDocAttrs(t, &tl.DocumentAttributeAnimated{}, &tl.DocumentAttributeVideo{W: 320, H: 320, Nosound: true})}},
		{"stickerDoc", store.MessageRow{MsgID: 8, Date: now, MediaType: "document", MediaJSON: mustEncodeDocAttrs(t, &tl.DocumentAttributeSticker{Alt: "👋", Stickerset: &tl.InputStickerSetEmpty{}}, &tl.DocumentAttributeAnimated{}, &tl.DocumentAttributeVideo{W: 512, H: 512})}},
		{"fileDoc", store.MessageRow{MsgID: 9, Date: now, MediaType: "document", MediaJSON: mustEncodeDocAttrs(t, &tl.DocumentAttributeFilename{FileName: "spec.pdf"})}},
		{"urlText", store.MessageRow{MsgID: 10, Date: now, Message: "check https://t.me/addstickers/Testobjectbig2 now"}},
		{"poll", store.MessageRow{MsgID: 11, Date: now, MediaType: "poll", MediaJSON: json.RawMessage(`{"poll_id":55}`)}},
		{"geo", store.MessageRow{MsgID: 12, Date: now, MediaType: "geo"}},
		{"contact", store.MessageRow{MsgID: 13, Date: now, MediaType: "contact"}},
		{"pinnedText", store.MessageRow{MsgID: 14, Date: now, Message: "important notice"}},
		{"missedCall", store.MessageRow{MsgID: 15, Date: now, MediaType: "service", MediaJSON: mustEncodeSvcAction(t, &tl.MessageActionPhoneCall{CallId: 77, Reason: &tl.PhoneCallDiscardReasonMissed{}})}},
		{"doneCall", store.MessageRow{MsgID: 16, Date: now, MediaType: "service", MediaJSON: mustEncodeSvcAction(t, &tl.MessageActionPhoneCall{CallId: 78, Duration: &dur3})}},
	}
	pinnedSet := map[int32]bool{14: true}

	checks := []struct {
		filter tl.MessagesFilterClass
		want   map[string]bool
	}{
		{&tl.InputMessagesFilterEmpty{}, map[string]bool{"plain": true, "photo": true, "videoDoc": true, "roundDoc": true, "voiceDoc": true, "musicDoc": true, "gifDoc": true, "stickerDoc": true, "fileDoc": true, "urlText": true, "poll": true, "geo": true, "contact": true, "pinnedText": true, "missedCall": true, "doneCall": true}},
		{&tl.InputMessagesFilterPhotos{}, map[string]bool{"photo": true}},
		{&tl.InputMessagesFilterVideo{}, map[string]bool{"videoDoc": true}},
		{&tl.InputMessagesFilterRoundVideo{}, map[string]bool{"roundDoc": true}},
		{&tl.InputMessagesFilterPhotoVideo{}, map[string]bool{"photo": true, "videoDoc": true}},
		{&tl.InputMessagesFilterVoice{}, map[string]bool{"voiceDoc": true}},
		{&tl.InputMessagesFilterRoundVoice{}, map[string]bool{"voiceDoc": true, "roundDoc": true}},
		{&tl.InputMessagesFilterMusic{}, map[string]bool{"musicDoc": true}},
		{&tl.InputMessagesFilterGif{}, map[string]bool{"gifDoc": true}},
		{&tl.InputMessagesFilterDocument{}, map[string]bool{"fileDoc": true}},
		{&tl.InputMessagesFilterUrl{}, map[string]bool{"urlText": true}},
		{&tl.InputMessagesFilterPoll{}, map[string]bool{"poll": true}},
		{&tl.InputMessagesFilterGeo{}, map[string]bool{"geo": true}},
		{&tl.InputMessagesFilterContacts{}, map[string]bool{"contact": true}},
		{&tl.InputMessagesFilterPinned{}, map[string]bool{"pinnedText": true}},
		{&tl.InputMessagesFilterPhoneCalls{Missed: false}, map[string]bool{"missedCall": true, "doneCall": true}},
		{&tl.InputMessagesFilterPhoneCalls{Missed: true}, map[string]bool{"missedCall": true}},
	}

	for _, c := range checks {
		for _, tc := range rows {
			got := messageMatchesFilter(tc.row, c.filter, pinnedSet, 1000001, "alice")
			want := c.want[tc.name]
			if got != want {
				t.Errorf("filter %T on %s: got %v, want %v", c.filter, tc.name, got, want)
			}
		}
	}
}
