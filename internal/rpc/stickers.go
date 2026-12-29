package rpc

import (
	"context"
	"strings"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerStickers() {
	r.register(&tl.StickersCreateStickerSetRequest{}, r.stickersCreateStickerSet)
	r.register(&tl.StickersRemoveStickerFromSetRequest{}, r.stickersEmptySet)
	r.register(&tl.StickersChangeStickerPositionRequest{}, r.stickersEmptySet)
	r.register(&tl.StickersAddStickerToSetRequest{}, r.stickersEmptySet)
	r.register(&tl.StickersSetStickerSetThumbRequest{}, r.stickersEmptySet)
	r.register(&tl.StickersCheckShortNameRequest{}, r.stickersCheckShortName)
	r.register(&tl.StickersSuggestShortNameRequest{}, r.stickersSuggestShortName)
	r.register(&tl.StickersChangeStickerRequest{}, r.stickersEmptySet)
	r.register(&tl.StickersRenameStickerSetRequest{}, r.stickersRenameStickerSet)
	r.register(&tl.StickersDeleteStickerSetRequest{}, r.stickersBoolOK)
	r.register(&tl.StickersReplaceStickerRequest{}, r.stickersEmptySet)
}

func (r *Router) stickersBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) stickersEmptySet(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesStickerSet{
		Set: &tl.StickerSet{Title: "StickerSet", ShortName: "stickerset"},
	}, nil
}

func (r *Router) stickersCreateStickerSet(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StickersCreateStickerSetRequest)
	var docIDs []int64
	var emos []string
	for _, item := range in.Stickers {
		if si, ok := item.(*tl.InputStickerSetItem); ok {
			if idoc, ok := si.Document.(*tl.InputDocument); ok {
				docIDs = append(docIDs, idoc.Id)
				emos = append(emos, si.Emoji)
			}
		}
	}
	ss, err := r.store.CreateStickerSet(ctx, uid, in.Title, in.ShortName, in.Emojis, in.Masks, docIDs, emos)
	if err != nil {
		return nil, &session.RPCError{Code: 400, Message: "SHORT_NAME_OCCUPIED"}
	}
	return &tl.MessagesStickerSet{
		Set: &tl.StickerSet{
			Creator:    true,
			Emojis:     ss.IsEmoji,
			Masks:      ss.IsMask,
			Id:         ss.ID,
			AccessHash: ss.AccessHash,
			Title:      ss.Title,
			ShortName:  ss.ShortName,
			Count:      ss.Count,
			Hash:       1,
		},
	}, nil
}

func (r *Router) stickersCheckShortName(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StickersCheckShortNameRequest)
	existing, _ := r.store.GetStickerSetByShortName(ctx, strings.TrimSpace(in.ShortName))
	return tl.FromBool(existing == nil), nil
}

func (r *Router) stickersSuggestShortName(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StickersSuggestShortNameRequest)
	clean := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(in.Title), " ", "_"))
	if clean == "" {
		clean = "pack"
	}
	return &tl.StickersSuggestedShortName{ShortName: clean + "_by_margelet"}, nil
}

func (r *Router) stickersRenameStickerSet(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StickersRenameStickerSetRequest)
	return &tl.MessagesStickerSet{
		Set: &tl.StickerSet{Title: in.Title, ShortName: "renamed"},
	}, nil
}
