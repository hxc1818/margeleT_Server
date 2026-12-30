package e2e

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"io"
	"log"
	"math/bits"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/blob"
	"github.com/hxc1818/margeleT_Server/internal/bus"
	"github.com/hxc1818/margeleT_Server/internal/config"
	"github.com/hxc1818/margeleT_Server/internal/rpc"
	"github.com/hxc1818/margeleT_Server/internal/stickers"
	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/transport"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func buildStrictTransferBOCForE2E(destUQ, senderUQ string, amountNano int64) []byte {
	destRaw, _ := base64.RawURLEncoding.DecodeString(destUQ)
	destWC := destRaw[1]
	destHash := destRaw[2:34]

	senderRaw, _ := base64.RawURLEncoding.DecodeString(senderUQ)
	senderHash := senderRaw[2:34]

	packBits := func(write func(pBit func(uint64), pBits func(uint64, int))) ([]byte, byte) {
		var buf []byte
		var cur byte
		var cb int
		pBit := func(bit uint64) {
			cur = (cur << 1) | byte(bit&1)
			cb++
			if cb == 8 {
				buf = append(buf, cur)
				cur = 0
				cb = 0
			}
		}
		pBits := func(val uint64, n int) {
			for i := n - 1; i >= 0; i-- {
				pBit((val >> i) & 1)
			}
		}
		write(pBit, pBits)
		padded := cb > 0
		if cb > 0 {
			pBit(1)
			for cb != 0 {
				pBit(0)
			}
		}
		d2 := byte(len(buf) * 2)
		if padded {
			d2--
		}
		return buf, d2
	}

	// cell0: ext_in_msg_info$10 + addr_none$00 + addr_std$10(0, senderHash) + import_fee=0(4) + hasInit=1 + init=^Cell + body=^Cell
	rBuf, rd2 := packBits(func(pBit func(uint64), pBits func(uint64, int)) {
		pBits(0b1000100, 7)
		pBits(0, 8)
		for _, x := range senderHash {
			pBits(uint64(x), 8)
		}
		pBits(0, 4)
		pBit(1)
		pBit(1)
		pBit(1)
	})
	cell0 := append([]byte{0x02, rd2}, rBuf...)
	cell0 = append(cell0, 1, 2)

	// cell1: StateInit decoy
	statePayload := bytes.Repeat([]byte{0x11}, 36)
	cell1 := append([]byte{0x00, byte(len(statePayload) * 2)}, statePayload...)

	// cell2: external body containing signature noise matching decoy amount + ref to cell3
	decoySingle := store.BuildTestTransferBOC(destUQ, 900_000_000_000_000)
	cell2Data := append([]byte(nil), decoySingle[14:]...)
	cell2 := append([]byte{0x01, decoySingle[13]}, cell2Data...)
	cell2 = append(cell2, 3)

	// cell3: strict MessageRelaxed for exact amountNano
	mBuf, md2 := packBits(func(pBit func(uint64), pBits func(uint64, int)) {
		pBits(0b011000, 6) // int_msg_info$0, ihr_disabled=1, bounce=1, bounced=0, src=addr_none$00
		pBits(0b100, 3)    // dest=addr_std$10, anycast=0
		pBits(uint64(destWC), 8)
		for _, x := range destHash {
			pBits(uint64(x), 8)
		}
		amt := uint64(amountNano)
		gb := (bits.Len64(amt) + 7) / 8
		if gb == 0 {
			gb = 1
		}
		pBits(uint64(gb), 4)
		pBits(amt, gb*8)
		pBit(0)      // extra_currencies=0
		pBits(0, 4)  // ihr_fee=0
		pBits(0, 4)  // fwd_fee=0
		pBits(0, 64) // created_lt=0
		pBits(0, 32) // created_at=0
		pBit(0)      // init=0
		pBit(0)      // body=0
	})
	cell3 := append([]byte{0x00, md2}, mBuf...)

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
	return boc
}

func TestParityAuditEndToEnd(t *testing.T) {
	// Mock upstream sticker bridge (so CI never requires internet access).
	var fileDownloadCalls atomic.Int32
	webpBytes := append([]byte("RIFF\x30\x00\x00\x00WEBPVP8 "), bytes.Repeat([]byte{0x2A}, 64)...)
	thumbBytes := append([]byte("RIFF\x20\x00\x00\x00WEBPVP8 "), bytes.Repeat([]byte{0x3B}, 32)...)
	tgsBytes := []byte{0x1f, 0x8b, 0x08, 0x00, 0x01, 0x02, 0x03, 0x04}

	mockBridgeSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/searchStickerSet":
			var body struct {
				Query string `json:"query"`
				Kind  string `json:"kind"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Kind == "custom_emoji" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"ok": true,
					"result": map[string]any{
						"stickerSets": []any{
							map[string]any{
								"name":  "AuditCustomEmoji",
								"title": "Audit Emoji Pack",
								"kind":  "custom_emoji",
								"type":  "animated",
								"stickers": []any{
									map[string]any{
										"file_id":     "AUDIT_EMOJI_TGS",
										"emoji":       "🔥",
										"width":       100,
										"height":      100,
										"format":      "animated",
										"is_animated": true,
									},
								},
							},
						},
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": true,
				"result": map[string]any{
					"stickerSets": []any{
						map[string]any{
							"name":  "MockCats",
							"title": "Mock Cat Stickers",
							"kind":  "regular",
							"type":  "static",
							"stickers": []any{
								map[string]any{
									"file_id": "CAT_STATIC_1",
									"emoji":   "🐱",
									"width":   512,
									"height":  512,
									"format":  "static",
									"thumb": map[string]any{
										"file_id": "CAT_THUMB_1",
										"width":   128,
										"height":  128,
									},
								},
							},
						},
					},
				},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/getStickerSetByName":
			var body struct {
				Name string `json:"name"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Name == "DirectByNamePack" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"ok": true,
					"result": map[string]any{
						"name":  "DirectByNamePack",
						"title": "Direct Resolved Pack",
						"kind":  "regular",
						"type":  "animated",
						"stickers": []any{
							map[string]any{
								"file_id":        "DIRECT_TGS_1",
								"file_unique_id": "UNIQ_DIRECT_1",
								"emoji":          "🎉",
								"width":          512,
								"height":         512,
								"format":         "animated",
								"is_animated":    true,
							},
						},
					},
				})
				return
			}
			http.NotFound(w, r)
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/file/"):
			switch {
			case strings.Contains(r.URL.Path, "CAT_STATIC_1"):
				fileDownloadCalls.Add(1)
				_, _ = w.Write(webpBytes)
			case strings.Contains(r.URL.Path, "CAT_THUMB_1"):
				_, _ = w.Write(thumbBytes)
			default:
				_, _ = w.Write(tgsBytes)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer mockBridgeSrv.Close()
	t.Setenv("MARGELET_STICKER_BRIDGE_URL", mockBridgeSrv.URL)

	tmp := t.TempDir()
	epg, err := store.StartEmbeddedPG(filepath.Join(tmp, "pg"))
	if err != nil {
		t.Fatalf("StartEmbeddedPG: %v", err)
	}
	defer func() { _ = epg.Stop() }()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	st, err := store.Open(ctx, epg.DSN)
	if err != nil {
		t.Fatalf("Open store: %v", err)
	}
	defer st.Close()

	bs, err := blob.NewLocalStore(filepath.Join(tmp, "blobs"))
	if err != nil {
		t.Fatalf("NewLocalStore: %v", err)
	}

	rsaKey, err := crypto.GenerateRSA2048()
	if err != nil {
		t.Fatal(err)
	}
	tcpLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcpLn.Close()
	tcpAddr := tcpLn.Addr().(*net.TCPAddr)

	cfg := &config.Config{
		MTProtoAddr:   tcpLn.Addr().String(),
		AdvertiseHost: "127.0.0.1",
		AdvertisePort: int32(tcpAddr.Port),
		DCID:          2,
		ServerName:    "margeleT Parity Audit",
	}

	eb := bus.NewEventBus()
	codes := &captureCodeSender{codes: make(map[string]string)}
	router := rpc.NewRouter(cfg, st, bs, eb, codes, log.New(io.Discard, "", 0))
	mtpSrv := session.NewServer(rsaKey, st, eb, router, log.New(io.Discard, "", 0))
	go func() {
		for {
			conn, err := tcpLn.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				tc, err := transport.AcceptServerConn(c)
				if err != nil {
					_ = c.Close()
					return
				}
				mtpSrv.ServeConn(ctx, tc)
			}(conn)
		}
	}()

	block, _ := pem.Decode([]byte(rsaKey.PublicPEM))
	pubKey, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	cliA := dialMTPClient(t, tcpLn.Addr().String(), cfg.DCID, pubKey, rsaKey.Fingerprint)
	defer cliA.Close()
	cliB := dialMTPClient(t, tcpLn.Addr().String(), cfg.DCID, pubKey, rsaKey.Fingerprint)
	defer cliB.Close()

	signUp := func(cli *mtpClient, phone, first string) *tl.User {
		sentObj, err := cli.Invoke(&tl.AuthSendCodeRequest{
			PhoneNumber: phone,
			ApiId:       17349,
			ApiHash:     "test",
			Settings:    &tl.CodeSettings{},
		})
		if err != nil {
			t.Fatalf("auth.sendCode %s: %v", phone, err)
		}
		sent := sentObj.(*tl.AuthSentCode)
		authObj, err := cli.Invoke(&tl.AuthSignUpRequest{
			PhoneNumber:   phone,
			PhoneCodeHash: sent.PhoneCodeHash,
			FirstName:     first,
			LastName:      "Audit",
		})
		if err != nil {
			t.Fatalf("auth.signUp %s: %v", phone, err)
		}
		return authObj.(*tl.AuthAuthorization).User.(*tl.User)
	}

	uA := signUp(cliA, "+15552220001", "Alice")
	uB := signUp(cliB, "+15552220002", "Bob")
	var aliceAH, bobAH int64
	if uA.AccessHash != nil {
		aliceAH = *uA.AccessHash
	}
	if uB.AccessHash != nil {
		bobAH = *uB.AccessHash
	}
	bobInputUser := &tl.InputUser{UserId: uB.Id, AccessHash: bobAH}
	bobInputPeer := &tl.InputPeerUser{UserId: uB.Id, AccessHash: bobAH}
	aliceInputPeer := &tl.InputPeerUser{UserId: uA.Id, AccessHash: aliceAH}

	drainPushes := func(cli *mtpClient) {
		for {
			select {
			case <-cli.pushCh:
			default:
				return
			}
		}
	}
	waitPush := func(cli *mtpClient, timeout time.Duration, pred func(tl.Object) bool) bool {
		deadline := time.After(timeout)
		for {
			select {
			case obj := <-cli.pushCh:
				if pred(obj) {
					return true
				}
			case <-deadline:
				return false
			}
		}
	}

	// -------------------------------------------------------------------------
	// 1. Android Layer-237 Compat + Basic Group Creation + Dialogs & Services
	// -------------------------------------------------------------------------
	if _, err := cliA.Invoke(&tl.AndroidMessagesCreateChatRequest{
		Users: []tl.InputUserClass{bobInputUser},
		Title: "   ",
	}); err == nil || !strings.Contains(err.Error(), "CHAT_TITLE") {
		t.Fatalf("expected NO_CHAT_TITLE / CHAT_TITLE error for blank title, got %v", err)
	}

	drainPushes(cliB)
	createChatObj, err := cliA.Invoke(&tl.AndroidMessagesCreateChatRequest{
		Users: []tl.InputUserClass{bobInputUser},
		Title: "Android Group",
	})
	if err != nil {
		t.Fatalf("AndroidMessagesCreateChatRequest(0x0034a818): %v", err)
	}
	createUpds := createChatObj.(*tl.MessagesInvitedUsers).Updates.(*tl.Updates)
	var groupChat *tl.Chat
	for _, c := range createUpds.Chats {
		if ch, ok := c.(*tl.Chat); ok && ch.Title == "Android Group" {
			groupChat = ch
			break
		}
	}
	if groupChat == nil {
		t.Fatalf("expected Chat in AndroidMessagesCreateChat response, got %#v", createUpds.Chats)
	}

	// Other legacy Android compat constructors decode without unknown constructor ID errors.
	if _, err := cliA.Invoke(&tl.AndroidMessagesGetAllChatsRequest{}); err != nil {
		t.Fatalf("AndroidMessagesGetAllChatsRequest(0x875f74be): %v", err)
	}
	if _, err := cliA.Invoke(&tl.AndroidMessagesGetMessagesRequest{Id: []int32{1}}); err != nil {
		t.Fatalf("AndroidMessagesGetMessagesRequest(0x4222fa74): %v", err)
	}
	if _, err := cliA.Invoke(&tl.LegacyUpdatesGetDifferenceRequest{Pts: 1, Date: 1, Qts: 0}); err != nil {
		t.Fatalf("LegacyUpdatesGetDifferenceRequest(0x25939651): %v", err)
	}

	// Verify group visible in both Alice and Bob dialogs & initial MessageActionChatCreate exists.
	hasChatDialog := func(cli *mtpClient, title string) bool {
		dObj, err := cli.Invoke(&tl.MessagesGetDialogsRequest{
			OffsetPeer: &tl.InputPeerEmpty{},
			Limit:      50,
		})
		if err != nil {
			t.Fatalf("messages.getDialogs: %v", err)
		}
		var chats []tl.ChatClass
		switch d := dObj.(type) {
		case *tl.MessagesDialogs:
			chats = d.Chats
		case *tl.MessagesDialogsSlice:
			chats = d.Chats
		}
		for _, c := range chats {
			switch cv := c.(type) {
			case *tl.Chat:
				if cv.Title == title {
					return true
				}
			case *tl.Channel:
				if cv.Title == title {
					return true
				}
			}
		}
		return false
	}
	if !hasChatDialog(cliA, "Android Group") || !hasChatDialog(cliB, "Android Group") {
		t.Fatalf("expected 'Android Group' in both Alice and Bob dialogs")
	}

	groupPeer := &tl.InputPeerChat{ChatId: groupChat.Id}
	getHistoryMsgs := func(cli *mtpClient, peer tl.InputPeerClass) []tl.MessageClass {
		hObj, err := cli.Invoke(&tl.MessagesGetHistoryRequest{Peer: peer, Limit: 30})
		if err != nil {
			t.Fatalf("messages.getHistory: %v", err)
		}
		switch h := hObj.(type) {
		case *tl.MessagesMessages:
			return h.Messages
		case *tl.MessagesMessagesSlice:
			return h.Messages
		case *tl.MessagesChannelMessages:
			return h.Messages
		default:
			t.Fatalf("unexpected history response type %T", hObj)
			return nil
		}
	}

	groupMsgs := getHistoryMsgs(cliB, groupPeer)
	var foundChatCreate bool
	for _, m := range groupMsgs {
		if ms, ok := m.(*tl.MessageService); ok {
			if ac, ok := ms.Action.(*tl.MessageActionChatCreate); ok && ac.Title == "Android Group" {
				foundChatCreate = true
			}
		}
	}
	if !foundChatCreate {
		t.Fatalf("expected MessageActionChatCreate in group history, got %#v", groupMsgs)
	}

	// Entities + Rich Media (Dice, Geo, Contact) inside group.
	ents := []tl.MessageEntityClass{
		&tl.MessageEntityBold{Offset: 0, Length: 5},
		&tl.MessageEntityCode{Offset: 6, Length: 4},
	}
	if _, err := cliA.Invoke(&tl.MessagesSendMessageRequest{
		Peer:     groupPeer,
		Message:  "Hello code!",
		RandomId: time.Now().UnixNano(),
		Entities: &ents,
	}); err != nil {
		t.Fatalf("send entity msg: %v", err)
	}
	for _, media := range []tl.InputMediaClass{
		&tl.InputMediaDice{Emoticon: "🎲"},
		&tl.InputMediaGeoPoint{GeoPoint: &tl.InputGeoPoint{Lat: 37.7749, Long: -122.4194}},
		&tl.InputMediaContact{PhoneNumber: "+15550009999", FirstName: "Cathy", LastName: "Tester"},
	} {
		if _, err := cliA.Invoke(&tl.MessagesSendMediaRequest{
			Peer:     groupPeer,
			Media:    media,
			RandomId: time.Now().UnixNano(),
		}); err != nil {
			t.Fatalf("send rich media %T: %v", media, err)
		}
	}
	bobGroupMsgs := getHistoryMsgs(cliB, groupPeer)
	var sawEnts, sawDice, sawGeo, sawContact bool
	for _, mc := range bobGroupMsgs {
		msg, ok := mc.(*tl.Message)
		if !ok {
			continue
		}
		if msg.Message == "Hello code!" && msg.Entities != nil && len(*msg.Entities) == 2 {
			sawEnts = true
		}
		switch mv := msg.Media.(type) {
		case *tl.MessageMediaDice:
			if mv.Emoticon == "🎲" && mv.Value >= 1 && mv.Value <= 6 {
				sawDice = true
			}
		case *tl.MessageMediaGeo:
			sawGeo = true
		case *tl.MessageMediaContact:
			if mv.PhoneNumber == "+15550009999" {
				sawContact = true
			}
		}
	}
	if !sawEnts || !sawDice || !sawGeo || !sawContact {
		t.Fatalf("rich message roundtrip failed: ents=%v dice=%v geo=%v contact=%v", sawEnts, sawDice, sawGeo, sawContact)
	}

	// Supergroup / Channel creation + Android inviteToChannel + history.
	chObj, err := cliA.Invoke(&tl.ChannelsCreateChannelRequest{
		Megagroup: true,
		Title:     "Parity Supergroup",
		About:     "Channel parity audit",
	})
	if err != nil {
		t.Fatalf("channels.createChannel: %v", err)
	}
	var parityCh *tl.Channel
	for _, c := range chObj.(*tl.Updates).Chats {
		if ch, ok := c.(*tl.Channel); ok && ch.Title == "Parity Supergroup" {
			parityCh = ch
			break
		}
	}
	if parityCh == nil || parityCh.AccessHash == nil {
		t.Fatalf("missing created Channel: %#v", chObj)
	}
	chInput := &tl.InputChannel{ChannelId: parityCh.Id, AccessHash: *parityCh.AccessHash}
	chPeer := &tl.InputPeerChannel{ChannelId: parityCh.Id, AccessHash: *parityCh.AccessHash}
	if _, err := cliA.Invoke(&tl.AndroidChannelsInviteToChannelRequest{
		Channel: chInput,
		Users:   []tl.InputUserClass{bobInputUser},
	}); err != nil {
		t.Fatalf("AndroidChannelsInviteToChannelRequest(0x199f3a6c): %v", err)
	}
	if !hasChatDialog(cliB, "Parity Supergroup") {
		t.Fatalf("expected 'Parity Supergroup' in Bob's dialogs after invite")
	}
	chMsgs := getHistoryMsgs(cliB, chPeer)
	var sawChCreate bool
	for _, mc := range chMsgs {
		if ms, ok := mc.(*tl.MessageService); ok {
			if ac, ok := ms.Action.(*tl.MessageActionChannelCreate); ok && ac.Title == "Parity Supergroup" {
				sawChCreate = true
			}
		}
	}
	if !sawChCreate {
		t.Fatalf("expected MessageActionChannelCreate in supergroup history")
	}

	// -------------------------------------------------------------------------
	// 2. Mutual Delete, Mutual Edit, Reactions, Pins, StartBot
	// -------------------------------------------------------------------------
	sendDM := func(text string) int32 {
		obj, err := cliA.Invoke(&tl.MessagesSendMessageRequest{
			Peer:     bobInputPeer,
			Message:  text,
			RandomId: time.Now().UnixNano(),
		})
		if err != nil {
			t.Fatalf("sendDM %q: %v", text, err)
		}
		switch v := obj.(type) {
		case *tl.UpdateShortSentMessage:
			return v.Id
		case *tl.Updates:
			for _, u := range v.Updates {
				if un, ok := u.(*tl.UpdateNewMessage); ok {
					return un.Message.(*tl.Message).Id
				}
			}
		}
		t.Fatalf("unexpected sendDM return type %T", obj)
		return 0
	}
	findTextMsg := func(msgs []tl.MessageClass, needle string) *tl.Message {
		for _, mc := range msgs {
			if m, ok := mc.(*tl.Message); ok && strings.Contains(m.Message, needle) {
				return m
			}
		}
		return nil
	}

	msg1ID := sendDM("dm-alpha")
	msg2ID := sendDM("dm-beta")

	// Mutual Edit + Live Push
	drainPushes(cliB)
	editedText := "dm-alpha-edited"
	if _, err := cliA.Invoke(&tl.MessagesEditMessageRequest{
		Peer:    bobInputPeer,
		Id:      msg1ID,
		Message: &editedText,
	}); err != nil {
		t.Fatalf("messages.editMessage: %v", err)
	}
	if !waitPush(cliB, 2*time.Second, func(o tl.Object) bool {
		u, ok := o.(*tl.Updates)
		if !ok {
			return false
		}
		for _, item := range u.Updates {
			if em, ok := item.(*tl.UpdateEditMessage); ok {
				if m, ok := em.Message.(*tl.Message); ok && m.Message == editedText {
					return true
				}
			}
		}
		return false
	}) {
		t.Fatalf("Bob did not receive UpdateEditMessage push")
	}
	bobMsg1 := findTextMsg(getHistoryMsgs(cliB, aliceInputPeer), editedText)
	if bobMsg1 == nil || bobMsg1.EditDate == nil {
		t.Fatalf("Bob history missing edited message or EditDate: %+v", bobMsg1)
	}

	// Reactions across peers
	reacts := []tl.ReactionClass{&tl.ReactionEmoji{Emoticon: "🔥"}}
	if _, err := cliA.Invoke(&tl.MessagesSendReactionRequest{
		Peer:     bobInputPeer,
		MsgId:    msg1ID,
		Reaction: &reacts,
	}); err != nil {
		t.Fatalf("messages.sendReaction: %v", err)
	}
	bobMsg1AfterReact := findTextMsg(getHistoryMsgs(cliB, aliceInputPeer), editedText)
	if bobMsg1AfterReact == nil || bobMsg1AfterReact.Reactions == nil {
		t.Fatalf("Bob message missing mutual reactions: %+v", bobMsg1AfterReact)
	}

	// Pins across peers (mutual vs PmOneside)
	if _, err := cliA.Invoke(&tl.MessagesUpdatePinnedMessageRequest{
		Peer:      bobInputPeer,
		Id:        msg1ID,
		PmOneside: false,
	}); err != nil {
		t.Fatalf("messages.updatePinnedMessage(mutual): %v", err)
	}
	if _, err := cliA.Invoke(&tl.MessagesUpdatePinnedMessageRequest{
		Peer:      bobInputPeer,
		Id:        msg2ID,
		PmOneside: true,
	}); err != nil {
		t.Fatalf("messages.updatePinnedMessage(oneside): %v", err)
	}
	bobHistPin := getHistoryMsgs(cliB, aliceInputPeer)
	if m := findTextMsg(bobHistPin, editedText); m == nil || !m.Pinned {
		t.Fatalf("expected Bob msg1 Pinned=true, got %+v", m)
	}
	if m := findTextMsg(bobHistPin, "dm-beta"); m == nil || m.Pinned {
		t.Fatalf("expected Bob msg2 Pinned=false on PmOneside, got %+v", m)
	}

	// Mutual delete: Revoke=false deletes only caller; Revoke=true deletes both & pushes UpdateDeleteMessages
	if _, err := cliA.Invoke(&tl.MessagesDeleteMessagesRequest{Revoke: false, Id: []int32{msg1ID}}); err != nil {
		t.Fatalf("messages.deleteMessages(Revoke=false): %v", err)
	}
	if findTextMsg(getHistoryMsgs(cliA, bobInputPeer), editedText) != nil {
		t.Fatalf("expected msg1 deleted from Alice")
	}
	if findTextMsg(getHistoryMsgs(cliB, aliceInputPeer), editedText) == nil {
		t.Fatalf("expected msg1 still present for Bob after Revoke=false")
	}

	drainPushes(cliB)
	if _, err := cliA.Invoke(&tl.MessagesDeleteMessagesRequest{Revoke: true, Id: []int32{msg2ID}}); err != nil {
		t.Fatalf("messages.deleteMessages(Revoke=true): %v", err)
	}
	if !waitPush(cliB, 2*time.Second, func(o tl.Object) bool {
		u, ok := o.(*tl.Updates)
		if !ok {
			return false
		}
		for _, item := range u.Updates {
			if _, ok := item.(*tl.UpdateDeleteMessages); ok {
				return true
			}
		}
		return false
	}) {
		t.Fatalf("Bob did not receive UpdateDeleteMessages push on Revoke=true")
	}
	if findTextMsg(getHistoryMsgs(cliB, aliceInputPeer), "dm-beta") != nil {
		t.Fatalf("expected msg2 mutually deleted from Bob on Revoke=true")
	}

	// Mutual deleteHistory(Revoke=true)
	msg3ID := sendDM("dm-gamma")
	if _, err := cliA.Invoke(&tl.MessagesDeleteHistoryRequest{
		Revoke: true,
		Peer:   bobInputPeer,
		MaxId:  msg3ID,
	}); err != nil {
		t.Fatalf("messages.deleteHistory(Revoke=true): %v", err)
	}
	if findTextMsg(getHistoryMsgs(cliB, aliceInputPeer), "dm-gamma") != nil {
		t.Fatalf("expected dm-gamma mutually cleared for Bob")
	}

	// messages.startBot
	if _, err := cliA.Invoke(&tl.MessagesStartBotRequest{
		Bot:        bobInputUser,
		Peer:       bobInputPeer,
		RandomId:   time.Now().UnixNano(),
		StartParam: "ref42",
	}); err != nil {
		t.Fatalf("messages.startBot: %v", err)
	}
	if findTextMsg(getHistoryMsgs(cliB, aliceInputPeer), "/start ref42") == nil {
		t.Fatalf("expected '/start ref42' delivered via messages.startBot")
	}

	// -------------------------------------------------------------------------
	// 3. GRAM Wallet: BackupEnabled, appConfigHash=5, Strict 50 GRAM BOC, EmulateTrace
	// -------------------------------------------------------------------------
	appCfgObj, err := cliA.Invoke(&tl.HelpGetAppConfigRequest{Hash: 0})
	if err != nil {
		t.Fatalf("help.getAppConfig: %v", err)
	}
	appCfg := appCfgObj.(*tl.HelpAppConfig)
	if appCfg.Hash != 5 {
		t.Fatalf("expected appConfig.Hash=5, got %d", appCfg.Hash)
	}

	wStateA := func() *tl.WalletState {
		obj, err := cliA.Invoke(&tl.WalletGetStateRequest{})
		if err != nil {
			t.Fatalf("wallet.getState(A): %v", err)
		}
		return obj.(*tl.WalletState)
	}()
	if !wStateA.BackupEnabled {
		t.Fatalf("expected WalletState.BackupEnabled=true")
	}
	wStateB := func() *tl.WalletState {
		obj, err := cliB.Invoke(&tl.WalletGetStateRequest{})
		if err != nil {
			t.Fatalf("wallet.getState(B): %v", err)
		}
		return obj.(*tl.WalletState)
	}()

	const transferNano = int64(50_000_000_000) // 50 GRAM
	strictBOC := buildStrictTransferBOCForE2E(wStateB.Address, wStateA.Address, transferNano)
	sendWObj, err := cliA.Invoke(&tl.WalletSendTransferRequest{
		DataNormal: strictBOC,
		UserId:     bobInputUser,
		RandomId:   time.Now().UnixNano(),
	})
	if err != nil {
		t.Fatalf("wallet.sendTransfer(50 GRAM strict BOC): %v", err)
	}
	var gotBodyHash string
	for _, u := range sendWObj.(*tl.Updates).Updates {
		if stx, ok := u.(*tl.UpdateSentWalletTransaction); ok {
			gotBodyHash = stx.MsgHash
		}
	}
	if gotBodyHash == "" {
		t.Fatalf("expected non-empty MsgHash in UpdateSentWalletTransaction")
	}
	txsObj, err := cliA.Invoke(&tl.WalletGetTransactionsRequest{Outbound: true, Limit: 10})
	if err != nil {
		t.Fatalf("wallet.getTransactions: %v", err)
	}
	txs := txsObj.(*tl.WalletTransactions)
	if txs.Balance > wStateA.Balance-transferNano {
		t.Fatalf("expected ~50 GRAM deduction, before=%d after=%d", wStateA.Balance, txs.Balance)
	}
	var found50 bool
	for _, tc := range txs.Transactions {
		if wt, ok := tc.(*tl.WalletTransaction); ok && wt.Amount == transferNano {
			found50 = true
		}
	}
	if !found50 {
		t.Fatalf("expected 50 GRAM transaction in wallet.getTransactions: %#v", txs.Transactions)
	}

	emuPayload, _ := json.Marshal(map[string]any{"boc": base64.StdEncoding.EncodeToString(strictBOC)})
	emuPayloadStr := string(emuPayload)
	emuRes, err := cliA.Invoke(&tl.ToncenterPerformApiRequestRequest{
		Post:     true,
		Endpoint: "/api/emulate/v1/emulateTrace",
		Payload:  &emuPayloadStr,
	})
	if err != nil {
		t.Fatalf("toncenter emulateTrace: %v", err)
	}
	var emuMap map[string]any
	if err := json.Unmarshal([]byte(emuRes.(*tl.ToncenterApiResponse).Response.(*tl.DataJSON).Data), &emuMap); err != nil {
		t.Fatalf("emulateTrace JSON parse: %v", err)
	}
	traceInfo := emuMap["trace"].(map[string]any)
	txRoot := emuMap["transactions"].(map[string]any)[traceInfo["tx_hash"].(string)].(map[string]any)
	desc := txRoot["description"].(map[string]any)
	for _, k := range []string{"in_msg", "account_state_before", "account_state_after"} {
		if _, ok := txRoot[k]; !ok {
			t.Fatalf("emulateTrace txRoot missing field %q", k)
		}
	}
	for _, k := range []string{"storage_ph", "compute_ph", "action"} {
		if _, ok := desc[k]; !ok {
			t.Fatalf("emulateTrace description missing field %q", k)
		}
	}

	// -------------------------------------------------------------------------
	// 4. System Sticker Sets + Real Telegram Sticker Bridge + Lazy Blob Caching
	// -------------------------------------------------------------------------
	systemSets := []tl.InputStickerSetClass{
		&tl.InputStickerSetAnimatedEmoji{},
		&tl.InputStickerSetAnimatedEmojiAnimations{},
		&tl.InputStickerSetDice{Emoticon: "🎲"},
		&tl.InputStickerSetPremiumGifts{},
		&tl.InputStickerSetEmojiGenericAnimations{},
		&tl.InputStickerSetEmojiDefaultStatuses{},
		&tl.InputStickerSetEmojiDefaultTopicIcons{},
		&tl.InputStickerSetEmojiChannelDefaultStatuses{},
		&tl.InputStickerSetTonGifts{},
	}
	for _, iss := range systemSets {
		obj, err := cliA.Invoke(&tl.MessagesGetStickerSetRequest{Stickerset: iss, Hash: 0})
		if err != nil {
			t.Fatalf("messages.getStickerSet(%T) failed (must not STICKERSET_INVALID): %v", iss, err)
		}
		mss, ok := obj.(*tl.MessagesStickerSet)
		if !ok || len(mss.Documents) == 0 {
			t.Fatalf("messages.getStickerSet(%T) returned unexpected %#v", iss, obj)
		}
	}

	// Search sticker sets via bridged directory
	foundObj, err := cliA.Invoke(&tl.MessagesSearchStickerSetsRequest{Q: "cat", Hash: 0})
	if err != nil {
		t.Fatalf("messages.searchStickerSets(cat): %v", err)
	}
	foundSets := foundObj.(*tl.MessagesFoundStickerSets)
	var catCover *tl.StickerSetMultiCovered
	for _, sc := range foundSets.Sets {
		if mc, ok := sc.(*tl.StickerSetMultiCovered); ok {
			if st, ok := mc.Set.(*tl.StickerSet); ok && st.ShortName == "MockCats" {
				catCover = mc
				break
			}
		}
	}
	if catCover == nil || len(catCover.Covers) == 0 {
		t.Fatalf("expected MockCats StickerSetMultiCovered with covers, got %#v", foundSets.Sets)
	}
	catDoc := catCover.Covers[0].(*tl.Document)

	// Install set -> receives UpdateNewStickerSet & appears in messages.getAllStickers with InstalledDate
	drainPushes(cliA)
	instObj, err := cliA.Invoke(&tl.MessagesInstallStickerSetRequest{
		Stickerset: &tl.InputStickerSetShortName{ShortName: "MockCats"},
		Archived:   &tl.BoolFalse{},
	})
	if err != nil {
		t.Fatalf("messages.installStickerSet: %v", err)
	}
	if _, ok := instObj.(*tl.MessagesStickerSetInstallResultSuccess); !ok {
		t.Fatalf("expected MessagesStickerSetInstallResultSuccess, got %T", instObj)
	}
	if !waitPush(cliA, 2*time.Second, func(o tl.Object) bool {
		u, ok := o.(*tl.Updates)
		if !ok {
			return false
		}
		for _, item := range u.Updates {
			if _, ok := item.(*tl.UpdateNewStickerSet); ok {
				return true
			}
		}
		return false
	}) {
		t.Fatalf("expected UpdateNewStickerSet push on installStickerSet")
	}
	allObj, err := cliA.Invoke(&tl.MessagesGetAllStickersRequest{Hash: 0})
	if err != nil {
		t.Fatalf("messages.getAllStickers: %v", err)
	}
	var sawInstalledCat bool
	for _, s := range allObj.(*tl.MessagesAllStickers).Sets {
		if ss, ok := s.(*tl.StickerSet); ok && ss.ShortName == "MockCats" && ss.InstalledDate != nil {
			sawInstalledCat = true
		}
	}
	if !sawInstalledCat {
		t.Fatalf("expected MockCats installed in messages.getAllStickers")
	}

	// Direct getStickerSet by short name without prior search
	directObj, err := cliA.Invoke(&tl.MessagesGetStickerSetRequest{
		Stickerset: &tl.InputStickerSetShortName{ShortName: "DirectByNamePack"},
	})
	if err != nil || len(directObj.(*tl.MessagesStickerSet).Documents) == 0 {
		t.Fatalf("direct getStickerSet(DirectByNamePack) failed: %v %#v", err, directObj)
	}

	// Custom emoji search + document attributes
	ceSearchObj, err := cliA.Invoke(&tl.MessagesSearchCustomEmojiRequest{Emoticon: "🔥", Hash: 0})
	if err != nil {
		t.Fatalf("messages.searchCustomEmoji: %v", err)
	}
	ceList := ceSearchObj.(*tl.EmojiList)
	if len(ceList.DocumentId) == 0 {
		t.Fatalf("expected custom emoji document IDs from bridged search")
	}
	ceDocsObj, err := cliA.Invoke(&tl.MessagesGetCustomEmojiDocumentsRequest{DocumentId: ceList.DocumentId[:1]})
	if err != nil {
		t.Fatalf("messages.getCustomEmojiDocuments: %v", err)
	}
	ceDocs := ceDocsObj.(*tl.VectorObject[tl.Object]).Items
	if len(ceDocs) != 1 {
		t.Fatalf("expected 1 custom emoji doc, got %d", len(ceDocs))
	}
	var hasCustomEmojiAttr bool
	for _, attr := range ceDocs[0].(*tl.Document).Attributes {
		if _, ok := attr.(*tl.DocumentAttributeCustomEmoji); ok {
			hasCustomEmojiAttr = true
		}
	}
	if !hasCustomEmojiAttr {
		t.Fatalf("expected DocumentAttributeCustomEmoji on custom emoji doc")
	}

	// upload.getFile on bridged sticker twice: 1st downloads & caches into BlobStore, 2nd serves from cache
	docLoc := &tl.InputDocumentFileLocation{
		Id:            catDoc.Id,
		AccessHash:    catDoc.AccessHash,
		FileReference: catDoc.FileReference,
	}
	dl1, err := cliA.Invoke(&tl.UploadGetFileRequest{Location: docLoc, Offset: 0, Limit: 65536})
	if err != nil || !bytes.Equal(dl1.(*tl.UploadFile).Bytes, webpBytes) {
		t.Fatalf("1st upload.getFile bridged sticker failed: err=%v len=%d", err, len(dl1.(*tl.UploadFile).Bytes))
	}
	dl2, err := cliA.Invoke(&tl.UploadGetFileRequest{Location: docLoc, Offset: 0, Limit: 65536})
	if err != nil || !bytes.Equal(dl2.(*tl.UploadFile).Bytes, webpBytes) {
		t.Fatalf("2nd upload.getFile cached sticker failed: err=%v", err)
	}
	if fileDownloadCalls.Load() != 1 {
		t.Fatalf("expected BlobStore cache hit on 2nd download (upstream calls=%d, want 1)", fileDownloadCalls.Load())
	}

	// Thumb download via ThumbSize="m" and InputStickerSetThumb
	thumbLoc := &tl.InputDocumentFileLocation{
		Id:            catDoc.Id,
		AccessHash:    catDoc.AccessHash,
		FileReference: catDoc.FileReference,
		ThumbSize:     "m",
	}
	dlThumb, err := cliA.Invoke(&tl.UploadGetFileRequest{Location: thumbLoc, Offset: 0, Limit: 65536})
	if err != nil || !bytes.Equal(dlThumb.(*tl.UploadFile).Bytes, thumbBytes) {
		t.Fatalf("upload.getFile sticker thumb failed: err=%v", err)
	}
	setThumbObj, err := cliA.Invoke(&tl.UploadGetFileRequest{
		Location: &tl.InputStickerSetThumb{
			Stickerset: &tl.InputStickerSetID{
				Id:         stickers.StableSetID("MockCats"),
				AccessHash: stickers.StableAccessHash(stickers.StableSetID("MockCats")),
			},
			ThumbVersion: 1,
		},
		Offset: 0,
		Limit:  65536,
	})
	if err != nil || !bytes.Equal(setThumbObj.(*tl.UploadFile).Bytes, thumbBytes) {
		t.Fatalf("upload.getFile InputStickerSetThumb failed: err=%v", err)
	}

	// Send bridged sticker to Bob via messages.sendMedia(InputMediaDocument)
	if _, err := cliA.Invoke(&tl.MessagesSendMediaRequest{
		Peer: bobInputPeer,
		Media: &tl.InputMediaDocument{
			Id: &tl.InputDocument{
				Id:            catDoc.Id,
				AccessHash:    catDoc.AccessHash,
				FileReference: catDoc.FileReference,
			},
		},
		RandomId: time.Now().UnixNano(),
	}); err != nil {
		t.Fatalf("send bridged sticker: %v", err)
	}
	var sawBridgedSticker bool
	for _, mc := range getHistoryMsgs(cliB, aliceInputPeer) {
		msg, ok := mc.(*tl.Message)
		if !ok {
			continue
		}
		if md, ok := msg.Media.(*tl.MessageMediaDocument); ok {
			if d, ok := md.Document.(*tl.Document); ok && d.Id == catDoc.Id {
				for _, attr := range d.Attributes {
					if _, ok := attr.(*tl.DocumentAttributeSticker); ok {
						sawBridgedSticker = true
					}
				}
			}
		}
	}
	if !sawBridgedSticker {
		t.Fatalf("expected Bob to receive bridged sticker MessageMediaDocument with DocumentAttributeSticker")
	}

	// -------------------------------------------------------------------------
	// 5. Auto-Entities (Links / @mentions / UTF-16) & @wallet Username Resolve
	// -------------------------------------------------------------------------
	entityMsgText := "🔥点开 https://t.me/addstickers/Testobjectbig2 和 @wallet 以及 @BotFather #test /start"
	if _, err := cliA.Invoke(&tl.MessagesSendMessageRequest{
		Peer:     bobInputPeer,
		Message:  entityMsgText,
		RandomId: time.Now().UnixNano(),
	}); err != nil {
		t.Fatalf("messages.sendMessage(entities): %v", err)
	}
	var sawEntityMsg *tl.Message
	for _, mc := range getHistoryMsgs(cliB, aliceInputPeer) {
		if msg, ok := mc.(*tl.Message); ok && msg.Message == entityMsgText {
			sawEntityMsg = msg
			break
		}
	}
	if sawEntityMsg == nil || sawEntityMsg.Entities == nil || len(*sawEntityMsg.Entities) < 5 {
		t.Fatalf("expected >=5 auto-parsed entities on fetched message, got %#v", sawEntityMsg)
	}
	var hasStickerURL, hasWalletMention bool
	wantURLLen := int32(len("https://t.me/addstickers/Testobjectbig2"))
	for _, ent := range *sawEntityMsg.Entities {
		switch e := ent.(type) {
		case *tl.MessageEntityUrl:
			// 🔥(2) + "点开 "(3) = offset 5
			if e.Offset == 5 && e.Length == wantURLLen {
				hasStickerURL = true
			}
		case *tl.MessageEntityMention:
			if e.Length == int32(len("@wallet")) {
				hasWalletMention = true
			}
		}
	}
	if !hasStickerURL || !hasWalletMention {
		t.Fatalf("expected URL@UTF16(5,%d) and @wallet mention, got ents=%#v", wantURLLen, *sawEntityMsg.Entities)
	}

	resolvedWalletObj, err := cliA.Invoke(&tl.ContactsResolveUsernameRequest{Username: "@wallet"})
	if err != nil {
		t.Fatalf("contacts.resolveUsername(@wallet): %v", err)
	}
	resolvedWallet := resolvedWalletObj.(*tl.ContactsResolvedPeer)
	if len(resolvedWallet.Users) == 0 {
		t.Fatalf("expected resolved @wallet user, got %+v", resolvedWallet)
	}

	// -------------------------------------------------------------------------
	// 6. Wallet Single-Session Share Fetch & Canonical Raw Toncenter Addresses
	// -------------------------------------------------------------------------
	expObj, err := cliA.Invoke(&tl.WalletExportSecretPhraseRequest{})
	if err != nil {
		t.Fatalf("wallet.exportSecretPhrase(single-session): %v", err)
	}
	expParts := expObj.(*tl.WalletSecretPhraseParts)
	if len(expParts.Dcs) != 3 {
		t.Fatalf("expected 3 DCs, got %+v", expParts)
	}
	var shareSeed [ed25519.SeedSize]byte
	if _, err := rand.Read(shareSeed[:]); err != nil {
		t.Fatal(err)
	}
	sharePub := ed25519.NewKeyFromSeed(shareSeed[:]).Public().(ed25519.PublicKey)
	sameSessShares := make([][]byte, 0, 3)
	for i := 0; i < 3; i++ {
		// Intentionally do NOT change cliA.sessionID to verify single-session clients reconstruct phrase cleanly.
		partObj, perr := cliA.Invoke(&tl.WalletFetchEncryptedSecretPhrasePartRequest{
			Token:     expParts.Token,
			PublicKey: []byte(sharePub),
		})
		if perr != nil {
			t.Fatalf("single-session fetchEncryptedSecretPhrasePart[%d]: %v", i, perr)
		}
		opened, oerr := store.OpenWalletPhrasePart(shareSeed[:], partObj.(*tl.WalletEncryptedSecretPhrasePart).Data)
		if oerr != nil {
			t.Fatalf("OpenWalletPhrasePart[%d]: %v", i, oerr)
		}
		sameSessShares = append(sameSessShares, opened)
	}
	rebuiltSeed, err := store.CombineWalletSeedXOR(sameSessShares)
	if err != nil {
		t.Fatalf("CombineWalletSeedXOR: %v", err)
	}
	rebuiltMnemonic := strings.Join(strings.Fields(strings.TrimSpace(string(rebuiltSeed))), " ")
	if !store.ValidateMnemonic(rebuiltMnemonic) {
		t.Fatalf("single-session rebuilt mnemonic invalid: %q", rebuiltMnemonic)
	}
	_, rebuiltPub, _, err := store.DeriveRotationHalfKey(rebuiltMnemonic)
	if err != nil || !bytes.Equal(rebuiltPub, wStateA.PublicKey) {
		t.Fatalf("single-session rebuilt pubkey %x != state pubkey %x", rebuiltPub, wStateA.PublicKey)
	}

	rawNormA, _, _ := store.NormalizeTONAddress(wStateA.Address)
	wantRawUpperA := rawNormA[:2] + strings.ToUpper(rawNormA[2:])
	for _, ep := range []struct {
		path string
		key  string
	}{
		{"/api/v3/walletStates", "wallets"},
		{"/api/v3/accountStates", "accounts"},
	} {
		tcRes, tcErr := cliA.Invoke(&tl.ToncenterPerformApiRequestRequest{
			Endpoint: ep.path,
			Query:    tl.Ptr("address=" + wStateA.Address),
		})
		if tcErr != nil {
			t.Fatalf("%s: %v", ep.path, tcErr)
		}
		var parsed map[string]any
		_ = json.Unmarshal([]byte(tcRes.(*tl.ToncenterApiResponse).Response.(*tl.DataJSON).Data), &parsed)
		arr := parsed[ep.key].([]any)
		first := arr[0].(map[string]any)
		book := parsed["address_book"].(map[string]any)
		if first["address"] != wantRawUpperA || book[wantRawUpperA].(map[string]any)["user_friendly"] != wStateA.Address {
			t.Fatalf("%s canonical raw mismatch: entry=%+v book=%+v wantRaw=%q", ep.path, first, book, wantRawUpperA)
		}
	}

	// -------------------------------------------------------------------------
	// 7. Complete Chinese Language Packs (Desktop + Android)
	// -------------------------------------------------------------------------
	langsObj, err := cliA.Invoke(&tl.LangpackGetLanguagesRequest{LangPack: "tdesktop"})
	if err != nil {
		t.Fatalf("langpack.getLanguages: %v", err)
	}
	langs := langsObj.(*tl.VectorObject[tl.Object]).Items
	var sawZhHansDesktop bool
	for _, lo := range langs {
		if l, ok := lo.(*tl.LangPackLanguage); ok && l.LangCode == "zh-hans" && l.StringsCount > 3000 {
			sawZhHansDesktop = true
		}
	}
	if !sawZhHansDesktop {
		t.Fatalf("expected tdesktop zh-hans with >3000 strings in getLanguages")
	}

	tdPackObj, err := cliA.Invoke(&tl.LangpackGetLangPackRequest{LangPack: "tdesktop", LangCode: "zh-hans"})
	if err != nil {
		t.Fatalf("langpack.getLangPack(tdesktop, zh-hans): %v", err)
	}
	tdPack := tdPackObj.(*tl.LangPackDifference)
	if len(tdPack.Strings) <= 3000 || tdPack.Version < 2 {
		t.Fatalf("expected >3000 strings and version>=2 for tdesktop zh-hans, got len=%d ver=%d", len(tdPack.Strings), tdPack.Version)
	}

	tdDiffObj, err := cliA.Invoke(&tl.LangpackGetDifferenceRequest{LangPack: "tdesktop", LangCode: "zh-hans", FromVersion: 1})
	if err != nil || len(tdDiffObj.(*tl.LangPackDifference).Strings) <= 3000 {
		t.Fatalf("langpack.getDifference(fromVersion=1) failed or empty: err=%v", err)
	}

	andPackObj, err := cliA.Invoke(&tl.LegacyLangpackGetLangPackRequest{LangCode: "zh_hans"})
	if err != nil {
		t.Fatalf("legacy langpack.getLangPack(android, zh_hans): %v", err)
	}
	andPack := andPackObj.(*tl.LangPackDifference)
	if len(andPack.Strings) <= 3000 {
		t.Fatalf("expected >3000 strings for android zh_hans, got len=%d", len(andPack.Strings))
	}
	var sawAndroidPlural bool
	for _, sc := range andPack.Strings {
		if pl, ok := sc.(*tl.LangPackStringPluralized); ok && pl.OtherValue != "" {
			sawAndroidPlural = true
			break
		}
	}
	if !sawAndroidPlural {
		t.Fatalf("expected Android LangPackStringPluralized entries in zh_hans pack")
	}
}
