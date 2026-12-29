package rpc

import (
	"context"
	"fmt"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerAicompose() {
	r.register(&tl.AicomposeCreateToneRequest{}, r.aicomposeCreateTone)
	r.register(&tl.AicomposeUpdateToneRequest{}, r.aicomposeUpdateTone)
	r.register(&tl.AicomposeSaveToneRequest{}, r.aicomposeBoolOK)
	r.register(&tl.AicomposeDeleteToneRequest{}, r.aicomposeDeleteTone)
	r.register(&tl.AicomposeGetToneRequest{}, r.aicomposeGetTones)
	r.register(&tl.AicomposeGetTonesRequest{}, r.aicomposeGetTones)
	r.register(&tl.AicomposeGetToneExampleRequest{}, r.aicomposeGetToneExample)
	r.register(&tl.AicomposeSetChatStyleRequest{}, r.aicomposeBoolOK)
}

func (r *Router) aicomposeBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func toneRowToTL(row store.AIToneRow) *tl.AiComposeTone {
	return &tl.AiComposeTone{
		Creator:    true,
		Id:         row.ID,
		AccessHash: row.ID ^ 0xa1c0,
		Slug:       fmt.Sprintf("tone_%d", row.ID),
		Title:      row.Title,
		Prompt:     tl.Ptr(row.Prompt),
	}
}

func (r *Router) aicomposeCreateTone(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AicomposeCreateToneRequest)
	row, err := r.store.CreateAITone(ctx, uid, in.Title, in.Prompt)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "TONE_CREATE_FAILED"}
	}
	t := toneRowToTL(*row)
	t.EmojiId = tl.Ptr(in.EmojiId)
	return t, nil
}

func (r *Router) aicomposeUpdateTone(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AicomposeUpdateToneRequest)
	title := "Custom Tone"
	if in.Title != nil {
		title = *in.Title
	}
	var id int64 = 1
	if tid, ok := in.Tone.(*tl.InputAiComposeToneID); ok {
		id = tid.Id
	}
	return &tl.AiComposeTone{
		Creator:    true,
		Id:         id,
		AccessHash: id ^ 0xa1c0,
		Slug:       fmt.Sprintf("tone_%d", id),
		Title:      title,
		Prompt:     in.Prompt,
	}, nil
}

func (r *Router) aicomposeDeleteTone(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AicomposeDeleteToneRequest)
	if tid, ok := in.Tone.(*tl.InputAiComposeToneID); ok {
		_ = r.store.DeleteAITone(ctx, uid, tid.Id)
	}
	return tl.FromBool(true), nil
}

func (r *Router) aicomposeGetTones(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListAITones(ctx, uid)
	tones := make([]tl.AiComposeToneClass, 0, len(rows)+2)
	tones = append(tones,
		&tl.AiComposeToneDefault{Tone: "formal", EmojiId: 0, Title: "Formal"},
		&tl.AiComposeToneDefault{Tone: "friendly", EmojiId: 0, Title: "Friendly"},
	)
	for _, row := range rows {
		tones = append(tones, toneRowToTL(row))
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.AicomposeTones{
		Hash:  1,
		Tones: tones,
		Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) aicomposeGetToneExample(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AicomposeGetToneExampleRequest)
	src := "Let's meet tomorrow to discuss the server."
	prompt := extractAITonePrompt(in.Tone)
	out, _ := r.ai.Compose(ctx, prompt, src)
	return &tl.AiComposeToneExample{
		From: &tl.TextWithEntities{Text: src},
		To:   &tl.TextWithEntities{Text: out},
	}, nil
}
