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
	in := req.(*tl.UpdatesGetDifferenceRequest)
	u, err := r.store.GetUserByID(ctx, uid)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "USER_INVALID"}
	}

	limit := 100
	if in.PtsLimit != nil && *in.PtsLimit > 0 {
		limit = int(*in.PtsLimit)
	}
	rawUpdates, lastPTS, err := r.store.GetPTSDifference(ctx, uid, in.Pts, limit)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	now := int32(time.Now().Unix())
	if len(rawUpdates) == 0 {
		return &tl.UpdatesDifferenceEmpty{Date: now, Seq: u.Seq}, nil
	}

	var newMessages []tl.MessageClass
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
			chats = append(chats, r.chatToTL(cr, 0))
		}
	}

	return &tl.UpdatesDifference{
		NewMessages:  newMessages,
		OtherUpdates: otherUpdates,
		Chats:        chats,
		Users:        users,
		State: &tl.UpdatesState{
			Pts:  lastPTS,
			Qts:  u.QTS,
			Date: now,
			Seq:  u.Seq,
		},
	}, nil
}
