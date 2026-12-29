package rpc

import (
	"context"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerEphemeral() {
	r.register(&tl.EphemeralSendMessageRequest{}, r.ephemeralSendMessage)
	r.register(&tl.EphemeralDeleteMessageRequest{}, r.ephemeralDeleteMessage)
	r.register(&tl.EphemeralReportMessageRequest{}, r.ephemeralReportMessage)
	r.register(&tl.EphemeralGetCallbackAnswerRequest{}, r.ephemeralGetCallbackAnswer)
	r.register(&tl.EphemeralEditMessageRequest{}, r.ephemeralEditMessage)
	r.register(&tl.EphemeralDeleteWelcomeMessageRequest{}, r.ephemeralDeleteWelcomeMessage)
	r.register(&tl.EphemeralDeleteAllWelcomeMessagesRequest{}, r.ephemeralDeleteAllWelcomeMessages)
	r.register(&tl.EphemeralGetWelcomeMessagesRequest{}, r.ephemeralGetWelcomeMessages)
}

func (r *Router) ephemeralSendMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.EphemeralSendMessageRequest)
	pt := store.PeerTypeUser
	targetID, _ := resolveInputUserID(sc, in.ReceiverId)
	if in.Peer != nil {
		p2, pid2, err := resolveInputPeer(sc, in.Peer)
		if err == nil && pid2 != 0 {
			pt = p2
			if targetID == 0 {
				targetID = pid2
			}
		}
	}
	if targetID == 0 {
		targetID = uid
	}
	_, _ = r.store.AddEphemeralMessage(ctx, pt, targetID, uid, in.Message)
	if in.Welcome {
		_ = r.store.SetEphemeralWelcome(ctx, uid, targetID, in.Message)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) ephemeralEditMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.EphemeralEditMessageRequest)
	msg := ""
	if in.Message != nil {
		msg = *in.Message
	}
	_ = r.store.EditEphemeralMessage(ctx, int64(in.Id), msg)
	if in.Welcome {
		targetID, _ := resolveInputUserID(sc, in.ReceiverId)
		if targetID == 0 && in.Peer != nil {
			_, targetID, _ = resolveInputPeer(sc, in.Peer)
		}
		if targetID == 0 {
			targetID = uid
		}
		_ = r.store.SetEphemeralWelcome(ctx, uid, targetID, msg)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) ephemeralDeleteMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.EphemeralDeleteMessageRequest)
	_ = r.store.DeleteEphemeralMessage(ctx, int64(in.Id))
	return tl.FromBool(true), nil
}

func (r *Router) ephemeralDeleteWelcomeMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.EphemeralDeleteWelcomeMessageRequest)
	_, pid, err := resolveInputPeer(sc, in.Peer)
	if err == nil && pid != 0 {
		_ = r.store.SetEphemeralWelcome(ctx, uid, pid, "")
	}
	return tl.FromBool(true), nil
}

func (r *Router) ephemeralDeleteAllWelcomeMessages(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListEphemeralWelcome(ctx, uid)
	for _, w := range rows {
		_ = r.store.SetEphemeralWelcome(ctx, uid, w.PeerID, "")
	}
	return tl.FromBool(true), nil
}

func (r *Router) ephemeralReportMessage(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.ReportResultReported{}, nil
}

func (r *Router) ephemeralGetCallbackAnswer(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesBotCallbackAnswer{CacheTime: 5}, nil
}

func (r *Router) ephemeralGetWelcomeMessages(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListEphemeralWelcome(ctx, uid)
	msgs := make([]tl.EphemeralMessageClass, 0, len(rows))
	now := int32(time.Now().Unix())
	var hash int64 = 1
	for i, w := range rows {
		if w.Text == "" {
			continue
		}
		msgs = append(msgs, &tl.EphemeralMessage{
			Out:             true,
			WelcomeTemplate: true,
			Id:              int32(i + 1),
			FromId:          &tl.PeerUser{UserId: uid},
			PeerId:          &tl.PeerUser{UserId: w.PeerID},
			ReceiverId:      w.PeerID,
			Date:            now,
			Message:         w.Text,
		})
		hash = hash*31 + w.PeerID
	}
	return &tl.EphemeralWelcomeMessages{
		Hash:     hash,
		Messages: msgs,
	}, nil
}
