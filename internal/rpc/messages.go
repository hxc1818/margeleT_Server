package rpc

import (
	"context"
	"encoding/json"
	"path/filepath"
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
	r.register(&tl.MessagesGetStickersRequest{}, r.messagesGetStickers)
	r.register(&tl.MessagesGetAllStickersRequest{}, r.messagesGetAllStickers)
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
	r.register(&tl.MessagesGetStickerSetRequest{}, r.messagesGetStickerSet)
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
	r.register(&tl.MessagesGetFeaturedStickersRequest{}, func(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
		return &tl.MessagesFeaturedStickers{Hash: 1}, nil
	})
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
			chats = append(chats, r.chatToTL(c, int32(len(parts))))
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
						tlMsgs = append(tlMsgs, r.channelMessageToTL(cm, ch))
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
	var extraU, extraC []int64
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
			msgIDs = append(msgIDs, d.TopMessageID)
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
	tlMsgs := make([]tl.MessageClass, 0, len(msgRows))
	for _, m := range msgRows {
		tlMsgs = append(tlMsgs, r.messageRowToTL(m))
	}
	users, chats := r.collectPeersForMessages(ctx, uid, msgRows, extraU, extraC)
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
			tlMsgs = append(tlMsgs, r.channelMessageToTL(m, ch))
			if m.FromID != 0 {
				uIDs = append(uIDs, m.FromID)
			}
		}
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
			chats = append(chats, r.chatToTL(c, 1))
		}
	case store.PeerTypeChannel:
		if ch, err := r.store.GetChannel(ctx, pid); err == nil && ch != nil {
			chats = append(chats, r.channelToTL(ch, 1, false))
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

	if pt == store.PeerTypeUser {
		if err := r.checkUserBlocked(ctx, uid, pid); err != nil {
			return nil, err
		}
		targetUser, err := r.store.GetUserByID(ctx, pid)
		if err != nil || targetUser == nil {
			return nil, &session.RPCError{Code: 400, Message: "PEER_ID_INVALID"}
		}
		senderRes, recRes, err := r.store.SendDirectMessage(ctx, uid, pid, randomID, text, mediaType, mediaJSON, nil, replyToMsgID, buildUpd)
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "SEND_MESSAGE_FAILED"}
		}
		senderRow, _ := r.store.GetUserByID(ctx, uid)
		senderTLMsg := r.messageRowToTL(senderRes.Msg)

		// Push to sender's other logged-in devices
		if r.bus != nil {
			r.bus.PublishToUser(uid, sc.AuthKeyID, &tl.Updates{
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
		results, err := r.store.SendChatMessage(ctx, pid, uid, randomID, text, mediaType, mediaJSON, nil, replyToMsgID, buildUpd)
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "SEND_CHAT_MESSAGE_FAILED"}
		}
		senderRow, _ := r.store.GetUserByID(ctx, uid)
		chatTL := r.chatToTL(chat, int32(len(results)))

		var senderRes *store.DeliveryResult
		for i := range results {
			res := results[i]
			if res.OwnerID == uid {
				senderRes = &res
				if r.bus != nil {
					r.bus.PublishToUser(uid, sc.AuthKeyID, &tl.Updates{
						Updates: []tl.UpdateClass{&tl.UpdateNewMessage{Message: r.messageRowToTL(res.Msg), Pts: res.PTS, PtsCount: 1}},
						Users:   []tl.UserClass{r.userToTL(ctx, senderRow, uid)},
						Chats:   []tl.ChatClass{chatTL},
						Date:    now,
					})
				}
			} else if r.bus != nil {
				r.bus.PublishToUser(res.OwnerID, 0, &tl.Updates{
					Updates: []tl.UpdateClass{&tl.UpdateNewMessage{Message: r.messageRowToTL(res.Msg), Pts: res.PTS, PtsCount: 1}},
					Users:   []tl.UserClass{r.userToTL(ctx, senderRow, res.OwnerID)},
					Chats:   []tl.ChatClass{chatTL},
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
			Chats: []tl.ChatClass{chatTL},
			Date:  now,
		}, nil
	}

	if pt == store.PeerTypeChannel {
		ch, err := r.store.GetChannel(ctx, pid)
		if err != nil || ch == nil {
			return nil, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
		}
		cm, pts, memberIDs, err := r.store.SendChannelMessage(ctx, pid, uid, text, mediaType, mediaJSON, nil, replyToMsgID, 0,
			func(msg store.ChannelMessageRow, p int32) ([]byte, error) {
				return tl.Marshal(&tl.UpdateNewChannelMessage{
					Message:  r.channelMessageToTL(msg, ch),
					Pts:      p,
					PtsCount: 1,
				})
			})
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "SEND_CHANNEL_MESSAGE_FAILED"}
		}
		senderRow, _ := r.store.GetUserByID(ctx, uid)
		cnt, _ := r.store.CountChannelParticipants(ctx, pid)
		tlMsg := r.channelMessageToTL(cm, ch)
		updNew := &tl.UpdateNewChannelMessage{Message: tlMsg, Pts: pts, PtsCount: 1}
		if r.bus != nil {
			for _, memberID := range memberIDs {
				excl := int64(0)
				if memberID == uid {
					excl = sc.AuthKeyID
				}
				r.bus.PublishToUser(memberID, excl, &tl.Updates{
					Updates: []tl.UpdateClass{updNew},
					Chats:   []tl.ChatClass{r.channelToTL(ch, cnt, ch.CreatorID == memberID)},
					Users:   []tl.UserClass{r.userToTL(ctx, senderRow, memberID)},
					Date:    now,
				})
			}
		}
		return &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateMessageID{Id: cm.MsgID, RandomId: randomID},
				updNew,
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
	if in.ScheduleDate != nil && *in.ScheduleDate > int32(time.Now().Unix()) {
		schedMsgID, serr := r.store.SaveScheduledMessage(ctx, uid, pt, pid, in.Message, time.Unix(int64(*in.ScheduleDate), 0))
		if serr != nil {
			return nil, &session.RPCError{Code: 500, Message: "SCHEDULE_FAILED"}
		}
		return &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateNewScheduledMessage{
					Message: &tl.Message{
						Out:     true,
						Id:      schedMsgID,
						FromId:  &tl.PeerUser{UserId: uid},
						PeerId:  peerToTL(pt, pid),
						Date:    *in.ScheduleDate,
						Message: in.Message,
					},
				},
			},
			Date: int32(time.Now().Unix()),
		}, nil
	}
	return r.deliverMessage(ctx, sc, uid, pt, pid, in.RandomId, in.Message, "", nil, extractReplyToMsgID(in.ReplyTo))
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

	var mediaType string
	var meta storedMediaMeta

	switch m := in.Media.(type) {
	case *tl.InputMediaUploadedPhoto:
		fRow, err := r.assembleInputFile(ctx, sc.AuthKeyID, uid, m.File, "photo", "image/jpeg")
		if err != nil {
			return nil, err
		}
		mediaType = "photo"
		meta = storedMediaMeta{
			FileID: fRow.ID, AccessHash: fRow.AccessHash, FileRef: fRow.FileReference,
			MimeType: fRow.MimeType, FileName: fRow.FileName, Size: fRow.Size,
			Width: 800, Height: 600, DCID: fRow.DCID, Date: int32(fRow.CreatedAt.Unix()),
		}
	case *tl.InputMediaUploadedDocument:
		fRow, err := r.assembleInputFile(ctx, sc.AuthKeyID, uid, m.File, "document", m.MimeType)
		if err != nil {
			return nil, err
		}
		fileName := fRow.FileName
		for _, attr := range m.Attributes {
			if fn, ok := attr.(*tl.DocumentAttributeFilename); ok && fn.FileName != "" {
				fileName = fn.FileName
			}
		}
		if fileName == "" {
			fileName = "file" + filepath.Ext(fRow.FileName)
		}
		mediaType = "document"
		meta = storedMediaMeta{
			FileID: fRow.ID, AccessHash: fRow.AccessHash, FileRef: fRow.FileReference,
			MimeType: fRow.MimeType, FileName: fileName, Size: fRow.Size,
			DCID: fRow.DCID, Date: int32(fRow.CreatedAt.Unix()),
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
			if fRow, err := r.store.GetFileByID(ctx, id.Id); err == nil && fRow != nil {
				mediaType = "document"
				meta = storedMediaMeta{
					FileID: fRow.ID, AccessHash: fRow.AccessHash, FileRef: fRow.FileReference,
					MimeType: fRow.MimeType, FileName: fRow.FileName, Size: fRow.Size,
					DCID: fRow.DCID, Date: int32(fRow.CreatedAt.Unix()),
				}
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
	}

	if in.ScheduleDate != nil && *in.ScheduleDate > int32(time.Now().Unix()) {
		schedMsgID, serr := r.store.SaveScheduledMessage(ctx, uid, pt, pid, in.Message, time.Unix(int64(*in.ScheduleDate), 0))
		if serr == nil {
			return &tl.Updates{
				Updates: []tl.UpdateClass{
					&tl.UpdateNewScheduledMessage{
						Message: &tl.Message{
							Out:     true,
							Id:      schedMsgID,
							FromId:  &tl.PeerUser{UserId: uid},
							PeerId:  peerToTL(pt, pid),
							Date:    *in.ScheduleDate,
							Message: in.Message,
						},
					},
				},
				Date: int32(time.Now().Unix()),
			}, nil
		}
	}

	mediaJSON, _ := json.Marshal(meta)
	resp, err := r.deliverMessage(ctx, sc, uid, pt, pid, in.RandomId, in.Message, mediaType, mediaJSON, extractReplyToMsgID(in.ReplyTo))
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
	m, pts, err := r.store.EditMessage(ctx, uid, in.Id, newText)
	if err != nil {
		return nil, &session.RPCError{Code: 400, Message: "MESSAGE_NOT_MODIFIED"}
	}
	tlMsg := r.messageRowToTL(m)
	return &tl.Updates{
		Updates: []tl.UpdateClass{&tl.UpdateEditMessage{Message: tlMsg, Pts: pts, PtsCount: 1}},
		Date:    int32(time.Now().Unix()),
	}, nil
}

func (r *Router) messagesDeleteMessages(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesDeleteMessagesRequest)
	pts, err := r.store.DeleteMessages(ctx, uid, in.Id)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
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
	pts, err := r.store.DeleteHistory(ctx, uid, pt, pid, in.MaxId)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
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
		res, err := r.deliverMessage(ctx, sc, uid, pt, pid, rid, orig.Message, orig.MediaType, orig.MediaJSON, 0)
		if err == nil {
			if u, ok := res.(*tl.Updates); ok {
				allUpdates = append(allUpdates, u.Updates...)
			}
		}
	}
	return &tl.Updates{Updates: allUpdates, Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesCreateChat(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesCreateChatRequest)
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
	uRows, _ := r.store.GetUsersByIDs(ctx, allIDs)
	users := make([]tl.UserClass, 0, len(uRows))
	for _, u := range uRows {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	chatTL := r.chatToTL(chat, int32(len(parts)))
	upd := &tl.Updates{
		Chats: []tl.ChatClass{chatTL},
		Users: users,
		Date:  int32(time.Now().Unix()),
	}
	return &tl.MessagesInvitedUsers{Updates: upd}, nil
}

func (r *Router) messagesGetChats(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetChatsRequest)
	rows, _ := r.store.GetChatsByIDs(ctx, in.Id)
	chats := make([]tl.ChatClass, 0, len(rows))
	for _, c := range rows {
		parts, _ := r.store.GetChatParticipants(ctx, c.ID)
		chats = append(chats, r.chatToTL(c, int32(len(parts))))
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
	tlParts := make([]tl.ChatParticipantClass, 0, len(parts))
	uIDs := make([]int64, 0, len(parts))
	for _, p := range parts {
		uIDs = append(uIDs, p.UserID)
		switch p.Role {
		case "creator":
			tlParts = append(tlParts, &tl.ChatParticipantCreator{UserId: p.UserID})
		case "admin":
			tlParts = append(tlParts, &tl.ChatParticipantAdmin{UserId: p.UserID, InviterId: p.InviterID, Date: int32(p.Date.Unix())})
		default:
			tlParts = append(tlParts, &tl.ChatParticipant{UserId: p.UserID, InviterId: p.InviterID, Date: int32(p.Date.Unix())})
		}
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, uIDs)
	users := make([]tl.UserClass, 0, len(uRows))
	for _, u := range uRows {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.MessagesChatFull{
		FullChat: &tl.ChatFull{
			Id:             c.ID,
			About:          c.About,
			Participants:   &tl.ChatParticipants{ChatId: c.ID, Participants: tlParts, Version: c.Version},
			ChatPhoto:      &tl.PhotoEmpty{},
			NotifySettings: defaultNotifySettings(),
		},
		Chats: []tl.ChatClass{r.chatToTL(c, int32(len(parts)))},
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
	return &tl.MessagesInvitedUsers{
		Updates: &tl.Updates{
			Chats: []tl.ChatClass{r.chatToTL(c, int32(len(parts)))},
			Date:  int32(time.Now().Unix()),
		},
	}, nil
}

func (r *Router) messagesDeleteChatUser(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesDeleteChatUserRequest)
	targetID, err := resolveInputUserID(sc, in.UserId)
	if err != nil {
		return nil, err
	}
	_ = r.store.DeleteChatUser(ctx, in.ChatId, targetID)
	c, _ := r.store.GetChat(ctx, in.ChatId)
	parts, _ := r.store.GetChatParticipants(ctx, in.ChatId)
	return &tl.Updates{
		Chats: []tl.ChatClass{r.chatToTL(c, int32(len(parts)))},
		Date:  int32(time.Now().Unix()),
	}, nil
}

func (r *Router) messagesEditChatTitle(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesEditChatTitleRequest)
	if err := r.store.EditChatTitle(ctx, in.ChatId, in.Title); err != nil {
		return nil, &session.RPCError{Code: 400, Message: "CHAT_ID_INVALID"}
	}
	c, _ := r.store.GetChat(ctx, in.ChatId)
	parts, _ := r.store.GetChatParticipants(ctx, in.ChatId)
	return &tl.Updates{
		Chats: []tl.ChatClass{r.chatToTL(c, int32(len(parts)))},
		Date:  int32(time.Now().Unix()),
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
		_, _ = r.deliverMessage(ctx, sc, m.OwnerID, m.PeerType, m.PeerID, time.Now().UnixNano(), m.Message, "", nil, 0)
	}
}
