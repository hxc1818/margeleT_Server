package e2e

import (
	"context"
	"io"
	"log"
	"net"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hxc1818/margeleT_Server/internal/blob"
	"github.com/hxc1818/margeleT_Server/internal/bus"
	"github.com/hxc1818/margeleT_Server/internal/config"
	"github.com/hxc1818/margeleT_Server/internal/rpc"
	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/transport"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func TestFull1To1FeaturesEndToEnd(t *testing.T) {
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
		BootstrapAddr: ":18081",
		AdvertiseHost: "127.0.0.1",
		AdvertisePort: int32(tcpAddr.Port),
		DCID:          2,
		ServerName:    "margeleT Full 1:1 E2E",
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

	pubKey := &rsaKey.Private.PublicKey
	cliA := dialMTPClient(t, tcpLn.Addr().String(), 2, pubKey, rsaKey.Fingerprint)
	defer cliA.Close()
	cliB := dialMTPClient(t, tcpLn.Addr().String(), 2, pubKey, rsaKey.Fingerprint)
	defer cliB.Close()

	register := func(cli *mtpClient, phone, first string) *tl.User {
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
		_ = codes.Get(phone[1:])
		authObj, err := cli.Invoke(&tl.AuthSignUpRequest{
			PhoneNumber:   phone,
			PhoneCodeHash: sent.PhoneCodeHash,
			FirstName:     first,
			LastName:      "E2E",
		})
		if err != nil {
			t.Fatalf("auth.signUp %s: %v", phone, err)
		}
		return authObj.(*tl.AuthAuthorization).User.(*tl.User)
	}

	alice := register(cliA, "+15550003001", "Alice")
	bob := register(cliB, "+15550003002", "Bob")
	aliceIn := &tl.InputUser{UserId: alice.Id, AccessHash: *alice.AccessHash}
	bobIn := &tl.InputUser{UserId: bob.Id, AccessHash: *bob.AccessHash}
	alicePeer := &tl.InputPeerUser{UserId: alice.Id, AccessHash: *alice.AccessHash}
	bobPeer := &tl.InputPeerUser{UserId: bob.Id, AccessHash: *bob.AccessHash}

	// ============================================================
	// 1. User Blocking (拉黑) + 403 USER_IS_BLOCKED Enforcement
	// ============================================================
	if _, err := cliA.Invoke(&tl.MessagesSendMessageRequest{
		Peer:     bobPeer,
		Message:  "before block",
		RandomId: 1000,
	}); err != nil {
		t.Fatalf("initial send before block: %v", err)
	}
	if _, err := cliA.Invoke(&tl.ContactsBlockRequest{Id: bobPeer}); err != nil {
		t.Fatalf("contacts.block: %v", err)
	}
	blkObj, err := cliA.Invoke(&tl.ContactsGetBlockedRequest{Offset: 0, Limit: 20})
	if err != nil {
		t.Fatalf("contacts.getBlocked: %v", err)
	}
	blkList := blkObj.(*tl.ContactsBlocked)
	if len(blkList.Blocked) != 1 || blkList.Blocked[0].(*tl.PeerBlocked).PeerId.(*tl.PeerUser).UserId != bob.Id {
		t.Fatalf("expected Bob in contacts.getBlocked, got %+v", blkList.Blocked)
	}
	fullBobObj, err := cliA.Invoke(&tl.UsersGetFullUserRequest{Id: bobIn})
	if err != nil {
		t.Fatalf("users.getFullUser blocked: %v", err)
	}
	if !fullBobObj.(*tl.UsersUserFull).FullUser.(*tl.UserFull).Blocked {
		t.Fatalf("expected UserFull.Blocked == true")
	}

	_, err = cliB.Invoke(&tl.MessagesSendMessageRequest{
		Peer:     alicePeer,
		Message:  "blocked attempt",
		RandomId: 1001,
	})
	expectRPCError(t, err, 403, "USER_IS_BLOCKED")

	_, err = cliA.Invoke(&tl.MessagesSendMessageRequest{
		Peer:     bobPeer,
		Message:  "blocker send attempt",
		RandomId: 1002,
	})
	expectRPCError(t, err, 403, "USER_IS_BLOCKED")

	_, err = cliB.Invoke(&tl.PhoneRequestCallRequest{
		UserId:   aliceIn,
		RandomId: 1003,
		GAHash:   make([]byte, 32),
		Protocol: &tl.PhoneCallProtocol{UdpP2p: true, MinLayer: 65, MaxLayer: 92, LibraryVersions: []string{"5.0.0"}},
	})
	expectRPCError(t, err, 403, "USER_IS_BLOCKED")

	if _, err := cliA.Invoke(&tl.ContactsUnblockRequest{Id: bobPeer}); err != nil {
		t.Fatalf("contacts.unblock: %v", err)
	}
	fullBobObj2, err := cliA.Invoke(&tl.UsersGetFullUserRequest{Id: bobIn})
	if err != nil {
		t.Fatalf("users.getFullUser unblocked: %v", err)
	}
	if fullBobObj2.(*tl.UsersUserFull).FullUser.(*tl.UserFull).Blocked {
		t.Fatalf("expected UserFull.Blocked == false after unblock")
	}
	if _, err := cliB.Invoke(&tl.MessagesSendMessageRequest{
		Peer:     alicePeer,
		Message:  "after unblock",
		RandomId: 1004,
	}); err != nil {
		t.Fatalf("send after unblock failed: %v", err)
	}

	// ============================================================
	// 2. 20 3D Star Gifts & Built-in 3D Sticker Pack + CRUD
	// ============================================================
	sgObj, err := cliA.Invoke(&tl.PaymentsGetStarGiftsRequest{Hash: 0})
	if err != nil {
		t.Fatalf("payments.getStarGifts: %v", err)
	}
	sg := sgObj.(*tl.PaymentsStarGifts)
	if len(sg.Gifts) != 20 {
		t.Fatalf("expected 20 Star Gifts, got %d", len(sg.Gifts))
	}
	firstGift := sg.Gifts[0].(*tl.StarGift)
	giftDoc := firstGift.Sticker.(*tl.Document)
	wfObj, err := cliA.Invoke(&tl.UploadGetFileRequest{
		Location: &tl.InputDocumentFileLocation{
			Id:            giftDoc.Id,
			AccessHash:    giftDoc.AccessHash,
			FileReference: giftDoc.FileReference,
		},
		Offset: 0,
		Limit:  512 * 1024,
	})
	if err != nil {
		t.Fatalf("upload.getFile gift sticker: %v", err)
	}
	wf := wfObj.(*tl.UploadFile)
	if len(wf.Bytes) < 1000 || string(wf.Bytes[:4]) != "RIFF" || string(wf.Bytes[8:12]) != "WEBP" {
		t.Fatalf("expected valid 3D WebP >= 1000 bytes, got len=%d", len(wf.Bytes))
	}

	packObj, err := cliA.Invoke(&tl.MessagesGetStickerSetRequest{
		Stickerset: &tl.InputStickerSetShortName{ShortName: "margelet_3d_pack"},
		Hash:       0,
	})
	if err != nil {
		t.Fatalf("messages.getStickerSet margelet_3d_pack: %v", err)
	}
	pack := packObj.(*tl.MessagesStickerSet)
	if len(pack.Documents) != 20 {
		t.Fatalf("expected 20 stickers in margelet_3d_pack, got %d", len(pack.Documents))
	}
	d0 := pack.Documents[0].(*tl.Document)
	d1 := pack.Documents[1].(*tl.Document)
	createdPackObj, err := cliA.Invoke(&tl.StickersCreateStickerSetRequest{
		UserId:    aliceIn,
		Title:     "E2E Custom Pack",
		ShortName: "e2e_custom_pack",
		Stickers: []tl.InputStickerSetItemClass{
			&tl.InputStickerSetItem{
				Document: &tl.InputDocument{Id: d0.Id, AccessHash: d0.AccessHash, FileReference: d0.FileReference},
				Emoji:    "🎁",
			},
		},
	})
	if err != nil {
		t.Fatalf("stickers.createStickerSet: %v", err)
	}
	createdSet := createdPackObj.(*tl.MessagesStickerSet).Set.(*tl.StickerSet)
	if createdSet.ShortName != "e2e_custom_pack" || createdSet.Count != 1 {
		t.Fatalf("unexpected created sticker set: %+v", createdSet)
	}
	addedObj, err := cliA.Invoke(&tl.StickersAddStickerToSetRequest{
		Stickerset: &tl.InputStickerSetID{Id: createdSet.Id, AccessHash: createdSet.AccessHash},
		Sticker: &tl.InputStickerSetItem{
			Document: &tl.InputDocument{Id: d1.Id, AccessHash: d1.AccessHash, FileReference: d1.FileReference},
			Emoji:    "🚀",
		},
	})
	if err != nil || addedObj.(*tl.MessagesStickerSet).Set.(*tl.StickerSet).Count != 2 {
		t.Fatalf("stickers.addStickerToSet failed: %v, %+v", err, addedObj)
	}
	renamedObj, err := cliA.Invoke(&tl.StickersRenameStickerSetRequest{
		Stickerset: &tl.InputStickerSetID{Id: createdSet.Id, AccessHash: createdSet.AccessHash},
		Title:      "Renamed Pack",
	})
	if err != nil || renamedObj.(*tl.MessagesStickerSet).Set.(*tl.StickerSet).Title != "Renamed Pack" {
		t.Fatalf("stickers.renameStickerSet failed: %v", err)
	}
	if _, err := cliA.Invoke(&tl.StickersDeleteStickerSetRequest{
		Stickerset: &tl.InputStickerSetID{Id: createdSet.Id, AccessHash: createdSet.AccessHash},
	}); err != nil {
		t.Fatalf("stickers.deleteStickerSet failed: %v", err)
	}

	// ============================================================
	// 3. Channels (Create, EditTitle -> AdminLog, ForumMode, LeftChannels)
	// ============================================================
	chUpdsObj, err := cliA.Invoke(&tl.ChannelsCreateChannelRequest{
		Broadcast: true,
		Title:     "E2E News",
		About:     "E2E Channel",
	})
	if err != nil {
		t.Fatalf("channels.createChannel: %v", err)
	}
	ch := chUpdsObj.(*tl.Updates).Chats[0].(*tl.Channel)
	chIn := &tl.InputChannel{ChannelId: ch.Id, AccessHash: *ch.AccessHash}
	chPeer := &tl.InputPeerChannel{ChannelId: ch.Id, AccessHash: *ch.AccessHash}

	if _, err := cliA.Invoke(&tl.ChannelsEditTitleRequest{Channel: chIn, Title: "E2E News v2"}); err != nil {
		t.Fatalf("channels.editTitle: %v", err)
	}
	adminLogObj, err := cliA.Invoke(&tl.ChannelsGetAdminLogRequest{Channel: chIn, Limit: 20})
	if err != nil {
		t.Fatalf("channels.getAdminLog: %v", err)
	}
	if len(adminLogObj.(*tl.ChannelsAdminLogResults).Events) == 0 {
		t.Fatalf("expected non-empty channel admin log events")
	}
	if _, err := cliA.Invoke(&tl.ChannelsToggleViewForumAsMessagesRequest{Channel: chIn, Enabled: tl.FromBool(true)}); err != nil {
		t.Fatalf("channels.toggleViewForumAsMessages: %v", err)
	}

	// ============================================================
	// 4. Folders & Chatlists
	// ============================================================
	folderUpdObj, err := cliA.Invoke(&tl.FoldersEditPeerFoldersRequest{
		FolderPeers: []tl.InputFolderPeerClass{
			&tl.InputFolderPeer{Peer: bobPeer, FolderId: 1},
		},
	})
	if err != nil || len(folderUpdObj.(*tl.Updates).Updates) == 0 {
		t.Fatalf("folders.editPeerFolders: %v", err)
	}
	if _, err := cliA.Invoke(&tl.MessagesUpdateDialogFilterRequest{
		Id: 2,
		Filter: &tl.DialogFilter{
			Id:           2,
			Contacts:     true,
			Title:        &tl.TextWithEntities{Text: "Channels"},
			IncludePeers: []tl.InputPeerClass{chPeer},
		},
	}); err != nil {
		t.Fatalf("messages.updateDialogFilter: %v", err)
	}
	expChatlistObj, err := cliA.Invoke(&tl.ChatlistsExportChatlistInviteRequest{
		Chatlist: &tl.InputChatlistDialogFilter{FilterId: 2},
		Title:    "Team Channels",
		Peers:    []tl.InputPeerClass{chPeer},
	})
	if err != nil {
		t.Fatalf("chatlists.exportChatlistInvite: %v", err)
	}
	expInvite := expChatlistObj.(*tl.ChatlistsExportedChatlistInvite).Invite.(*tl.ExportedChatlistInvite)
	slug := expInvite.Url[strings.LastIndex(expInvite.Url, "/")+1:]
	slug = strings.TrimPrefix(slug, "+")
	chkObj, err := cliB.Invoke(&tl.ChatlistsCheckChatlistInviteRequest{Slug: slug})
	if err != nil {
		t.Fatalf("chatlists.checkChatlistInvite: %v", err)
	}
	if _, ok := chkObj.(*tl.ChatlistsChatlistInvite); !ok {
		t.Fatalf("expected ChatlistsChatlistInvite, got %T", chkObj)
	}
	if _, err := cliB.Invoke(&tl.ChatlistsJoinChatlistInviteRequest{
		Slug:  slug,
		Peers: []tl.InputPeerClass{chPeer},
	}); err != nil {
		t.Fatalf("chatlists.joinChatlistInvite: %v", err)
	}
	if _, err := cliB.Invoke(&tl.ChatlistsLeaveChatlistRequest{
		Chatlist: &tl.InputChatlistDialogFilter{FilterId: 2},
		Peers:    []tl.InputPeerClass{chPeer},
	}); err != nil {
		t.Fatalf("chatlists.leaveChatlist: %v", err)
	}

	if _, err := cliB.Invoke(&tl.ChannelsJoinChannelRequest{Channel: chIn}); err != nil {
		t.Fatalf("channels.joinChannel(Bob): %v", err)
	}
	if _, err := cliB.Invoke(&tl.ChannelsLeaveChannelRequest{Channel: chIn}); err != nil {
		t.Fatalf("channels.leaveChannel(Bob): %v", err)
	}
	leftObj, err := cliB.Invoke(&tl.ChannelsGetLeftChannelsRequest{Offset: 0})
	if err != nil {
		t.Fatalf("channels.getLeftChannels: %v", err)
	}
	foundLeft := false
	for _, c := range leftObj.(*tl.MessagesChats).Chats {
		if lc, ok := c.(*tl.Channel); ok && lc.Id == ch.Id {
			foundLeft = true
		}
	}
	if !foundLeft {
		t.Fatalf("expected channel %d in channels.getLeftChannels", ch.Id)
	}

	// ============================================================
	// 5. Stories (Send, Read, React, ViewsList, Pin, Albums, StealthMode)
	// ============================================================
	if _, err := cliA.Invoke(&tl.UploadSaveFilePartRequest{
		FileId:   99001,
		FilePart: 0,
		Bytes:    []byte("dummy-jpeg-payload-for-story-e2e"),
	}); err != nil {
		t.Fatalf("upload.saveFilePart story: %v", err)
	}
	stUpdObj, err := cliA.Invoke(&tl.StoriesSendStoryRequest{
		Peer:         &tl.InputPeerSelf{},
		Media:        &tl.InputMediaUploadedPhoto{File: &tl.InputFile{Id: 99001, Parts: 1, Name: "story.jpg"}},
		Caption:      tl.Ptr("Story E2E"),
		PrivacyRules: []tl.InputPrivacyRuleClass{&tl.InputPrivacyValueAllowAll{}},
		RandomId:     77001,
	})
	if err != nil {
		t.Fatalf("stories.sendStory: %v", err)
	}
	storyID := stUpdObj.(*tl.Updates).Updates[0].(*tl.UpdateStory).Story.(*tl.StoryItem).Id
	if _, err := cliB.Invoke(&tl.StoriesReadStoriesRequest{Peer: alicePeer, MaxId: storyID}); err != nil {
		t.Fatalf("stories.readStories: %v", err)
	}
	if _, err := cliB.Invoke(&tl.StoriesSendReactionRequest{
		Peer:     alicePeer,
		StoryId:  storyID,
		Reaction: &tl.ReactionEmoji{Emoticon: "🔥"},
	}); err != nil {
		t.Fatalf("stories.sendReaction: %v", err)
	}
	viewsObj, err := cliA.Invoke(&tl.StoriesGetStoryViewsListRequest{Peer: &tl.InputPeerSelf{}, Id: storyID, Limit: 20})
	if err != nil {
		t.Fatalf("stories.getStoryViewsList: %v", err)
	}
	viewsList := viewsObj.(*tl.StoriesStoryViewsList)
	if viewsList.ViewsCount < 1 || viewsList.ReactionsCount < 1 {
		t.Fatalf("expected >=1 view & reaction on story, got %+v", viewsList)
	}
	if _, err := cliA.Invoke(&tl.StoriesTogglePinnedRequest{
		Peer:   &tl.InputPeerSelf{},
		Id:     []int32{storyID},
		Pinned: tl.FromBool(true),
	}); err != nil {
		t.Fatalf("stories.togglePinned: %v", err)
	}
	albObj, err := cliA.Invoke(&tl.StoriesCreateAlbumRequest{
		Peer:    &tl.InputPeerSelf{},
		Title:   "Highlights",
		Stories: []int32{storyID},
	})
	if err != nil {
		t.Fatalf("stories.createAlbum: %v", err)
	}
	alb := albObj.(*tl.StoryAlbum)
	albsObj, err := cliA.Invoke(&tl.StoriesGetAlbumsRequest{Peer: &tl.InputPeerSelf{}, Hash: 0})
	if err != nil || len(albsObj.(*tl.StoriesAlbums).Albums) != 1 {
		t.Fatalf("stories.getAlbums: %v, %+v", err, albsObj)
	}
	if _, err := cliA.Invoke(&tl.StoriesDeleteAlbumRequest{Peer: &tl.InputPeerSelf{}, AlbumId: alb.AlbumId}); err != nil {
		t.Fatalf("stories.deleteAlbum: %v", err)
	}
	stealthObj, err := cliA.Invoke(&tl.StoriesActivateStealthModeRequest{Past: true, Future: true})
	if err != nil || len(stealthObj.(*tl.Updates).Updates) == 0 {
		t.Fatalf("stories.activateStealthMode: %v", err)
	}

	// ============================================================
	// 6. Contacts (Notes, CloseFriends, TopPeers, ContactToken)
	// ============================================================
	if _, err := cliA.Invoke(&tl.ContactsUpdateContactNoteRequest{
		Id:   bobIn,
		Note: &tl.TextWithEntities{Text: "VIP Contact Note"},
	}); err != nil {
		t.Fatalf("contacts.updateContactNote: %v", err)
	}
	noteFullObj, err := cliA.Invoke(&tl.UsersGetFullUserRequest{Id: bobIn})
	if err != nil {
		t.Fatalf("users.getFullUser note: %v", err)
	}
	noteFull := noteFullObj.(*tl.UsersUserFull).FullUser.(*tl.UserFull)
	if noteFull.Note == nil || noteFull.Note.(*tl.TextWithEntities).Text != "VIP Contact Note" {
		t.Fatalf("expected Note='VIP Contact Note', got %+v", noteFull.Note)
	}
	if _, err := cliA.Invoke(&tl.ContactsEditCloseFriendsRequest{Id: []int64{bob.Id}}); err != nil {
		t.Fatalf("contacts.editCloseFriends: %v", err)
	}
	if _, err := cliA.Invoke(&tl.ContactsGetTopPeersRequest{Correspondents: true, Limit: 10}); err != nil {
		t.Fatalf("contacts.getTopPeers: %v", err)
	}
	tokObj, err := cliA.Invoke(&tl.ContactsExportContactTokenRequest{})
	if err != nil {
		t.Fatalf("contacts.exportContactToken: %v", err)
	}
	impObj, err := cliB.Invoke(&tl.ContactsImportContactTokenRequest{
		Token: tokObj.(*tl.ExportedContactToken).Url,
	})
	if err != nil || impObj.(*tl.User).Id != alice.Id {
		t.Fatalf("contacts.importContactToken expected Alice %d, got err=%v obj=%+v", alice.Id, err, impObj)
	}

	// ============================================================
	// 7. Account (NotifySettings, PrivacyRules, Passport SecureValue)
	// ============================================================
	muteUntil := int32(2000000000)
	if _, err := cliA.Invoke(&tl.AccountUpdateNotifySettingsRequest{
		Peer: &tl.InputNotifyPeer{Peer: bobPeer},
		Settings: &tl.InputPeerNotifySettings{
			Silent:    tl.FromBool(true),
			MuteUntil: &muteUntil,
		},
	}); err != nil {
		t.Fatalf("account.updateNotifySettings: %v", err)
	}
	nsObj, err := cliA.Invoke(&tl.AccountGetNotifySettingsRequest{
		Peer: &tl.InputNotifyPeer{Peer: bobPeer},
	})
	if err != nil {
		t.Fatalf("account.getNotifySettings: %v", err)
	}
	ns := nsObj.(*tl.PeerNotifySettings)
	if ns.MuteUntil == nil || *ns.MuteUntil != muteUntil {
		t.Fatalf("expected MuteUntil=%d, got %+v", muteUntil, ns.MuteUntil)
	}
	if _, err := cliA.Invoke(&tl.AccountSetPrivacyRequest{
		Key:   &tl.InputPrivacyKeyPhoneNumber{},
		Rules: []tl.InputPrivacyRuleClass{&tl.InputPrivacyValueDisallowAll{}},
	}); err != nil {
		t.Fatalf("account.setPrivacy: %v", err)
	}
	privObj, err := cliA.Invoke(&tl.AccountGetPrivacyRequest{Key: &tl.InputPrivacyKeyPhoneNumber{}})
	if err != nil {
		t.Fatalf("account.getPrivacy: %v", err)
	}
	rules := privObj.(*tl.AccountPrivacyRules).Rules
	if len(rules) != 1 {
		t.Fatalf("expected 1 privacy rule, got %d", len(rules))
	}
	if _, ok := rules[0].(*tl.PrivacyValueDisallowAll); !ok {
		t.Fatalf("expected PrivacyValueDisallowAll, got %T", rules[0])
	}

	if _, err := cliA.Invoke(&tl.AccountSaveSecureValueRequest{
		Value: &tl.InputSecureValue{
			Type: &tl.SecureValueTypePersonalDetails{},
			Data: &tl.SecureData{Data: []byte("encdata"), DataHash: []byte("hash"), Secret: []byte("sec")},
		},
		SecureSecretId: 1,
	}); err != nil {
		t.Fatalf("account.saveSecureValue: %v", err)
	}
	svAll, err := cliA.Invoke(&tl.AccountGetAllSecureValuesRequest{})
	if err != nil || len(svAll.(*tl.VectorObject[tl.Object]).Items) != 1 {
		t.Fatalf("account.getAllSecureValues expected 1, got err=%v obj=%+v", err, svAll)
	}
	if _, err := cliA.Invoke(&tl.AccountDeleteSecureValueRequest{
		Types: []tl.SecureValueTypeClass{&tl.SecureValueTypePersonalDetails{}},
	}); err != nil {
		t.Fatalf("account.deleteSecureValue: %v", err)
	}
	svAfter, err := cliA.Invoke(&tl.AccountGetAllSecureValuesRequest{})
	if err != nil || len(svAfter.(*tl.VectorObject[tl.Object]).Items) != 0 {
		t.Fatalf("expected 0 secure values after delete, got err=%v obj=%+v", err, svAfter)
	}

	// ============================================================
	// 8. Messages, Bots, Payments SavedInfo & StarRef, Stats
	// ============================================================
	cntObj, err := cliA.Invoke(&tl.MessagesGetSearchCountersRequest{
		Peer:    bobPeer,
		Filters: []tl.MessagesFilterClass{&tl.InputMessagesFilterEmpty{}},
	})
	if err != nil {
		t.Fatalf("messages.getSearchCounters: %v", err)
	}
	if cntObj.(*tl.VectorObject[tl.Object]).Items[0].(*tl.MessagesSearchCounter).Count < 2 {
		t.Fatalf("expected >=2 search counter messages between Alice & Bob")
	}
	if _, err := cliA.Invoke(&tl.MessagesReorderPinnedDialogsRequest{
		Force:    true,
		FolderId: 0,
		Order:    []tl.InputDialogPeerClass{&tl.InputDialogPeer{Peer: bobPeer}},
	}); err != nil {
		t.Fatalf("messages.reorderPinnedDialogs: %v", err)
	}
	if _, err := cliA.Invoke(&tl.MessagesReadMessageContentsRequest{Id: []int32{1}}); err != nil {
		t.Fatalf("messages.readMessageContents: %v", err)
	}

	if _, err := cliA.Invoke(&tl.BotsSetBotMenuButtonRequest{
		UserId: aliceIn,
		Button: &tl.BotMenuButton{Text: "Open Shop", Url: "https://shop.local"},
	}); err != nil {
		t.Fatalf("bots.setBotMenuButton: %v", err)
	}
	btnObj, err := cliA.Invoke(&tl.BotsGetBotMenuButtonRequest{UserId: aliceIn})
	if err != nil || btnObj.(*tl.BotMenuButton).Text != "Open Shop" {
		t.Fatalf("bots.getBotMenuButton mismatch: %v, %+v", err, btnObj)
	}

	if _, err := cliA.Invoke(&tl.PaymentsValidateRequestedInfoRequest{
		Save:    true,
		Invoice: &tl.InputInvoiceStarGift{Peer: bobPeer, GiftId: 5001},
		Info:    &tl.PaymentRequestedInfo{Name: tl.Ptr("Alice Saved")},
	}); err != nil {
		t.Fatalf("payments.validateRequestedInfo: %v", err)
	}
	savedObj, err := cliA.Invoke(&tl.PaymentsGetSavedInfoRequest{})
	if err != nil {
		t.Fatalf("payments.getSavedInfo: %v", err)
	}
	savedInfo := savedObj.(*tl.PaymentsSavedInfo)
	if !savedInfo.HasSavedCredentials || *savedInfo.SavedInfo.(*tl.PaymentRequestedInfo).Name != "Alice Saved" {
		t.Fatalf("unexpected payments.getSavedInfo: %+v", savedInfo)
	}
	if _, err := cliA.Invoke(&tl.PaymentsClearSavedInfoRequest{Info: true}); err != nil {
		t.Fatalf("payments.clearSavedInfo: %v", err)
	}

	if _, err := cliA.Invoke(&tl.PaymentsConnectStarRefBotRequest{
		Peer: &tl.InputPeerSelf{},
		Bot:  bobIn,
	}); err != nil {
		t.Fatalf("payments.connectStarRefBot: %v", err)
	}
	refListObj, err := cliA.Invoke(&tl.PaymentsGetConnectedStarRefBotsRequest{Peer: &tl.InputPeerSelf{}})
	if err != nil || refListObj.(*tl.PaymentsConnectedStarRefBots).Count < 1 {
		t.Fatalf("payments.getConnectedStarRefBots failed: %v, %+v", err, refListObj)
	}

	mStatsObj, err := cliA.Invoke(&tl.StatsGetMessageStatsRequest{Channel: chIn, MsgId: 1})
	if err != nil {
		t.Fatalf("stats.getMessageStats: %v", err)
	}
	vg := mStatsObj.(*tl.StatsMessageStats).ViewsGraph.(*tl.StatsGraph)
	if !strings.Contains(vg.Json.(*tl.DataJSON).Data, `"columns"`) {
		t.Fatalf("expected valid stats chart JSON, got %s", vg.Json.(*tl.DataJSON).Data)
	}
}
