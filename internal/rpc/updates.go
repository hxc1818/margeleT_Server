package rpc

import (
	"context"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerUpdates() {
	r.register(&tl.UpdatesGetStateRequest{}, r.updatesGetState)
	r.register(&tl.UpdatesGetDifferenceRequest{}, r.updatesGetDifference)
	r.register(&tl.LegacyUpdatesGetDifferenceRequest{}, r.updatesGetDifference)
	r.register(&tl.UpdatesGetChannelDifferenceRequest{}, r.updatesGetChannelDifference)
}

func (r *Router) updatesGetState(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	u, err := r.store.GetUserByID(ctx, uid)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "USER_INVALID"}
	}
	return &tl.UpdatesState{
		Pts:  u.PTS,
		Qts:  u.QTS,
		Date: int32(time.Now().Unix()),
		Seq:  u.Seq,
	}, nil
}

func (r *Router) updatesGetDifference(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	var pts, qts int32
	limit := 100
	switch in := req.(type) {
	case *tl.UpdatesGetDifferenceRequest:
		pts = in.Pts
		qts = in.Qts
		if in.PtsLimit != nil && *in.PtsLimit > 0 {
			limit = int(*in.PtsLimit)
		}
	case *tl.LegacyUpdatesGetDifferenceRequest:
		pts = in.Pts
		qts = in.Qts
		if in.PtsTotalLimit != nil && *in.PtsTotalLimit > 0 {
			limit = int(*in.PtsTotalLimit)
		}
	}
	u, err := r.store.GetUserByID(ctx, uid)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "USER_INVALID"}
	}

	rawUpdates, lastPTS, err := r.store.GetPTSDifference(ctx, uid, pts, limit)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	rawQTS, lastQTS, _ := r.store.GetSecretQTSDifference(ctx, uid, qts, limit)
	now := int32(time.Now().Unix())
	if len(rawUpdates) == 0 && len(rawQTS) == 0 {
		return &tl.UpdatesDifferenceEmpty{Date: now, Seq: u.Seq}, nil
	}

	var newMessages []tl.MessageClass
	var newEncryptedMessages []tl.EncryptedMessageClass
	var otherUpdates []tl.UpdateClass
	userSet := map[int64]bool{uid: true}
	chatSet := map[int64]bool{}

	for _, b := range rawUpdates {
		obj, err := tl.Unmarshal(b)
		if err != nil {
			continue
		}
		switch upd := obj.(type) {
		case *tl.UpdateNewMessage:
			newMessages = append(newMessages, upd.Message)
			if m, ok := upd.Message.(*tl.Message); ok {
				if pu, ok := m.FromId.(*tl.PeerUser); ok {
					userSet[pu.UserId] = true
				}
				if pu, ok := m.PeerId.(*tl.PeerUser); ok {
					userSet[pu.UserId] = true
				} else if pc, ok := m.PeerId.(*tl.PeerChat); ok {
					chatSet[pc.ChatId] = true
				}
			}
		case tl.UpdateClass:
			otherUpdates = append(otherUpdates, upd)
		}
	}

	for _, b := range rawQTS {
		obj, err := tl.Unmarshal(b)
		if err != nil {
			continue
		}
		switch upd := obj.(type) {
		case *tl.UpdateNewEncryptedMessage:
			if upd.Message != nil {
				newEncryptedMessages = append(newEncryptedMessages, upd.Message)
			}
		case tl.UpdateClass:
			otherUpdates = append(otherUpdates, upd)
		}
	}

	stateQTS := u.QTS
	if len(rawQTS) > 0 && lastQTS > qts {
		stateQTS = lastQTS
	}

	userIDs := make([]int64, 0, len(userSet))
	for id := range userSet {
		userIDs = append(userIDs, id)
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, userIDs)
	users := make([]tl.UserClass, 0, len(uRows))
	for _, ur := range uRows {
		users = append(users, r.userToTL(ctx, ur, uid))
	}

	var chats []tl.ChatClass
	if len(chatSet) > 0 {
		cIDs := make([]int64, 0, len(chatSet))
		for id := range chatSet {
			cIDs = append(cIDs, id)
		}
		cRows, _ := r.store.GetChatsByIDs(ctx, cIDs)
		for _, cr := range cRows {
			chats = append(chats, r.chatToTL(cr, 0, uid))
		}
	}

	return &tl.UpdatesDifference{
		NewMessages:          newMessages,
		NewEncryptedMessages: newEncryptedMessages,
		OtherUpdates:         otherUpdates,
		Chats:                chats,
		Users:                users,
		State: &tl.UpdatesState{
			Pts:  lastPTS,
			Qts:  stateQTS,
			Date: now,
			Seq:  u.Seq,
		},
	}, nil
}

func (r *Router) updatesGetChannelDifference(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.UpdatesGetChannelDifferenceRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	ch, err := r.store.GetChannel(ctx, chID)
	if err != nil || ch == nil {
		return nil, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
	}
	limit := int(in.Limit)
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rawUpdates, lastPTS, err := r.store.GetChannelPTSDifference(ctx, chID, in.Pts, limit)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	if len(rawUpdates) == 0 {
		return &tl.UpdatesChannelDifferenceEmpty{
			Final:   true,
			Pts:     ch.PTS,
			Timeout: tl.Ptr(int32(30)),
		}, nil
	}

	var newMessages []tl.MessageClass
	var otherUpdates []tl.UpdateClass
	uSet := map[int64]bool{uid: true}

	for _, b := range rawUpdates {
		obj, err := tl.Unmarshal(b)
		if err != nil {
			continue
		}
		switch upd := obj.(type) {
		case *tl.UpdateNewChannelMessage:
			newMessages = append(newMessages, upd.Message)
			if m, ok := upd.Message.(*tl.Message); ok {
				if pu, ok := m.FromId.(*tl.PeerUser); ok {
					uSet[pu.UserId] = true
				}
			}
		case tl.UpdateClass:
			otherUpdates = append(otherUpdates, upd)
		}
	}

	uIDs := make([]int64, 0, len(uSet))
	for id := range uSet {
		uIDs = append(uIDs, id)
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, uIDs)
	users := make([]tl.UserClass, 0, len(uRows))
	for _, u := range uRows {
		users = append(users, r.userToTL(ctx, u, uid))
	}

	partCount, _ := r.store.CountChannelParticipants(ctx, chID)
	return &tl.UpdatesChannelDifference{
		Final:        true,
		Pts:          lastPTS,
		Timeout:      tl.Ptr(int32(30)),
		NewMessages:  newMessages,
		OtherUpdates: otherUpdates,
		Chats:        []tl.ChatClass{r.channelToTL(ch, partCount, false)},
		Users:        users,
	}, nil
}
