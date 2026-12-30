package rpc

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerMessages() {
	r.register(&tl.MessagesGetDialogsRequest{}, r.messagesGetDialogs)
	r.register(&tl.MessagesGetPinnedDialogsRequest{}, r.messagesGetPinnedDialogs)
	r.register(&tl.MessagesGetPeerDialogsRequest{}, r.messagesGetPeerDialogs)
	r.register(&tl.MessagesGetHistoryRequest{}, r.messagesGetHistory)
	r.register(&tl.MessagesGetMessagesRequest{}, r.messagesGetMessages)
	r.register(&tl.MessagesSendMessageRequest{}, r.messagesSendMessage)
	r.register(&tl.MessagesSendMediaRequest{}, r.messagesSendMedia)
	r.register(&tl.MessagesEditMessageRequest{}, r.messagesEditMessage)
	r.register(&tl.MessagesDeleteMessagesRequest{}, r.messagesDeleteMessages)
	r.register(&tl.MessagesDeleteHistoryRequest{}, r.messagesDeleteHistory)
	r.register(&tl.MessagesReadHistoryRequest{}, r.messagesReadHistory)
	r.register(&tl.MessagesSetTypingRequest{}, r.messagesSetTyping)
	r.register(&tl.MessagesForwardMessagesRequest{}, r.messagesForwardMessages)
	r.register(&tl.MessagesCreateChatRequest{}, r.messagesCreateChat)
	r.register(&tl.MessagesGetChatsRequest{}, r.messagesGetChats)
	r.register(&tl.MessagesGetFullChatRequest{}, r.messagesGetFullChat)
	r.register(&tl.MessagesAddChatUserRequest{}, r.messagesAddChatUser)
	r.register(&tl.MessagesDeleteChatUserRequest{}, r.messagesDeleteChatUser)
	r.register(&tl.MessagesEditChatTitleRequest{}, r.messagesEditChatTitle)
	r.register(&tl.MessagesSearchRequest{}, r.messagesSearch)
	r.register(&tl.MessagesSearchGlobalRequest{}, r.messagesSearchGlobal)
	r.register(&tl.MessagesGetSearchCountersRequest{}, r.messagesGetSearchCounters)

	// Startup-critical getters (getDialogFilters moved to messages_social.go)
	r.register(&tl.MessagesGetSuggestedDialogFiltersRequest{}, func(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
		return &tl.VectorObject[tl.DialogFilterSuggestedClass]{}, nil
	})
	r.register(&tl.MessagesGetAvailableReactionsRequest{}, r.messagesGetAvailableReactions)
	r.register(&tl.MessagesGetAvailableEffectsRequest{}, func(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
		return &tl.MessagesAvailableEffects{Hash: 1}, nil
	})
	r.register(&tl.MessagesGetTopReactionsRequest{}, func(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
		return &tl.MessagesReactions{
			Hash: 1,
			Reactions: []tl.ReactionClass{
				&tl.ReactionEmoji{Emoticon: "👍"},
				&tl.ReactionEmoji{Emoticon: "❤️"},
				&tl.ReactionEmoji{Emoticon: "🔥"},
				&tl.ReactionEmoji{Emoticon: "🎉"},
				&tl.ReactionEmoji{Emoticon: "🤩"},
			},
		}, nil
	})
	r.register(&tl.MessagesGetRecentReactionsRequest{}, func(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
		return &tl.MessagesReactions{
			Hash: 1,
			Reactions: []tl.ReactionClass{
				&tl.ReactionEmoji{Emoticon: "👍"},
				&tl.ReactionEmoji{Emoticon: "❤️"},
			},
		}, nil
	})
	r.register(&tl.MessagesGetStickersRequest{}, r.messagesGetStickersBridged)
	r.register(&tl.MessagesGetAllStickersRequest{}, r.messagesGetAllStickersBridged)
	r.register(&tl.MessagesGetFavedStickersRequest{}, func(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
		uid, err := requireAuth(sc)
		if err != nil {
			return nil, err
		}
		ids, _ := r.store.ListStickerState(ctx, uid, "faved")
		docs := make([]tl.DocumentClass, 0, len(ids))
		for _, id := range ids {
			docs = append(docs, r.stickerItemDocTL(ctx, id, "⭐", store.Default3DStickerSetID, store.Default3DStickerSetID^0x51a7c3))
		}
		return &tl.MessagesFavedStickers{Hash: int64(len(docs) + 1), Stickers: docs}, nil
	})
	r.register(&tl.MessagesGetRecentStickersRequest{}, func(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
		uid, err := requireAuth(sc)
		if err != nil {
			return nil, err
		}
		ids, _ := r.store.ListStickerState(ctx, uid, "recent")
		docs := make([]tl.DocumentClass, 0, len(ids))
		for _, id := range ids {
			docs = append(docs, r.stickerItemDocTL(ctx, id, "🙂", store.Default3DStickerSetID, store.Default3DStickerSetID^0x51a7c3))
		}
		return &tl.MessagesRecentStickers{Hash: int64(len(docs) + 1), Stickers: docs}, nil
	})
	r.register(&tl.MessagesGetStickerSetRequest{}, r.messagesGetStickerSetBridged)
	r.register(&tl.MessagesGetSavedGifsRequest{}, func(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
		uid, err := requireAuth(sc)
		if err != nil {
			return nil, err
		}
		ids, _ := r.store.ListSavedGifs(ctx, uid)
		docs := make([]tl.DocumentClass, 0, len(ids))
		for _, id := range ids {
			docs = append(docs, r.stickerItemDocTL(ctx, id, "🎞", 0, 0))
		}
		return &tl.MessagesSavedGifs{Hash: int64(len(docs) + 1), Gifs: docs}, nil
	})
	r.register(&tl.MessagesGetFeaturedStickersRequest{}, r.messagesGetFeaturedStickersBridged)
	r.register(&tl.MessagesGetAttachMenuBotsRequest{}, func(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
		return &tl.AttachMenuBots{Hash: 1}, nil
	})
	r.register(&tl.MessagesGetPeerSettingsRequest{}, r.messagesGetPeerSettings)
	r.register(&tl.MessagesGetSavedDialogsRequest{}, func(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
		return &tl.MessagesSavedDialogs{}, nil
	})
}

func (r *Router) collectPeersForMessages(ctx context.Context, viewerID int64, msgs []store.MessageRow, extraUsers []int64, extraChats []int64, extraChannels ...int64) ([]tl.UserClass, []tl.ChatClass) {
	uSet := map[int64]bool{viewerID: true}
	cSet := map[int64]bool{}
	chSet := map[int64]bool{}
	for _, id := range extraUsers {
		if id != 0 {
			uSet[id] = true
		}
	}
	for _, id := range extraChats {
		if id != 0 {
			cSet[id] = true
		}
	}
	for _, id := range extraChannels {
		if id != 0 {
			chSet[id] = true
		}
	}
	for _, m := range msgs {
		if m.FromID != 0 {
			uSet[m.FromID] = true
		}
		switch m.PeerType {
		case store.PeerTypeUser:
			uSet[m.PeerID] = true
		case store.PeerTypeChat:
			cSet[m.PeerID] = true
		case store.PeerTypeChannel:
			chSet[m.PeerID] = true
		}
	}
	uIDs := make([]int64, 0, len(uSet))
	for id := range uSet {
		uIDs = append(uIDs, id)
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, uIDs)
	users := make([]tl.UserClass, 0, len(uRows))
	for _, u := range uRows {
		users = append(users, r.userToTL(ctx, u, viewerID))
	}

	var chats []tl.ChatClass
	if len(cSet) > 0 {
		cIDs := make([]int64, 0, len(cSet))
		for id := range cSet {
			cIDs = append(cIDs, id)
		}
		cRows, _ := r.store.GetChatsByIDs(ctx, cIDs)
		for _, c := range cRows {
			parts, _ := r.store.GetChatParticipants(ctx, c.ID)
			chats = append(chats, r.chatToTL(c, int32(len(parts)), viewerID))
		}
	}
	if len(chSet) > 0 {
		chIDs := make([]int64, 0, len(chSet))
		for id := range chSet {
			chIDs = append(chIDs, id)
		}
		chRows, _ := r.store.GetChannelsByIDs(ctx, chIDs)
		for _, ch := range chRows {
			cnt, _ := r.store.CountChannelParticipants(ctx, ch.ID)
			chats = append(chats, r.channelToTL(ch, cnt, ch.CreatorID == viewerID))
		}
	}
	return users, chats
}

func (r *Router) messagesGetDialogs(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetDialogsRequest)
	rows, err := r.store.GetDialogs(ctx, uid, int(in.Limit))
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	var topMsgIDs []int32
	var extraUsers, extraChats, extraChans []int64
	dialogs := make([]tl.DialogClass, 0, len(rows))
	tlMsgs := make([]tl.MessageClass, 0, len(rows))
	for _, d := range rows {
		if d.TopMessageID > 0 && d.PeerType != store.PeerTypeChannel {
			topMsgIDs = append(topMsgIDs, d.TopMessageID)
		}
		if d.PeerType == store.PeerTypeUser {
			extraUsers = append(extraUsers, d.PeerID)
		} else if d.PeerType == store.PeerTypeChat {
			extraChats = append(extraChats, d.PeerID)
		} else if d.PeerType == store.PeerTypeChannel {
			extraChans = append(extraChans, d.PeerID)
			if d.TopMessageID > 0 {
				ch, _ := r.store.GetChannel(ctx, d.PeerID)
				if chMsgs, err := r.store.GetChannelMessagesByIDs(ctx, d.PeerID, []int32{d.TopMessageID}); err == nil {
					for _, cm := range chMsgs {
						tlMsgs = append(tlMsgs, r.channelMessageToTL(cm, ch, uid))
					}
				}
			}
		}
		dialogs = append(dialogs, &tl.Dialog{
			Pinned:          d.Pinned,
			Peer:            peerToTL(d.PeerType, d.PeerID),
			TopMessage:      d.TopMessageID,
			ReadInboxMaxId:  d.ReadInboxMaxID,
			ReadOutboxMaxId: d.ReadOutboxMaxID,
			UnreadCount:     d.UnreadCount,
			NotifySettings:  defaultNotifySettings(),
		})
	}
	msgRows, _ := r.store.GetMessagesByIDs(ctx, uid, topMsgIDs)
	for _, m := range msgRows {
		tlMsgs = append(tlMsgs, r.messageRowToTL(m))
	}
	users, chats := r.collectPeersForMessages(ctx, uid, msgRows, extraUsers, extraChats, extraChans...)
	return &tl.MessagesDialogs{
		Dialogs:  dialogs,
		Messages: tlMsgs,
		Chats:    chats,
		Users:    users,
	}, nil
}

func (r *Router) messagesGetPinnedDialogs(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	var pts, qts, seq int32
	if u != nil {
		pts, qts, seq = u.PTS, u.QTS, u.Seq
	}
	return &tl.MessagesPeerDialogs{
		State: &tl.UpdatesState{Pts: pts, Qts: qts, Date: int32(time.Now().Unix()), Seq: seq},
	}, nil
}

func (r *Router) messagesGetPeerDialogs(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetPeerDialogsRequest)
	rows, _ := r.store.GetDialogs(ctx, uid, 100)
	byKey := make(map[int64]store.DialogRow)
	for _, d := range rows {
		key := (int64(d.PeerType) << 56) ^ d.PeerID
		byKey[key] = d
	}
	var dialogs []tl.DialogClass
	var msgIDs []int32
	var tlMsgs []tl.MessageClass
	var extraU, extraC, extraCh []int64
	for _, idp := range in.Peers {
		dp, ok := idp.(*tl.InputDialogPeer)
		if !ok {
			continue
		}
		pt, pid, err := resolveInputPeer(sc, dp.Peer)
		if err != nil {
			continue
		}
		if pt == store.PeerTypeUser {
			extraU = append(extraU, pid)
		} else if pt == store.PeerTypeChat {
			extraC = append(extraC, pid)
		} else if pt == store.PeerTypeChannel {
			extraCh = append(extraCh, pid)
		}
		d, exists := byKey[(int64(pt)<<56)^pid]
		if !exists {
			dialogs = append(dialogs, &tl.Dialog{
				Peer:           peerToTL(pt, pid),
				NotifySettings: defaultNotifySettings(),
			})
			continue
		}
		if d.TopMessageID > 0 {
			if pt == store.PeerTypeChannel {
				ch, _ := r.store.GetChannel(ctx, pid)
				if chMsgs, err := r.store.GetChannelMessagesByIDs(ctx, pid, []int32{d.TopMessageID}); err == nil {
					for _, cm := range chMsgs {
						tlMsgs = append(tlMsgs, r.channelMessageToTL(cm, ch, uid))
					}
				}
			} else {
				msgIDs = append(msgIDs, d.TopMessageID)
			}
		}
		dialogs = append(dialogs, &tl.Dialog{
			Pinned:          d.Pinned,
			Peer:            peerToTL(pt, pid),
			TopMessage:      d.TopMessageID,
			ReadInboxMaxId:  d.ReadInboxMaxID,
			ReadOutboxMaxId: d.ReadOutboxMaxID,
			UnreadCount:     d.UnreadCount,
			NotifySettings:  defaultNotifySettings(),
		})
	}
	msgRows, _ := r.store.GetMessagesByIDs(ctx, uid, msgIDs)
	for _, m := range msgRows {
		tlMsgs = append(tlMsgs, r.messageRowToTL(m))
	}
	users, chats := r.collectPeersForMessages(ctx, uid, msgRows, extraU, extraC, extraCh...)
	u, _ := r.store.GetUserByID(ctx, uid)
	var pts, qts, seq int32
	if u != nil {
		pts, qts, seq = u.PTS, u.QTS, u.Seq
	}
	return &tl.MessagesPeerDialogs{
		Dialogs:  dialogs,
		Messages: tlMsgs,
		Chats:    chats,
		Users:    users,
		State:    &tl.UpdatesState{Pts: pts, Qts: qts, Date: int32(time.Now().Unix()), Seq: seq},
	}, nil
}

func (r *Router) messagesGetHistory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetHistoryRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	if pt == store.PeerTypeChannel {
		ch, err := r.store.GetChannel(ctx, pid)
		if err != nil || ch == nil {
			return nil, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
		}
		chMsgs, err := r.store.GetChannelHistory(ctx, pid, in.OffsetId, in.Limit, in.MaxId, in.MinId)
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
		}
		tlMsgs := make([]tl.MessageClass, 0, len(chMsgs))
		uIDs := []int64{uid}
		for _, m := range chMsgs {
			tlMsgs = append(tlMsgs, r.channelMessageToTL(m, ch, uid))
			if m.FromID != 0 {
				uIDs = append(uIDs, m.FromID)
			}
		}
		r.hydrateMessageReactions(ctx, uid, tlMsgs)
		uRows, _ := r.store.GetUsersByIDs(ctx, uIDs)
		users := make([]tl.UserClass, 0, len(uRows))
		for _, u := range uRows {
			users = append(users, r.userToTL(ctx, u, uid))
		}
		cnt, _ := r.store.CountChannelParticipants(ctx, pid)
		return &tl.MessagesChannelMessages{
			Pts:      ch.PTS,
			Count:    int32(len(tlMsgs)),
			Messages: tlMsgs,
			Chats:    []tl.ChatClass{r.channelToTL(ch, cnt, ch.CreatorID == uid)},
			Users:    users,
		}, nil
	}
	rows, err := r.store.GetHistory(ctx, uid, pt, pid, in.OffsetId, in.AddOffset, in.Limit, in.MaxId, in.MinId)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	tlMsgs := make([]tl.MessageClass, 0, len(rows))
	for _, m := range rows {
		tlMsgs = append(tlMsgs, r.messageRowToTL(m))
	}
	r.hydrateMessageReactions(ctx, uid, tlMsgs)
	var extraU, extraC []int64
	if pt == store.PeerTypeUser {
		extraU = append(extraU, pid)
	} else if pt == store.PeerTypeChat {
		extraC = append(extraC, pid)
	}
	users, chats := r.collectPeersForMessages(ctx, uid, rows, extraU, extraC)
	return &tl.MessagesMessages{
		Messages: tlMsgs,
		Chats:    chats,
		Users:    users,
	}, nil
}

func (r *Router) messagesGetMessages(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetMessagesRequest)
	var ids []int32
	for _, im := range in.Id {
		if mid, ok := im.(*tl.InputMessageID); ok {
			ids = append(ids, mid.Id)
		}
	}
	rows, _ := r.store.GetMessagesByIDs(ctx, uid, ids)
	tlMsgs := make([]tl.MessageClass, 0, len(rows))
	for _, m := range rows {
		tlMsgs = append(tlMsgs, r.messageRowToTL(m))
	}
	r.hydrateMessageReactions(ctx, uid, tlMsgs)
	users, chats := r.collectPeersForMessages(ctx, uid, rows, nil, nil)
	return &tl.MessagesMessages{
		Messages: tlMsgs,
		Chats:    chats,
		Users:    users,
	}, nil
}

func extractReplyToMsgID(rt tl.InputReplyToClass) int32 {
	if m, ok := rt.(*tl.InputReplyToMessage); ok {
		return m.ReplyToMsgId
	}
	return 0
}

func (r *Router) messagesGetPeerSettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetPeerSettingsRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	settings := &tl.PeerSettings{}
	var users []tl.UserClass
	var chats []tl.ChatClass
	switch pt {
	case store.PeerTypeUser:
		settings = r.userPeerSettingsToTL(ctx, uid, pid)
		if u, err := r.store.GetUserByID(ctx, pid); err == nil && u != nil {
			users = append(users, r.userToTL(ctx, u, uid))
		}
	case store.PeerTypeChat:
		if c, err := r.store.GetChat(ctx, pid); err == nil && c != nil {
			parts, _ := r.store.GetChatParticipants(ctx, pid)
			chats = append(chats, r.chatToTL(c, int32(len(parts)), uid))
		}
	case store.PeerTypeChannel:
		if ch, err := r.store.GetChannel(ctx, pid); err == nil && ch != nil {
			cnt, _ := r.store.CountChannelParticipants(ctx, pid)
			chats = append(chats, r.channelToTL(ch, cnt, ch.CreatorID == uid))
		}
	}
	return &tl.MessagesPeerSettings{
		Settings: settings,
		Chats:    chats,
		Users:    users,
	}, nil
}

func (r *Router) deliverMessage(
	ctx context.Context,
	sc *session.SessionContext,
	uid int64,
	pt int16,
	pid int64,
	randomID int64,
	text string,
	mediaType string,
	mediaJSON []byte,
	entitiesJSON []byte,
	replyToMsgID int32,
) (tl.Object, error) {
	buildUpd := func(ownerID int64, msg store.MessageRow, pts int32) ([]byte, error) {
		return tl.Marshal(&tl.UpdateNewMessage{
			Message:  r.messageRowToTL(msg),
			Pts:      pts,
			PtsCount: 1,
		})
	}
	now := int32(time.Now().Unix())
	var exclSelf int64
	if sc != nil {
		exclSelf = sc.AuthKeyID
	}

	if pt == store.PeerTypeUser {
		if err := r.checkUserBlocked(ctx, uid, pid); err != nil {
			return nil, err
		}
		targetUser, err := r.store.GetUserByID(ctx, pid)
		if err != nil || targetUser == nil {
			return nil, &session.RPCError{Code: 400, Message: "PEER_ID_INVALID"}
		}
		senderRes, recRes, err := r.store.SendDirectMessage(ctx, uid, pid, randomID, text, mediaType, mediaJSON, entitiesJSON, replyToMsgID, buildUpd)
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "SEND_MESSAGE_FAILED"}
		}
		senderRow, _ := r.store.GetUserByID(ctx, uid)
		senderTLMsg := r.messageRowToTL(senderRes.Msg)

		// Push to sender's other logged-in devices
		if r.bus != nil {
			r.bus.PublishToUser(uid, exclSelf, &tl.Updates{
				Updates: []tl.UpdateClass{&tl.UpdateNewMessage{Message: senderTLMsg, Pts: senderRes.PTS, PtsCount: 1}},
				Users:   []tl.UserClass{r.userToTL(ctx, senderRow, uid), r.userToTL(ctx, targetUser, uid)},
				Date:    now,
			})
			if recRes != nil {
				recTLMsg := r.messageRowToTL(recRes.Msg)
				r.bus.PublishToUser(pid, 0, &tl.Updates{
					Updates: []tl.UpdateClass{&tl.UpdateNewMessage{Message: recTLMsg, Pts: recRes.PTS, PtsCount: 1}},
					Users:   []tl.UserClass{r.userToTL(ctx, senderRow, pid), r.userToTL(ctx, targetUser, pid)},
					Date:    now,
				})
			}
		}

		if targetUser.IsBot || targetUser.Username != nil {
			r.handleBotMessageDelivery(ctx, uid, targetUser, text, senderRes.Msg.MsgID)
		}

		return &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateMessageID{Id: senderRes.Msg.MsgID, RandomId: randomID},
				&tl.UpdateNewMessage{Message: senderTLMsg, Pts: senderRes.PTS, PtsCount: 1},
			},
			Users: []tl.UserClass{r.userToTL(ctx, senderRow, uid), r.userToTL(ctx, targetUser, uid)},
			Date:  now,
		}, nil
	}

	if pt == store.PeerTypeChat {
		chat, err := r.store.GetChat(ctx, pid)
		if err != nil || chat == nil {
			return nil, &session.RPCError{Code: 400, Message: "CHAT_ID_INVALID"}
		}
		results, err := r.store.SendChatMessage(ctx, pid, uid, randomID, text, mediaType, mediaJSON, entitiesJSON, replyToMsgID, buildUpd)
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "SEND_CHAT_MESSAGE_FAILED"}
		}
		senderRow, _ := r.store.GetUserByID(ctx, uid)
		senderChatTL := r.chatToTL(chat, int32(len(results)), uid)

		var senderRes *store.DeliveryResult
		for i := range results {
			res := results[i]
			if res.OwnerID == uid {
				senderRes = &res
				if r.bus != nil {
					r.bus.PublishToUser(uid, exclSelf, &tl.Updates{
						Updates: []tl.UpdateClass{&tl.UpdateNewMessage{Message: r.messageRowToTL(res.Msg), Pts: res.PTS, PtsCount: 1}},
						Users:   []tl.UserClass{r.userToTL(ctx, senderRow, uid)},
						Chats:   []tl.ChatClass{senderChatTL},
						Date:    now,
					})
				}
			} else if r.bus != nil {
				r.bus.PublishToUser(res.OwnerID, 0, &tl.Updates{
					Updates: []tl.UpdateClass{&tl.UpdateNewMessage{Message: r.messageRowToTL(res.Msg), Pts: res.PTS, PtsCount: 1}},
					Users:   []tl.UserClass{r.userToTL(ctx, senderRow, res.OwnerID)},
					Chats:   []tl.ChatClass{r.chatToTL(chat, int32(len(results)), res.OwnerID)},
					Date:    now,
				})
			}
		}
		if senderRes == nil {
			return nil, &session.RPCError{Code: 400, Message: "CHAT_WRITE_FORBIDDEN"}
		}
		return &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateMessageID{Id: senderRes.Msg.MsgID, RandomId: randomID},
				&tl.UpdateNewMessage{Message: r.messageRowToTL(senderRes.Msg), Pts: senderRes.PTS, PtsCount: 1},
			},
			Users: []tl.UserClass{r.userToTL(ctx, senderRow, uid)},
			Chats: []tl.ChatClass{senderChatTL},
			Date:  now,
		}, nil
	}

	if pt == store.PeerTypeChannel {
		ch, err := r.store.GetChannel(ctx, pid)
		if err != nil || ch == nil {
			return nil, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
		}
		cm, pts, memberIDs, err := r.store.SendChannelMessage(ctx, pid, uid, text, mediaType, mediaJSON, entitiesJSON, replyToMsgID, 0,
			func(msg store.ChannelMessageRow, p int32) ([]byte, error) {
				return tl.Marshal(&tl.UpdateNewChannelMessage{
					Message:  r.channelMessageToTL(msg, ch, 0),
					Pts:      p,
					PtsCount: 1,
				})
			})
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "SEND_CHANNEL_MESSAGE_FAILED"}
		}
		senderRow, _ := r.store.GetUserByID(ctx, uid)
		cnt, _ := r.store.CountChannelParticipants(ctx, pid)
		if r.bus != nil {
			for _, memberID := range memberIDs {
				excl := int64(0)
				if memberID == uid {
					excl = exclSelf
				}
				r.bus.PublishToUser(memberID, excl, &tl.Updates{
					Updates: []tl.UpdateClass{&tl.UpdateNewChannelMessage{Message: r.channelMessageToTL(cm, ch, memberID), Pts: pts, PtsCount: 1}},
					Chats:   []tl.ChatClass{r.channelToTL(ch, cnt, ch.CreatorID == memberID)},
					Users:   []tl.UserClass{r.userToTL(ctx, senderRow, memberID)},
					Date:    now,
				})
			}
		}
		return &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateMessageID{Id: cm.MsgID, RandomId: randomID},
				&tl.UpdateNewChannelMessage{Message: r.channelMessageToTL(cm, ch, uid), Pts: pts, PtsCount: 1},
			},
			Chats: []tl.ChatClass{r.channelToTL(ch, cnt, ch.CreatorID == uid)},
			Users: []tl.UserClass{r.userToTL(ctx, senderRow, uid)},
			Date:  now,
		}, nil
	}

	return nil, &session.RPCError{Code: 400, Message: "PEER_ID_INVALID"}
}

func (r *Router) messagesSendMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSendMessageRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	if pt == store.PeerTypeUser {
		if err := r.checkUserBlocked(ctx, uid, pid); err != nil {
			return nil, err
		}
	}
	ents := normalizeAndParseEntities(in.Message, in.Entities, uid)
	entJSON := encodeEntities(ents)
	if in.ScheduleDate != nil && *in.ScheduleDate > int32(time.Now().Unix()) {
		schedMsgID, serr := r.store.SaveScheduledMessage(ctx, uid, pt, pid, in.Message, time.Unix(int64(*in.ScheduleDate), 0))
		if serr != nil {
			return nil, &session.RPCError{Code: 500, Message: "SCHEDULE_FAILED"}
		}
		return &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateNewScheduledMessage{
					Message: &tl.Message{
						Out:      true,
						Id:       schedMsgID,
						FromId:   &tl.PeerUser{UserId: uid},
						PeerId:   peerToTL(pt, pid),
						Date:     *in.ScheduleDate,
						Message:  in.Message,
						Entities: ents,
					},
				},
			},
			Date: int32(time.Now().Unix()),
		}, nil
	}
	return r.deliverMessage(ctx, sc, uid, pt, pid, in.RandomId, in.Message, "", nil, entJSON, extractReplyToMsgID(in.ReplyTo))
}

func rollDiceValue(emoticon string) int32 {
	sides := 6
	switch emoticon {
	case "🎰":
		sides = 64
	case "🎯", "🎳":
		sides = 6
	case "🏀", "⚽":
		sides = 5
	}
	var b [1]byte
	_, _ = cryptorand.Read(b[:])
	return int32(int(b[0])%sides) + 1
}

func (r *Router) resolveInputMedia(ctx context.Context, authKeyID, uid int64, pt int16, pid int64, rawMedia tl.InputMediaClass) (string, storedMediaMeta, error) {
	var mediaType string
	var meta storedMediaMeta

	encodeAttrList := func(attrs []tl.DocumentAttributeClass) {
		for _, attr := range attrs {
			if raw, err := tl.Marshal(attr); err == nil && len(raw) > 0 {
				meta.AttributesTL = append(meta.AttributesTL, base64.StdEncoding.EncodeToString(raw))
			}
			switch a := attr.(type) {
			case *tl.DocumentAttributeFilename:
				if a.FileName != "" {
					meta.FileName = a.FileName
				}
			case *tl.DocumentAttributeImageSize:
				if a.W > 0 {
					meta.Width = a.W
				}
				if a.H > 0 {
					meta.Height = a.H
				}
			case *tl.DocumentAttributeVideo:
				if a.W > 0 {
					meta.Width = a.W
				}
				if a.H > 0 {
					meta.Height = a.H
				}
			}
		}
	}

	switch m := rawMedia.(type) {
	case *tl.InputMediaUploadedPhoto:
		fRow, err := r.assembleInputFile(ctx, authKeyID, uid, m.File, "photo", "image/jpeg")
		if err != nil {
			return "", meta, err
		}
		mediaType = "photo"
		meta = storedMediaMeta{
			FileID: fRow.ID, AccessHash: fRow.AccessHash, FileRef: fRow.FileReference,
			MimeType: fRow.MimeType, FileName: fRow.FileName, Size: fRow.Size,
			Width: 800, Height: 600, DCID: fRow.DCID, Date: int32(fRow.CreatedAt.Unix()),
		}
	case *tl.InputMediaUploadedDocument:
		fRow, err := r.assembleInputFile(ctx, authKeyID, uid, m.File, "document", m.MimeType)
		if err != nil {
			return "", meta, err
		}
		mediaType = "document"
		meta = storedMediaMeta{
			FileID: fRow.ID, AccessHash: fRow.AccessHash, FileRef: fRow.FileReference,
			MimeType: fRow.MimeType, FileName: fRow.FileName, Size: fRow.Size,
			DCID: fRow.DCID, Date: int32(fRow.CreatedAt.Unix()),
		}
		encodeAttrList(m.Attributes)
		if meta.FileName == "" {
			meta.FileName = "file" + filepath.Ext(fRow.FileName)
		}
	case *tl.InputMediaPhoto:
		if ip, ok := m.Id.(*tl.InputPhoto); ok {
			if fRow, err := r.store.GetFileByID(ctx, ip.Id); err == nil && fRow != nil {
				mediaType = "photo"
				meta = storedMediaMeta{
					FileID: fRow.ID, AccessHash: fRow.AccessHash, FileRef: fRow.FileReference,
					MimeType: fRow.MimeType, FileName: fRow.FileName, Size: fRow.Size,
					Width: 800, Height: 600, DCID: fRow.DCID, Date: int32(fRow.CreatedAt.Unix()),
				}
			}
		}
	case *tl.InputMediaDocument:
		if id, ok := m.Id.(*tl.InputDocument); ok {
			if docTL := r.resolveInputDocumentTL(ctx, id.Id); docTL != nil {
				mediaType = "document"
				meta = storedMediaMeta{
					FileID: docTL.Id, AccessHash: docTL.AccessHash, FileRef: docTL.FileReference,
					MimeType: docTL.MimeType, Size: docTL.Size,
					DCID: docTL.DcId, Date: docTL.Date,
					HasThumb: docTL.Thumbs != nil && len(*docTL.Thumbs) > 0,
				}
				encodeAttrList(docTL.Attributes)
			}
		}
	case *tl.InputMediaPoll:
		if pl, ok := m.Poll.(*tl.Poll); ok {
			pid64 := pl.Id
			if pid64 == 0 {
				pid64 = mediaRandomSeq.Add(1) + 6000000000
			}
			qText := ""
			if tw, ok := pl.Question.(*tl.TextWithEntities); ok {
				qText = tw.Text
			}
			var opts []storedPollOption
			for _, a := range pl.Answers {
				if pa, ok := a.(*tl.PollAnswer); ok {
					tStr := ""
					if tw, ok := pa.Text.(*tl.TextWithEntities); ok {
						tStr = tw.Text
					}
					opts = append(opts, storedPollOption{Option: pa.Option, Text: tStr})
				}
			}
			sol := ""
			if m.Solution != nil {
				sol = *m.Solution
			}
			optsJSON, _ := json.Marshal(opts)
			_ = r.store.CreatePoll(ctx, pid64, pt, pid, 0, qText, optsJSON, pl.MultipleChoice, pl.Quiz, sol)
			mediaType = "poll"
			meta = storedMediaMeta{
				PollID:       pid64,
				PollQuestion: qText,
				PollAnswers:  opts,
				PollMulti:    pl.MultipleChoice,
				PollQuiz:     pl.Quiz,
			}
		}
	case *tl.InputMediaDice:
		mediaType = "dice"
		meta = storedMediaMeta{
			DiceEmoticon: m.Emoticon,
			DiceValue:    rollDiceValue(m.Emoticon),
		}
	case *tl.InputMediaGeoPoint:
		if gp, ok := m.GeoPoint.(*tl.InputGeoPoint); ok {
			mediaType = "geo"
			meta = storedMediaMeta{GeoLat: gp.Lat, GeoLong: gp.Long}
		}
	case *tl.InputMediaVenue:
		if gp, ok := m.GeoPoint.(*tl.InputGeoPoint); ok {
			mediaType = "venue"
			meta = storedMediaMeta{
				GeoLat: gp.Lat, GeoLong: gp.Long,
				VenueTitle: m.Title, VenueAddr: m.Address,
				VenueProv: m.Provider, VenueID: m.VenueId, VenueType: m.VenueType,
			}
		}
	case *tl.InputMediaContact:
		mediaType = "contact"
		var contactUID int64
		if u, err := r.store.GetUserByPhone(ctx, m.PhoneNumber); err == nil && u != nil {
			contactUID = u.ID
		}
		meta = storedMediaMeta{
			ContactPhone: m.PhoneNumber, ContactFirst: m.FirstName,
			ContactLast: m.LastName, ContactVcard: m.Vcard, ContactUID: contactUID,
		}
	}
	return mediaType, meta, nil
}

func (r *Router) resolveInputDocumentTL(ctx context.Context, docID int64) *tl.Document {
	if docID == 0 {
		return nil
	}
	if fRow, err := r.store.GetFileByID(ctx, docID); err == nil && fRow != nil {
		return fileRowToDocument(fRow)
	}
	if rsf, err := r.store.GetRemoteStickerFile(ctx, docID); err == nil && rsf != nil {
		return r.stickerItemDocTLWithMeta(ctx, docID, rsf.Emoticon, rsf.SetID, 0, rsf.IsEmoji, rsf)
	}
	if raw := starGiftStickerBytes(docID); len(raw) > 0 {
		return r.stickerItemDocTL(ctx, docID, "🎁", store.Default3DStickerSetID, store.Default3DStickerSetID^0x51a7c3)
	}
	return nil
}

func (r *Router) messagesSendMedia(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSendMediaRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	if pt == store.PeerTypeUser {
		if err := r.checkUserBlocked(ctx, uid, pid); err != nil {
			return nil, err
		}
	}

	mediaType, meta, err := r.resolveInputMedia(ctx, sc.AuthKeyID, uid, pt, pid, in.Media)
	if err != nil {
		return nil, err
	}
	ents := normalizeAndParseEntities(in.Message, in.Entities, uid)
	entJSON := encodeEntities(ents)

	if in.ScheduleDate != nil && *in.ScheduleDate > int32(time.Now().Unix()) {
		schedMsgID, serr := r.store.SaveScheduledMessage(ctx, uid, pt, pid, in.Message, time.Unix(int64(*in.ScheduleDate), 0))
		if serr == nil {
			return &tl.Updates{
				Updates: []tl.UpdateClass{
					&tl.UpdateNewScheduledMessage{
						Message: &tl.Message{
							Out:      true,
							Id:       schedMsgID,
							FromId:   &tl.PeerUser{UserId: uid},
							PeerId:   peerToTL(pt, pid),
							Date:     *in.ScheduleDate,
							Message:  in.Message,
							Entities: ents,
						},
					},
				},
				Date: int32(time.Now().Unix()),
			}, nil
		}
	}

	mediaJSON, _ := json.Marshal(meta)
	resp, err := r.deliverMessage(ctx, sc, uid, pt, pid, in.RandomId, in.Message, mediaType, mediaJSON, entJSON, extractReplyToMsgID(in.ReplyTo))
	if err == nil && mediaType == "poll" && meta.PollID != 0 {
		if upd, ok := resp.(*tl.Updates); ok {
			for _, u := range upd.Updates {
				if um, ok := u.(*tl.UpdateMessageID); ok && um.Id != 0 {
					_ = r.store.SetPollMessageID(ctx, meta.PollID, um.Id)
					break
				}
			}
		}
	}
	return resp, err
}

func (r *Router) messagesEditMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesEditMessageRequest)
	newText := ""
	if in.Message != nil {
		newText = *in.Message
	}
	entJSON := encodeEntities(normalizeAndParseEntities(newText, in.Entities, uid))
	now := int32(time.Now().Unix())
	var exclSelf int64
	if sc != nil {
		exclSelf = sc.AuthKeyID
	}

	if in.Peer != nil {
		if pt, pid, perr := resolveInputPeer(sc, in.Peer); perr == nil && pt == store.PeerTypeChannel {
			ch, _ := r.store.GetChannel(ctx, pid)
			cm, pts, memberIDs, cerr := r.store.EditChannelMessage(ctx, pid, in.Id, newText, entJSON,
				func(msg store.ChannelMessageRow, p int32) ([]byte, error) {
					return tl.Marshal(&tl.UpdateEditChannelMessage{
						Message:  r.channelMessageToTL(msg, ch, 0),
						Pts:      p,
						PtsCount: 1,
					})
				})
			if cerr != nil {
				return nil, &session.RPCError{Code: 400, Message: "MESSAGE_NOT_MODIFIED"}
			}
			if r.bus != nil {
				for _, mid := range memberIDs {
					excl := int64(0)
					if mid == uid {
						excl = exclSelf
					}
					r.bus.PublishToUser(mid, excl, &tl.Updates{
						Updates: []tl.UpdateClass{&tl.UpdateEditChannelMessage{Message: r.channelMessageToTL(cm, ch, mid), Pts: pts, PtsCount: 1}},
						Date:    now,
					})
				}
			}
			return &tl.Updates{
				Updates: []tl.UpdateClass{&tl.UpdateEditChannelMessage{Message: r.channelMessageToTL(cm, ch, uid), Pts: pts, PtsCount: 1}},
				Date:    now,
			}, nil
		}
	}

	m, pts, peerEdits, err := r.store.EditMessageWithPeers(ctx, uid, in.Id, newText, entJSON,
		func(_ int64, msg store.MessageRow, p int32) ([]byte, error) {
			return tl.Marshal(&tl.UpdateEditMessage{
				Message:  r.messageRowToTL(msg),
				Pts:      p,
				PtsCount: 1,
			})
		})
	if err != nil {
		return nil, &session.RPCError{Code: 400, Message: "MESSAGE_NOT_MODIFIED"}
	}
	tlMsg := r.messageRowToTL(m)
	if r.bus != nil {
		r.bus.PublishToUser(uid, exclSelf, &tl.Updates{
			Updates: []tl.UpdateClass{&tl.UpdateEditMessage{Message: tlMsg, Pts: pts, PtsCount: 1}},
			Date:    now,
		})
		for _, pe := range peerEdits {
			r.bus.PublishToUser(pe.OwnerID, 0, &tl.Updates{
				Updates: []tl.UpdateClass{&tl.UpdateEditMessage{Message: r.messageRowToTL(pe.Msg), Pts: pe.PTS, PtsCount: 1}},
				Date:    now,
			})
		}
	}
	return &tl.Updates{
		Updates: []tl.UpdateClass{&tl.UpdateEditMessage{Message: tlMsg, Pts: pts, PtsCount: 1}},
		Date:    now,
	}, nil
}

func (r *Router) messagesDeleteMessages(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesDeleteMessagesRequest)
	pts, peerBatches, err := r.store.DeleteMessagesWithRevoke(ctx, uid, in.Id, in.Revoke)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	if r.bus != nil {
		now := int32(time.Now().Unix())
		r.bus.PublishToUser(uid, sc.AuthKeyID, &tl.Updates{
			Updates: []tl.UpdateClass{&tl.UpdateDeleteMessages{Messages: in.Id, Pts: pts, PtsCount: 1}},
			Date:    now,
		})
		for _, b := range peerBatches {
			r.bus.PublishToUser(b.OwnerID, 0, &tl.Updates{
				Updates: []tl.UpdateClass{&tl.UpdateDeleteMessages{Messages: b.MsgIDs, Pts: b.PTS, PtsCount: 1}},
				Date:    now,
			})
		}
	}
	return &tl.MessagesAffectedMessages{Pts: pts, PtsCount: 1}, nil
}

func (r *Router) messagesDeleteHistory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesDeleteHistoryRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	pts, deletedIDs, peerBatch, err := r.store.DeleteHistoryWithRevoke(ctx, uid, pt, pid, in.MaxId, in.Revoke, in.JustClear)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	if r.bus != nil {
		now := int32(time.Now().Unix())
		if len(deletedIDs) > 0 {
			r.bus.PublishToUser(uid, sc.AuthKeyID, &tl.Updates{
				Updates: []tl.UpdateClass{&tl.UpdateDeleteMessages{Messages: deletedIDs, Pts: pts, PtsCount: 1}},
				Date:    now,
			})
		}
		if peerBatch != nil && len(peerBatch.MsgIDs) > 0 {
			r.bus.PublishToUser(peerBatch.OwnerID, 0, &tl.Updates{
				Updates: []tl.UpdateClass{&tl.UpdateDeleteMessages{Messages: peerBatch.MsgIDs, Pts: peerBatch.PTS, PtsCount: 1}},
				Date:    now,
			})
		}
	}
	return &tl.MessagesAffectedHistory{Pts: pts, PtsCount: 1, Offset: 0}, nil
}

func (r *Router) messagesReadHistory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesReadHistoryRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	pts, err := r.store.MarkHistoryRead(ctx, uid, pt, pid, in.MaxId)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	_ = r.store.RecordMessageRead(ctx, pt, pid, in.MaxId, uid)
	if pt == store.PeerTypeUser && pid != uid && r.bus != nil {
		r.bus.PublishToUser(pid, 0, &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateReadHistoryOutbox{
					Peer:     &tl.PeerUser{UserId: uid},
					MaxId:    in.MaxId,
					Pts:      pts,
					PtsCount: 1,
				},
			},
			Date: int32(time.Now().Unix()),
		})
	}
	return &tl.MessagesAffectedMessages{Pts: pts, PtsCount: 1}, nil
}

func (r *Router) messagesSetTyping(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSetTypingRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err == nil && pt == store.PeerTypeUser && r.bus != nil {
		r.bus.PublishToUser(pid, 0, &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateUserTyping{UserId: uid, TopMsgId: in.TopMsgId, Action: in.Action},
			},
			Date: int32(time.Now().Unix()),
		})
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesForwardMessages(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesForwardMessagesRequest)
	pt, pid, err := resolveInputPeer(sc, in.ToPeer)
	if err != nil {
		return nil, err
	}
	if pt == store.PeerTypeUser {
		if err := r.checkUserBlocked(ctx, uid, pid); err != nil {
			return nil, err
		}
	}
	origRows, _ := r.store.GetMessagesByIDs(ctx, uid, in.Id)
	var allUpdates []tl.UpdateClass
	for i, orig := range origRows {
		rid := time.Now().UnixNano()
		if i < len(in.RandomId) {
			rid = in.RandomId[i]
		}
		res, err := r.deliverMessage(ctx, sc, uid, pt, pid, rid, orig.Message, orig.MediaType, orig.MediaJSON, orig.EntitiesJSON, 0)
		if err == nil {
			if u, ok := res.(*tl.Updates); ok {
				allUpdates = append(allUpdates, u.Updates...)
			}
		}
	}
	return &tl.Updates{Updates: allUpdates, Date: int32(time.Now().Unix())}, nil
}

func buildChatParticipantsTL(chat *store.ChatRow, parts []store.ChatParticipantRow) *tl.ChatParticipants {
	tlParts := make([]tl.ChatParticipantClass, 0, len(parts))
	for _, p := range parts {
		switch p.Role {
		case "creator":
			tlParts = append(tlParts, &tl.ChatParticipantCreator{UserId: p.UserID})
		case "admin":
			tlParts = append(tlParts, &tl.ChatParticipantAdmin{UserId: p.UserID, InviterId: p.InviterID, Date: int32(p.Date.Unix())})
		default:
			tlParts = append(tlParts, &tl.ChatParticipant{UserId: p.UserID, InviterId: p.InviterID, Date: int32(p.Date.Unix())})
		}
	}
	return &tl.ChatParticipants{
		ChatId:       chat.ID,
		Participants: tlParts,
		Version:      chat.Version,
	}
}

func (r *Router) marshalServiceMediaJSON(act tl.MessageActionClass) []byte {
	raw, err := tl.Marshal(act)
	if err != nil {
		return nil
	}
	b, _ := json.Marshal(map[string]string{"action_tl": base64.StdEncoding.EncodeToString(raw)})
	return b
}

func (r *Router) emitAndBroadcastChatAction(
	ctx context.Context,
	sc *session.SessionContext,
	chat *store.ChatRow,
	parts []store.ChatParticipantRow,
	actorUID int64,
	act tl.MessageActionClass,
	extraNotifyUIDs ...int64,
) ([]tl.UpdateClass, []tl.UserClass, tl.ChatClass) {
	now := int32(time.Now().Unix())
	var exclSelf int64
	if sc != nil {
		exclSelf = sc.AuthKeyID
	}
	buildUpd := func(_ int64, msg store.MessageRow, pts int32) ([]byte, error) {
		return tl.Marshal(&tl.UpdateNewMessage{Message: r.messageRowToTL(msg), Pts: pts, PtsCount: 1})
	}
	var results []store.DeliveryResult
	if act != nil {
		if mjson := r.marshalServiceMediaJSON(act); len(mjson) > 0 {
			results, _ = r.store.SendChatMessage(ctx, chat.ID, actorUID, mediaRandomSeq.Add(1), "", "service", mjson, nil, 0, buildUpd)
		}
	}
	msgByOwner := make(map[int64]store.DeliveryResult, len(results))
	for _, res := range results {
		msgByOwner[res.OwnerID] = res
	}
	uSet := map[int64]bool{actorUID: true}
	var allIDs []int64
	for _, p := range parts {
		if p.UserID != 0 && !uSet[p.UserID] {
			uSet[p.UserID] = true
		}
	}
	for _, eid := range extraNotifyUIDs {
		if eid != 0 && !uSet[eid] {
			uSet[eid] = true
		}
	}
	for id := range uSet {
		allIDs = append(allIDs, id)
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, allIDs)
	buildUsersFor := func(viewer int64) []tl.UserClass {
		out := make([]tl.UserClass, 0, len(uRows))
		for _, u := range uRows {
			out = append(out, r.userToTL(ctx, u, viewer))
		}
		return out
	}

	tlParts := buildChatParticipantsTL(chat, parts)
	updParts := &tl.UpdateChatParticipants{Participants: tlParts}
	updChat := &tl.UpdateChat{ChatId: chat.ID}
	count := int32(len(parts))

	if r.bus != nil {
		for targetUID := range uSet {
			upds := []tl.UpdateClass{updParts, updChat}
			if res, ok := msgByOwner[targetUID]; ok {
				upds = append([]tl.UpdateClass{&tl.UpdateNewMessage{Message: r.messageRowToTL(res.Msg), Pts: res.PTS, PtsCount: 1}}, upds...)
			}
			excl := int64(0)
			if targetUID == actorUID {
				excl = exclSelf
			}
			r.bus.PublishToUser(targetUID, excl, &tl.Updates{
				Updates: upds,
				Chats:   []tl.ChatClass{r.chatToTL(chat, count, targetUID)},
				Users:   buildUsersFor(targetUID),
				Date:    now,
			})
		}
	}

	actorUpds := []tl.UpdateClass{updParts}
	if res, ok := msgByOwner[actorUID]; ok {
		actorUpds = append([]tl.UpdateClass{&tl.UpdateNewMessage{Message: r.messageRowToTL(res.Msg), Pts: res.PTS, PtsCount: 1}}, actorUpds...)
	}
	return actorUpds, buildUsersFor(actorUID), r.chatToTL(chat, count, actorUID)
}

func (r *Router) messagesCreateChat(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesCreateChatRequest)
	if strings.TrimSpace(in.Title) == "" {
		return nil, &session.RPCError{Code: 400, Message: "NO_CHAT_TITLE"}
	}
	var memberIDs []int64
	for _, iu := range in.Users {
		if id, err := resolveInputUserID(sc, iu); err == nil && id != 0 {
			memberIDs = append(memberIDs, id)
		}
	}
	chat, parts, err := r.store.CreateChat(ctx, uid, in.Title, memberIDs)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "CREATE_CHAT_FAILED"}
	}
	allIDs := make([]int64, 0, len(parts))
	for _, p := range parts {
		allIDs = append(allIDs, p.UserID)
	}
	upds, users, chatTL := r.emitAndBroadcastChatAction(
		ctx, sc, chat, parts, uid,
		&tl.MessageActionChatCreate{Title: chat.Title, Users: allIDs},
	)
	return &tl.MessagesInvitedUsers{
		Updates: &tl.Updates{
			Updates: upds,
			Chats:   []tl.ChatClass{chatTL},
			Users:   users,
			Date:    int32(time.Now().Unix()),
		},
	}, nil
}

func (r *Router) messagesGetChats(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetChatsRequest)
	rows, _ := r.store.GetChatsByIDs(ctx, in.Id)
	chats := make([]tl.ChatClass, 0, len(rows))
	for _, c := range rows {
		parts, _ := r.store.GetChatParticipants(ctx, c.ID)
		chats = append(chats, r.chatToTL(c, int32(len(parts)), uid))
	}
	return &tl.MessagesChats{Chats: chats}, nil
}

func (r *Router) messagesGetFullChat(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetFullChatRequest)
	c, err := r.store.GetChat(ctx, in.ChatId)
	if err != nil || c == nil {
		return nil, &session.RPCError{Code: 400, Message: "CHAT_ID_INVALID"}
	}
	parts, _ := r.store.GetChatParticipants(ctx, c.ID)
	uIDs := make([]int64, 0, len(parts))
	for _, p := range parts {
		uIDs = append(uIDs, p.UserID)
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, uIDs)
	users := make([]tl.UserClass, 0, len(uRows))
	for _, u := range uRows {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.MessagesChatFull{
		FullChat: &tl.ChatFull{
			CanSetUsername: true,
			Id:             c.ID,
			About:          c.About,
			Participants:   buildChatParticipantsTL(c, parts),
			ChatPhoto:      &tl.PhotoEmpty{},
			NotifySettings: defaultNotifySettings(),
		},
		Chats: []tl.ChatClass{r.chatToTL(c, int32(len(parts)), uid)},
		Users: users,
	}, nil
}

func (r *Router) messagesAddChatUser(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesAddChatUserRequest)
	targetID, err := resolveInputUserID(sc, in.UserId)
	if err != nil {
		return nil, err
	}
	if err := r.store.AddChatUser(ctx, in.ChatId, targetID, uid); err != nil {
		return nil, &session.RPCError{Code: 400, Message: "CHAT_ID_INVALID"}
	}
	c, _ := r.store.GetChat(ctx, in.ChatId)
	parts, _ := r.store.GetChatParticipants(ctx, in.ChatId)
	if c == nil {
		return nil, &session.RPCError{Code: 400, Message: "CHAT_ID_INVALID"}
	}
	upds, users, chatTL := r.emitAndBroadcastChatAction(
		ctx, sc, c, parts, uid,
		&tl.MessageActionChatAddUser{Users: []int64{targetID}},
	)
	return &tl.MessagesInvitedUsers{
		Updates: &tl.Updates{
			Updates: upds,
			Chats:   []tl.ChatClass{chatTL},
			Users:   users,
			Date:    int32(time.Now().Unix()),
		},
	}, nil
}

func (r *Router) messagesDeleteChatUser(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesDeleteChatUserRequest)
	targetID, err := resolveInputUserID(sc, in.UserId)
	if err != nil {
		return nil, err
	}
	c, _ := r.store.GetChat(ctx, in.ChatId)
	if c == nil {
		return nil, &session.RPCError{Code: 400, Message: "CHAT_ID_INVALID"}
	}
	// Send service message while targetID is still in participants so both sides record it, then remove targetID.
	buildUpd := func(_ int64, msg store.MessageRow, pts int32) ([]byte, error) {
		return tl.Marshal(&tl.UpdateNewMessage{Message: r.messageRowToTL(msg), Pts: pts, PtsCount: 1})
	}
	if mjson := r.marshalServiceMediaJSON(&tl.MessageActionChatDeleteUser{UserId: targetID}); len(mjson) > 0 {
		results, _ := r.store.SendChatMessage(ctx, in.ChatId, uid, mediaRandomSeq.Add(1), "", "service", mjson, nil, 0, buildUpd)
		if r.bus != nil {
			now := int32(time.Now().Unix())
			for _, res := range results {
				excl := int64(0)
				if res.OwnerID == uid {
					excl = sc.AuthKeyID
				}
				r.bus.PublishToUser(res.OwnerID, excl, &tl.Updates{
					Updates: []tl.UpdateClass{&tl.UpdateNewMessage{Message: r.messageRowToTL(res.Msg), Pts: res.PTS, PtsCount: 1}},
					Date:    now,
				})
			}
		}
	}
	_ = r.store.DeleteChatUser(ctx, in.ChatId, targetID)
	c, _ = r.store.GetChat(ctx, in.ChatId)
	parts, _ := r.store.GetChatParticipants(ctx, in.ChatId)
	upds, users, chatTL := r.emitAndBroadcastChatAction(ctx, sc, c, parts, uid, nil, targetID)
	return &tl.Updates{
		Updates: upds,
		Chats:   []tl.ChatClass{chatTL},
		Users:   users,
		Date:    int32(time.Now().Unix()),
	}, nil
}

func (r *Router) messagesEditChatTitle(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesEditChatTitleRequest)
	if err := r.store.EditChatTitle(ctx, in.ChatId, in.Title); err != nil {
		return nil, &session.RPCError{Code: 400, Message: "CHAT_ID_INVALID"}
	}
	c, _ := r.store.GetChat(ctx, in.ChatId)
	parts, _ := r.store.GetChatParticipants(ctx, in.ChatId)
	if c == nil {
		return nil, &session.RPCError{Code: 400, Message: "CHAT_ID_INVALID"}
	}
	upds, users, chatTL := r.emitAndBroadcastChatAction(
		ctx, sc, c, parts, uid,
		&tl.MessageActionChatEditTitle{Title: in.Title},
	)
	return &tl.Updates{
		Updates: append(upds, &tl.UpdateChat{ChatId: in.ChatId}),
		Chats:   []tl.ChatClass{chatTL},
		Users:   users,
		Date:    int32(time.Now().Unix()),
	}, nil
}

func (r *Router) messagesSearch(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSearchRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	rows, err := r.store.SearchMessages(ctx, uid, pt, pid, in.Q, int(in.Limit))
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	tlMsgs := make([]tl.MessageClass, 0, len(rows))
	for _, m := range rows {
		tlMsgs = append(tlMsgs, r.messageRowToTL(m))
	}
	r.hydrateMessageReactions(ctx, uid, tlMsgs)
	users, chats := r.collectPeersForMessages(ctx, uid, rows, nil, nil)
	return &tl.MessagesMessagesSlice{
		Count:    int32(len(tlMsgs)),
		Messages: tlMsgs,
		Chats:    chats,
		Users:    users,
	}, nil
}

func (r *Router) messagesSearchGlobal(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSearchGlobalRequest)
	rows, err := r.store.SearchMessages(ctx, uid, 0, 0, in.Q, int(in.Limit))
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	tlMsgs := make([]tl.MessageClass, 0, len(rows))
	for _, m := range rows {
		tlMsgs = append(tlMsgs, r.messageRowToTL(m))
	}
	r.hydrateMessageReactions(ctx, uid, tlMsgs)
	users, chats := r.collectPeersForMessages(ctx, uid, rows, nil, nil)
	return &tl.MessagesMessagesSlice{
		Count:    int32(len(tlMsgs)),
		Messages: tlMsgs,
		Chats:    chats,
		Users:    users,
	}, nil
}

func messagesFilterKind(f tl.MessagesFilterClass) string {
	switch f.(type) {
	case *tl.InputMessagesFilterPhotos:
		return "photo"
	case *tl.InputMessagesFilterVideo, *tl.InputMessagesFilterRoundVideo:
		return "video"
	case *tl.InputMessagesFilterPhotoVideo:
		return "photo"
	case *tl.InputMessagesFilterDocument:
		return "document"
	case *tl.InputMessagesFilterVoice, *tl.InputMessagesFilterRoundVoice:
		return "voice"
	case *tl.InputMessagesFilterMusic:
		return "music"
	case *tl.InputMessagesFilterGif:
		return "gif"
	case *tl.InputMessagesFilterUrl:
		return "url"
	case *tl.InputMessagesFilterPinned:
		return "pinned"
	default:
		return ""
	}
}

func (r *Router) messagesGetSearchCounters(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetSearchCountersRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	out := make([]tl.MessagesSearchCounterClass, 0, len(in.Filters))
	for _, f := range in.Filters {
		var cnt int32
		if perr == nil {
			cnt, _ = r.store.CountMessagesByFilter(ctx, uid, pt, pid, messagesFilterKind(f))
		}
		out = append(out, &tl.MessagesSearchCounter{Filter: f, Count: cnt})
	}
	return &tl.VectorObject[tl.MessagesSearchCounterClass]{Items: out}, nil
}

// StartScheduler polls scheduled_messages and delivers due messages until ctx is cancelled.
func (r *Router) StartScheduler(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.ProcessDueScheduledMessages(ctx)
		}
	}
}

// ProcessDueScheduledMessages delivers any due scheduled messages immediately.
func (r *Router) ProcessDueScheduledMessages(ctx context.Context) {
	if r.store == nil {
		return
	}
	rows, err := r.store.PopDueScheduledMessages(ctx, 50)
	if err != nil {
		return
	}
	for _, m := range rows {
		sc := &session.SessionContext{UserID: m.OwnerID}
		_, _ = r.deliverMessage(ctx, sc, m.OwnerID, m.PeerType, m.PeerID, time.Now().UnixNano(), m.Message, "", nil, nil, 0)
	}
}
