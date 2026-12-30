package rpc

import (
	"context"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerStickers() {
	r.register(&tl.StickersCreateStickerSetRequest{}, r.stickersCreateStickerSet)
	r.register(&tl.StickersRemoveStickerFromSetRequest{}, r.stickersRemoveStickerFromSet)
	r.register(&tl.StickersChangeStickerPositionRequest{}, r.stickersChangeStickerPosition)
	r.register(&tl.StickersAddStickerToSetRequest{}, r.stickersAddStickerToSet)
	r.register(&tl.StickersSetStickerSetThumbRequest{}, r.stickersSetStickerSetThumb)
	r.register(&tl.StickersCheckShortNameRequest{}, r.stickersCheckShortName)
	r.register(&tl.StickersSuggestShortNameRequest{}, r.stickersSuggestShortName)
	r.register(&tl.StickersChangeStickerRequest{}, r.stickersChangeSticker)
	r.register(&tl.StickersRenameStickerSetRequest{}, r.stickersRenameStickerSet)
	r.register(&tl.StickersDeleteStickerSetRequest{}, r.stickersDeleteStickerSet)
	r.register(&tl.StickersReplaceStickerRequest{}, r.stickersReplaceSticker)
}

func stickerSetRowToTL(ss *store.StickerSetRow, viewerID int64) *tl.StickerSet {
	return &tl.StickerSet{
		Creator:       ss.OwnerID != 0 && ss.OwnerID == viewerID,
		Official:      ss.OwnerID == 0,
		Archived:      ss.Archived,
		Emojis:        ss.IsEmoji,
		Masks:         ss.IsMask,
		Id:            ss.ID,
		AccessHash:    ss.AccessHash,
		Title:         ss.Title,
		ShortName:     ss.ShortName,
		Count:         ss.Count,
		InstalledDate: tl.Ptr(int32(time.Now().Unix())),
		Hash:          ss.Count + 1,
	}
}

func (r *Router) stickerItemDocTL(ctx context.Context, docID int64, emoticon string, setID, setAccessHash int64) *tl.Document {
	now := int32(time.Now().Unix())
	ah := docID ^ 0x5a5a5a5a
	ref := []byte{1}
	mime := "image/webp"
	var sz int64
	if rsf, err := r.store.GetRemoteStickerFile(ctx, docID); err == nil && rsf != nil {
		return r.stickerItemDocTLWithMeta(ctx, docID, emoticon, setID, setAccessHash, rsf.IsEmoji, rsf)
	}
	if raw := starGiftStickerBytes(docID); len(raw) > 0 {
		sz = int64(len(raw))
	} else if f, err := r.store.GetFileByID(ctx, docID); err == nil && f != nil {
		ah = f.AccessHash
		ref = f.FileReference
		if f.MimeType != "" {
			mime = f.MimeType
		}
		sz = f.Size
	}
	if sz <= 0 {
		sz = 512
	}
	var ssRef tl.InputStickerSetClass = &tl.InputStickerSetEmpty{}
	if setID != 0 {
		ssRef = &tl.InputStickerSetID{Id: setID, AccessHash: setAccessHash}
	}
	return &tl.Document{
		Id:            docID,
		AccessHash:    ah,
		FileReference: ref,
		Date:          now,
		MimeType:      mime,
		Size:          sz,
		DcId:          r.cfg.DCID,
		Attributes: []tl.DocumentAttributeClass{
			&tl.DocumentAttributeImageSize{W: 512, H: 512},
			&tl.DocumentAttributeSticker{Alt: emoticon, Stickerset: ssRef},
		},
	}
}

func (r *Router) buildMessagesStickerSetTL(ctx context.Context, viewerID int64, ss *store.StickerSetRow, items []store.StickerItemRow) *tl.MessagesStickerSet {
	set := stickerSetRowToTL(ss, viewerID)
	docs := make([]tl.DocumentClass, 0, len(items))
	var packOrder []string
	packMap := make(map[string][]int64)
	for _, it := range items {
		docs = append(docs, r.stickerItemDocTL(ctx, it.DocumentID, it.Emoticon, ss.ID, ss.AccessHash))
		emo := it.Emoticon
		if emo == "" {
			emo = "🙂"
		}
		if _, exists := packMap[emo]; !exists {
			packOrder = append(packOrder, emo)
		}
		packMap[emo] = append(packMap[emo], it.DocumentID)
	}
	packs := make([]tl.StickerPackClass, 0, len(packOrder))
	for _, emo := range packOrder {
		packs = append(packs, &tl.StickerPack{Emoticon: emo, Documents: packMap[emo]})
	}
	return &tl.MessagesStickerSet{
		Set:       set,
		Packs:     packs,
		Documents: docs,
	}
}

func extractStickerSetItem(item tl.InputStickerSetItemClass) (tl.InputDocumentClass, string, bool) {
	switch si := item.(type) {
	case *tl.InputStickerSetItem:
		return si.Document, si.Emoji, true
	case *tl.AndroidInputStickerSetItem:
		return si.Document, si.Emoji, true
	default:
		return nil, "", false
	}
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
		if doc, emo, ok := extractStickerSetItem(item); ok {
			if idoc, ok := doc.(*tl.InputDocument); ok {
				docIDs = append(docIDs, idoc.Id)
				emos = append(emos, emo)
			}
		}
	}
	ss, err := r.store.CreateStickerSet(ctx, uid, in.Title, in.ShortName, in.Emojis, in.Masks, docIDs, emos)
	if err != nil {
		return nil, &session.RPCError{Code: 400, Message: "SHORT_NAME_OCCUPIED"}
	}
	ssFull, items, err := r.store.GetStickerSetWithItems(ctx, ss.ID, "")
	if err != nil || ssFull == nil {
		return &tl.MessagesStickerSet{Set: stickerSetRowToTL(ss, uid)}, nil
	}
	return r.buildMessagesStickerSetTL(ctx, uid, ssFull, items), nil
}

func (r *Router) stickersAddStickerToSet(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StickersAddStickerToSetRequest)
	setID, shortName := inputStickerSetID(in.Stickerset)
	doc, emo, ok := extractStickerSetItem(in.Sticker)
	if !ok {
		return nil, &session.RPCError{Code: 400, Message: "STICKER_INVALID"}
	}
	docID := inputDocID(doc)
	if docID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "STICKER_INVALID"}
	}
	ss, items, err := r.store.AddStickerToSet(ctx, uid, setID, shortName, docID, emo)
	if err != nil || ss == nil {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	return r.buildMessagesStickerSetTL(ctx, uid, ss, items), nil
}

func (r *Router) stickersRemoveStickerFromSet(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StickersRemoveStickerFromSetRequest)
	docID := inputDocID(in.Sticker)
	ss, items, err := r.store.RemoveStickerFromSet(ctx, uid, docID)
	if err != nil || ss == nil {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	return r.buildMessagesStickerSetTL(ctx, uid, ss, items), nil
}

func (r *Router) stickersChangeStickerPosition(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StickersChangeStickerPositionRequest)
	docID := inputDocID(in.Sticker)
	ss, items, err := r.store.ChangeStickerPosition(ctx, uid, docID, in.Position)
	if err != nil || ss == nil {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	return r.buildMessagesStickerSetTL(ctx, uid, ss, items), nil
}

func (r *Router) stickersSetStickerSetThumb(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StickersSetStickerSetThumbRequest)
	setID, shortName := inputStickerSetID(in.Stickerset)
	ss, items, err := r.store.GetStickerSetWithItems(ctx, setID, shortName)
	if err != nil || ss == nil {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	var thumbDoc int64
	if in.Thumb != nil {
		thumbDoc = inputDocID(in.Thumb)
	} else if in.ThumbDocumentId != nil {
		thumbDoc = *in.ThumbDocumentId
	}
	if thumbDoc != 0 {
		_ = r.store.SetKV(ctx, ss.OwnerID, "stickerset_thumb", ss.ShortName, map[string]int64{"thumb_doc_id": thumbDoc})
	}
	return r.buildMessagesStickerSetTL(ctx, uid, ss, items), nil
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

func (r *Router) stickersRenameStickerSet(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StickersRenameStickerSetRequest)
	setID, shortName := inputStickerSetID(in.Stickerset)
	ss, items, err := r.store.RenameStickerSet(ctx, uid, setID, shortName, in.Title)
	if err != nil || ss == nil {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	return r.buildMessagesStickerSetTL(ctx, uid, ss, items), nil
}

func (r *Router) stickersDeleteStickerSet(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StickersDeleteStickerSetRequest)
	setID, shortName := inputStickerSetID(in.Stickerset)
	if err := r.store.DeleteStickerSet(ctx, uid, setID, shortName); err != nil {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	return tl.FromBool(true), nil
}

func (r *Router) stickersChangeSticker(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StickersChangeStickerRequest)
	docID := inputDocID(in.Sticker)
	emo := ""
	if in.Emoji != nil {
		emo = *in.Emoji
	}
	ss, items, err := r.store.ChangeStickerEmoji(ctx, uid, docID, emo)
	if err != nil || ss == nil {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	return r.buildMessagesStickerSetTL(ctx, uid, ss, items), nil
}

func (r *Router) stickersReplaceSticker(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StickersReplaceStickerRequest)
	oldID := inputDocID(in.Sticker)
	doc, emo, ok := extractStickerSetItem(in.NewSticker)
	if !ok {
		return nil, &session.RPCError{Code: 400, Message: "STICKER_INVALID"}
	}
	newID := inputDocID(doc)
	ss, items, err := r.store.ReplaceStickerInSet(ctx, uid, oldID, newID, emo)
	if err != nil || ss == nil {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	return r.buildMessagesStickerSetTL(ctx, uid, ss, items), nil
}

func (r *Router) messagesGetStickerSet(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, _ := requireAuth(sc)
	_, _, _ = r.store.EnsureDefaultStickerSet(ctx, uid)
	in := req.(*tl.MessagesGetStickerSetRequest)
	setID, shortName := inputStickerSetID(in.Stickerset)
	if setID == 0 && shortName == "" {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	ss, items, err := r.store.GetStickerSetWithItems(ctx, setID, shortName)
	if err != nil || ss == nil {
		// Auto-seed default pack if specifically queried or fallback to valid empty set.
		if setID == store.Default3DStickerSetID || strings.EqualFold(shortName, store.Default3DStickerSetShortName) {
			ss, items, _ = r.store.EnsureDefaultStickerSet(ctx, uid)
		}
	}
	if ss == nil {
		return &tl.MessagesStickerSet{
			Set: &tl.StickerSet{
				Id:        setID,
				Title:     shortName,
				ShortName: shortName,
				Hash:      1,
			},
		}, nil
	}
	return r.buildMessagesStickerSetTL(ctx, uid, ss, items), nil
}

func (r *Router) messagesGetAllStickers(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	_, _, _ = r.store.EnsureDefaultStickerSet(ctx, uid)
	rows, _ := r.store.ListInstalledStickerSets(ctx, uid, false)
	sets := make([]tl.StickerSetClass, 0, len(rows))
	var hashAcc int64 = 1
	for _, row := range rows {
		cp := row
		sets = append(sets, stickerSetRowToTL(&cp, uid))
		hashAcc = hashAcc*31 + row.ID + int64(row.Count)
	}
	if in, ok := req.(*tl.MessagesGetAllStickersRequest); ok && in.Hash != 0 && in.Hash == hashAcc {
		return &tl.MessagesAllStickersNotModified{}, nil
	}
	return &tl.MessagesAllStickers{
		Hash: hashAcc,
		Sets: sets,
	}, nil
}

func (r *Router) messagesGetStickers(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	_, _, _ = r.store.EnsureDefaultStickerSet(ctx, uid)
	in := req.(*tl.MessagesGetStickersRequest)
	items, _ := r.store.SearchStickersByEmoji(ctx, in.Emoticon)
	docs := make([]tl.DocumentClass, 0, len(items))
	for _, it := range items {
		docs = append(docs, r.stickerItemDocTL(ctx, it.DocumentID, it.Emoticon, it.SetID, it.SetID^0x51a7c3))
	}
	hashAcc := int64(len(docs)) + 1
	if in.Hash != 0 && in.Hash == hashAcc {
		return &tl.MessagesStickersNotModified{}, nil
	}
	return &tl.MessagesStickers{
		Hash:     hashAcc,
		Stickers: docs,
	}, nil
}

func (r *Router) messagesGetAvailableReactions(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	defs := []struct {
		Emoji string
		Title string
		DocID int64
	}{
		{"👍", "Thumbs Up", 9005007},
		{"❤️", "Red Heart", 9005004},
		{"🔥", "Fire", 9005018},
		{"🎉", "Party", 9005016},
		{"🤩", "Star-Struck", 9005002},
		{"🥰", "Heart Face", 9005020},
		{"💎", "Diamond", 9005003},
		{"🦄", "Unicorn", 9005019},
	}
	out := make([]tl.AvailableReactionClass, 0, len(defs))
	for _, d := range defs {
		icon := r.stickerItemDocTL(context.Background(), d.DocID, d.Emoji, store.Default3DStickerSetID, store.Default3DStickerSetID^0x51a7c3)
		out = append(out, &tl.AvailableReaction{
			Reaction:          d.Emoji,
			Title:             d.Title,
			StaticIcon:        icon,
			AppearAnimation:   icon,
			SelectAnimation:   icon,
			ActivateAnimation: icon,
			EffectAnimation:   icon,
		})
	}
	return &tl.MessagesAvailableReactions{
		Hash:      1,
		Reactions: out,
	}, nil
}

