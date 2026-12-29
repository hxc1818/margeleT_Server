package rpc

import (
	"context"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerEphemeral() {
	r.register(&tl.EphemeralSendMessageRequest{}, r.ephemeralSendMessage)
	r.register(&tl.EphemeralDeleteMessageRequest{}, r.ephemeralBoolOK)
	r.register(&tl.EphemeralReportMessageRequest{}, r.ephemeralReportMessage)
	r.register(&tl.EphemeralGetCallbackAnswerRequest{}, r.ephemeralGetCallbackAnswer)
	r.register(&tl.EphemeralEditMessageRequest{}, r.ephemeralEditMessage)
	r.register(&tl.EphemeralDeleteWelcomeMessageRequest{}, r.ephemeralBoolOK)
	r.register(&tl.EphemeralDeleteAllWelcomeMessagesRequest{}, r.ephemeralBoolOK)
	r.register(&tl.EphemeralGetWelcomeMessagesRequest{}, r.ephemeralGetWelcomeMessages)
}

func (r *Router) ephemeralBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) ephemeralSendMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.EphemeralSendMessageRequest)
	targetID, _ := resolveInputUserID(sc, in.ReceiverId)
	if targetID == 0 && in.Peer != nil {
		_, targetID, _ = resolveInputPeer(sc, in.Peer)
	}
	if targetID == 0 {
		targetID = uid
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) ephemeralEditMessage(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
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

func (r *Router) ephemeralGetWelcomeMessages(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.EphemeralWelcomeMessagesNotModified{}, nil
}
