package rpc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/stickers"
	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

type cachedStickerThumb struct {
	data []byte
	mime string
}

type stickerThumbCache struct {
	mu sync.RWMutex
	m  map[string]cachedStickerThumb
}

func newStickerThumbCache() *stickerThumbCache {
	return &stickerThumbCache{m: make(map[string]cachedStickerThumb)}
}

func (c *stickerThumbCache) get(key string) (cachedStickerThumb, bool) {
	if c == nil || key == "" {
		return cachedStickerThumb{}, false
	}
	c.mu.RLock()
	v, ok := c.m[key]
	c.mu.RUnlock()
	return v, ok
}

func (c *stickerThumbCache) set(key string, b []byte, mime string) {
	if c == nil || key == "" || len(b) == 0 {
		return
	}
	if mime == "" {
		mime = "image/webp"
	}
	c.mu.Lock()
	if len(c.m) >= 512 {
		c.m = make(map[string]cachedStickerThumb)
	}
	c.m[key] = cachedStickerThumb{data: b, mime: mime}
	c.mu.Unlock()
}

func (r *Router) syncRemoteStickerSet(ctx context.Context, rs *stickers.RemoteSet) (*store.StickerSetRow, []store.StickerItemRow, error) {
	if rs == nil {
		return nil, nil, store.ErrNotFound
	}
	set := store.StickerSetRow{
		ID:         rs.ID,
		AccessHash: rs.AccessHash,
		ShortName:  rs.ShortName,
		Title:      rs.Title,
		OwnerID:    0,
		IsEmoji:    rs.IsEmoji,
		IsMask:     rs.IsMask,
		Count:      int32(len(rs.Stickers)),
	}
	items := make([]store.StickerItemRow, 0, len(rs.Stickers))
	files := make([]store.RemoteStickerFileRow, 0, len(rs.Stickers))
	for idx, st := range rs.Stickers {
		items = append(items, store.StickerItemRow{
			SetID:      rs.ID,
			DocumentID: st.DocID,
			Emoticon:   st.Emoticon,
			SortOrder:  int32(idx),
		})
		files = append(files, store.RemoteStickerFileRow{
			DocID:         st.DocID,
			SetID:         rs.ID,
			RemoteFileID:  st.FileID,
			ThumbFileID:   st.ThumbFileID,
			ThumbWidth:    st.ThumbWidth,
			ThumbHeight:   st.ThumbHeight,
			ThumbFileSize: st.ThumbFileSize,
			MimeType:      st.MimeType,
			Width:         st.Width,
			Height:        st.Height,
			Emoticon:      st.Emoticon,
			IsAnimated:    st.IsAnimated,
			IsVideo:       st.IsVideo,
			IsEmoji:       st.IsEmoji,
			FileSize:      st.FileSize,
		})
	}
	return r.store.UpsertBridgedStickerSet(ctx, set, items, files)
}

func isSystemStickerSetShortName(short string) bool {
	switch strings.ToLower(strings.TrimSpace(short)) {
	case "giftspremium", "animatedemojies", "animatedemojianimations",
		"emojigenericanimations", "emojidefaultstatuses", "emojidefaulttopicicons",
		"emojichanneldefaultstatuses", "tongifts", "dice":
		return true
	default:
		return false
	}
}

type stickerThumbInfo struct {
	has  bool
	w    int32
	h    int32
	size int64
}

func thumbInfoFromRemoteMap(items []store.StickerItemRow, remoteMap map[int64]*store.RemoteStickerFileRow) stickerThumbInfo {
	for _, it := range items {
		if m := remoteMap[it.DocumentID]; m != nil && m.ThumbFileID != "" {
			return stickerThumbInfo{
				has:  true,
				w:    m.ThumbWidth,
				h:    m.ThumbHeight,
				size: m.ThumbFileSize,
			}
		}
	}
	for _, m := range remoteMap {
		if m != nil && m.ThumbFileID != "" {
			return stickerThumbInfo{
				has:  true,
				w:    m.ThumbWidth,
				h:    m.ThumbHeight,
				size: m.ThumbFileSize,
			}
		}
	}
	return stickerThumbInfo{}
}

func (r *Router) resolveStickerSetWithBridge(ctx context.Context, viewerID int64, iss tl.InputStickerSetClass) (*store.StickerSetRow, []store.StickerItemRow, error) {
	setID, short := inputStickerSetID(iss)
	if setID == store.Default3DStickerSetID || strings.EqualFold(short, store.Default3DStickerSetShortName) || isSystemStickerSetShortName(short) {
		return r.store.EnsureDefaultStickerSet(ctx, viewerID)
	}
	if setID == 0 && strings.TrimSpace(short) == "" {
		return nil, nil, store.ErrNotFound
	}
	ss, items, err := r.store.GetStickerSetWithItems(ctx, setID, short)
	if r.bridge != nil && r.bridge.Enabled() {
		lookupShort := strings.TrimSpace(short)
		if lookupShort == "" && ss != nil {
			lookupShort = ss.ShortName
		}
		needsFetch := err != nil || ss == nil || len(items) == 0
		if !needsFetch && ss.ID >= 800_000_000_000 {
			remoteMap, _ := r.store.ListRemoteStickerFilesBySet(ctx, ss.ID)
			if len(remoteMap) == 0 {
				needsFetch = true
			} else {
				rm := remoteMap[items[0].DocumentID]
				if rm == nil || rm.FileSize == 0 || (rm.ThumbFileID != "" && rm.ThumbFileSize == 0) || (r.bridge.HasBotToken() && !strings.HasPrefix(rm.RemoteFileID, stickers.BotFileIDPrefix)) {
					needsFetch = true
				}
			}
		}
		if needsFetch && lookupShort != "" {
			if rs, bErr := r.bridge.GetSetByName(ctx, lookupShort); bErr == nil && rs != nil {
				return r.syncRemoteStickerSet(ctx, rs)
			}
		}
	}
	return ss, items, err
}

func stickerSetRowToTLState(ss *store.StickerSetRow, viewerID int64, installed bool, thumb stickerThumbInfo) *tl.StickerSet {
	s := stickerSetRowToTL(ss, viewerID)
	if installed {
		now := int32(time.Now().Unix())
		s.InstalledDate = &now
	}
	if thumb.has {
		dc := int32(1)
		ver := int32(2)
		w := thumb.w
		if w <= 0 {
			w = 128
		}
		h := thumb.h
		if h <= 0 {
			h = 128
		}
		sz := int32(thumb.size)
		if sz < 0 {
			sz = 0
		}
		thumbs := []tl.PhotoSizeClass{&tl.PhotoSize{Type: "m", W: w, H: h, Size: sz}}
		s.ThumbDcId = &dc
		s.ThumbVersion = &ver
		s.Thumbs = &thumbs
	}
	return s
}

func stickerDocFileRef(docID int64) []byte {
	sum := sha256.Sum256([]byte(fmt.Sprintf("sticker-doc:%d", docID)))
	return sum[:16]
}

func extFromStickerMime(mime string) string {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "application/x-tgsticker":
		return "tgs"
	case "video/webm":
		return "webm"
	default:
		return "webp"
	}
}

func formatFromRemoteMeta(rsf *store.RemoteStickerFileRow) string {
	if rsf == nil {
		return "static"
	}
	if rsf.IsAnimated || strings.Contains(rsf.MimeType, "tgsticker") {
		return "animated"
	}
	if rsf.IsVideo || strings.Contains(rsf.MimeType, "webm") {
		return "video"
	}
	return "static"
}

func (r *Router) stickerItemDocTLWithMeta(
	ctx context.Context,
	docID int64,
	emoticon string,
	setID, setAccessHash int64,
	isEmoji bool,
	remoteMeta *store.RemoteStickerFileRow,
) *tl.Document {
	if remoteMeta == nil && docID != 0 {
		remoteMeta, _ = r.store.GetRemoteStickerFile(ctx, docID)
	}
	if remoteMeta != nil {
		if setID == 0 {
			setID = remoteMeta.SetID
		}
		if setID != 0 && setAccessHash == 0 {
			setAccessHash = stickers.StableAccessHash(setID)
		}
		if emoticon == "" {
			emoticon = remoteMeta.Emoticon
		}
		if emoticon == "" {
			emoticon = "😀"
		}
		isEmoji = isEmoji || remoteMeta.IsEmoji
		mime := remoteMeta.MimeType
		if mime == "" {
			mime = "image/webp"
		}
		w, h := remoteMeta.Width, remoteMeta.Height
		if w <= 0 {
			w = 512
		}
		if h <= 0 {
			h = 512
		}
		sz := remoteMeta.FileSize
		if sz <= 0 {
			sz = 65536
		}
		var ssRef tl.InputStickerSetClass = &tl.InputStickerSetEmpty{}
		if setID != 0 {
			ssRef = &tl.InputStickerSetID{Id: setID, AccessHash: setAccessHash}
		}
		var thumbs *[]tl.PhotoSizeClass
		if remoteMeta.ThumbFileID != "" {
			tw := remoteMeta.ThumbWidth
			if tw <= 0 {
				tw = 128
			}
			thW := remoteMeta.ThumbHeight
			if thW <= 0 {
				thW = 128
			}
			ts := int32(remoteMeta.ThumbFileSize)
			if ts < 0 {
				ts = 0
			}
			th := []tl.PhotoSizeClass{&tl.PhotoSize{Type: "m", W: tw, H: thW, Size: ts}}
			thumbs = &th
		}
		var attrs []tl.DocumentAttributeClass
		if remoteMeta.IsVideo || mime == "video/webm" {
			attrs = append(attrs, &tl.DocumentAttributeVideo{
				Nosound:  true,
				Duration: 3,
				W:        w,
				H:        h,
			})
		} else {
			attrs = append(attrs, &tl.DocumentAttributeImageSize{W: w, H: h})
		}
		if isEmoji {
			attrs = append(attrs, &tl.DocumentAttributeCustomEmoji{
				Free:       true,
				Alt:        emoticon,
				Stickerset: ssRef,
			})
		} else {
			attrs = append(attrs, &tl.DocumentAttributeSticker{
				Alt:        emoticon,
				Stickerset: ssRef,
			})
		}
		attrs = append(attrs, &tl.DocumentAttributeFilename{
			FileName: "sticker." + extFromStickerMime(mime),
		})
		return &tl.Document{
			Id:            docID,
			AccessHash:    stickers.StableAccessHash(docID),
			FileReference: stickerDocFileRef(docID),
			Date:          1700000000,
			MimeType:      mime,
			Size:          sz,
			Thumbs:        thumbs,
			DcId:          1,
			Attributes:    attrs,
		}
	}
	return r.stickerItemDocTL(ctx, docID, emoticon, setID, setAccessHash)
}

func (r *Router) buildMessagesStickerSetTLBridged(ctx context.Context, viewerID int64, ss *store.StickerSetRow, items []store.StickerItemRow) *tl.MessagesStickerSet {
	remoteMap, _ := r.store.ListRemoteStickerFilesBySet(ctx, ss.ID)
	installed, _ := r.store.IsStickerSetInstalled(ctx, viewerID, ss.ID)
	thumb := thumbInfoFromRemoteMap(items, remoteMap)

	docs := make([]tl.DocumentClass, 0, len(items))
	packMap := make(map[string][]int64)
	var packOrder []string
	for _, it := range items {
		docs = append(docs, r.stickerItemDocTLWithMeta(ctx, it.DocumentID, it.Emoticon, ss.ID, ss.AccessHash, ss.IsEmoji, remoteMap[it.DocumentID]))
		emo := it.Emoticon
		if emo == "" {
			emo = "😀"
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
		Set:       stickerSetRowToTLState(ss, viewerID, installed, thumb),
		Packs:     packs,
		Documents: docs,
	}
}

func (r *Router) stickerSetRowToCoveredCtx(ctx context.Context, viewerID int64, row store.StickerSetRow) tl.StickerSetCoveredClass {
	ss, items, _ := r.store.GetStickerSetWithItems(ctx, row.ID, "")
	if ss == nil {
		cp := row
		ss = &cp
	}
	remoteMap, _ := r.store.ListRemoteStickerFilesBySet(ctx, ss.ID)
	installed, _ := r.store.IsStickerSetInstalled(ctx, viewerID, ss.ID)
	thumb := thumbInfoFromRemoteMap(items, remoteMap)

	limit := len(items)
	if limit > 5 {
		limit = 5
	}
	covers := make([]tl.DocumentClass, 0, limit)
	for i := 0; i < limit; i++ {
		it := items[i]
		covers = append(covers, r.stickerItemDocTLWithMeta(ctx, it.DocumentID, it.Emoticon, ss.ID, ss.AccessHash, ss.IsEmoji, remoteMap[it.DocumentID]))
	}
	return &tl.StickerSetMultiCovered{
		Set:    stickerSetRowToTLState(ss, viewerID, installed, thumb),
		Covers: covers,
	}
}

func hashInt64s(vals ...int64) int64 {
	h := fnv.New64a()
	var buf [8]byte
	for _, v := range vals {
		binary.BigEndian.PutUint64(buf[:], uint64(v))
		_, _ = h.Write(buf[:])
	}
	out := int64(h.Sum64() & 0x7fffffffffffffff)
	if out == 0 {
		return 1
	}
	return out
}

func (r *Router) messagesGetStickerSetBridged(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetStickerSetRequest)
	setID, shortName := inputStickerSetID(in.Stickerset)
	if setID == 0 && strings.TrimSpace(shortName) == "" {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	ss, items, err := r.resolveStickerSetWithBridge(ctx, uid, in.Stickerset)
	if err != nil || ss == nil {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	ssCopy := *ss
	if isSystemStickerSetShortName(shortName) {
		ssCopy.ShortName = strings.TrimSpace(shortName)
	}
	return r.buildMessagesStickerSetTLBridged(ctx, uid, &ssCopy, items), nil
}

func (r *Router) messagesInstallStickerSetBridged(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesInstallStickerSetRequest)
	ss, items, err := r.resolveStickerSetWithBridge(ctx, uid, in.Stickerset)
	if err != nil || ss == nil {
		return nil, &session.RPCError{Code: 400, Message: "STICKERSET_INVALID"}
	}
	if err := r.store.InstallStickerSet(ctx, uid, ss.ID, tl.IsTrue(in.Archived)); err != nil {
		return nil, &session.RPCError{Code: 500, Message: "STICKERSET_INSTALL_FAILED"}
	}
	mss := r.buildMessagesStickerSetTLBridged(ctx, uid, ss, items)
	if r.bus != nil {
		r.bus.PublishToUser(uid, 0, &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateNewStickerSet{Stickerset: mss},
			},
			Date: int32(time.Now().Unix()),
		})
	}
	return &tl.MessagesStickerSetInstallResultSuccess{}, nil
}

func (r *Router) messagesGetAllStickersBridged(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	_, _, _ = r.store.EnsureDefaultStickerSet(ctx, uid)
	rows, err := r.store.ListInstalledStickerSets(ctx, uid, false)
	if err != nil {
		return &tl.MessagesAllStickers{Hash: 1}, nil
	}
	out := make([]tl.StickerSetClass, 0, len(rows))
	var ids []int64
	for i := range rows {
		cp := rows[i]
		if cp.IsEmoji {
			continue
		}
		out = append(out, stickerSetRowToTLState(&cp, uid, true, stickerThumbInfo{}))
		ids = append(ids, cp.ID)
	}
	return &tl.MessagesAllStickers{
		Hash: hashInt64s(ids...),
		Sets: out,
	}, nil
}

func (r *Router) messagesGetEmojiStickersBridged(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, err := r.store.ListInstalledEmojiStickerSets(ctx, uid)
	if err != nil {
		return &tl.MessagesAllStickers{Hash: 1}, nil
	}
	out := make([]tl.StickerSetClass, 0, len(rows))
	var ids []int64
	for i := range rows {
		cp := rows[i]
		out = append(out, stickerSetRowToTLState(&cp, uid, true, stickerThumbInfo{}))
		ids = append(ids, cp.ID)
	}
	return &tl.MessagesAllStickers{
		Hash: hashInt64s(ids...),
		Sets: out,
	}, nil
}

func isLikelyStickerShortName(q string) bool {
	if len(q) < 2 || len(q) > 64 {
		return false
	}
	c0 := q[0]
	if !((c0 >= 'a' && c0 <= 'z') || (c0 >= 'A' && c0 <= 'Z')) {
		return false
	}
	for i := 1; i < len(q); i++ {
		c := q[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

func (r *Router) collectMergedStickerSets(ctx context.Context, query string, isEmoji bool, limit int) []store.StickerSetRow {
	seen := make(map[int64]bool)
	var sets []store.StickerSetRow

	if local, err := r.store.SearchStickerSetsFiltered(ctx, query, isEmoji, limit); err == nil {
		for _, s := range local {
			if !seen[s.ID] {
				seen[s.ID] = true
				sets = append(sets, s)
			}
		}
	}
	if r.bridge != nil && r.bridge.Enabled() {
		if remoteSets, err := r.bridge.SearchSets(ctx, query, isEmoji, limit); err == nil {
			for i := range remoteSets {
				ss, _, sErr := r.syncRemoteStickerSet(ctx, &remoteSets[i])
				if sErr == nil && ss != nil && !seen[ss.ID] {
					seen[ss.ID] = true
					sets = append(sets, *ss)
				}
			}
		}
		if q := strings.TrimSpace(query); isLikelyStickerShortName(q) {
			hasExact := false
			for _, s := range sets {
				if strings.EqualFold(s.ShortName, q) {
					hasExact = true
					break
				}
			}
			if !hasExact {
				if rs, bErr := r.bridge.GetSetByName(ctx, q); bErr == nil && rs != nil && rs.IsEmoji == isEmoji {
					if ss, _, sErr := r.syncRemoteStickerSet(ctx, rs); sErr == nil && ss != nil && !seen[ss.ID] {
						seen[ss.ID] = true
						sets = append([]store.StickerSetRow{*ss}, sets...)
					}
				}
			}
		}
	}
	if len(sets) > limit && limit > 0 {
		sets = sets[:limit]
	}
	return sets
}

func (r *Router) messagesSearchStickerSetsBridged(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	var q string
	var isEmoji bool
	switch in := req.(type) {
	case *tl.MessagesSearchStickerSetsRequest:
		q = strings.TrimSpace(in.Q)
	case *tl.MessagesSearchEmojiStickerSetsRequest:
		q = strings.TrimSpace(in.Q)
		isEmoji = true
	}

	sets := r.collectMergedStickerSets(ctx, q, isEmoji, 15)
	covered := make([]tl.StickerSetCoveredClass, 0, len(sets))
	ids := make([]int64, 0, len(sets))
	for _, s := range sets {
		covered = append(covered, r.stickerSetRowToCoveredCtx(ctx, uid, s))
		ids = append(ids, s.ID)
	}
	return &tl.MessagesFoundStickerSets{
		Hash: hashInt64s(ids...),
		Sets: covered,
	}, nil
}

func (r *Router) featuredStickersResponse(ctx context.Context, uid int64, isEmoji bool) tl.Object {
	if !isEmoji {
		_, _, _ = r.store.EnsureDefaultStickerSet(ctx, uid)
	}
	sets := r.collectMergedStickerSets(ctx, "", isEmoji, 15)
	covered := make([]tl.StickerSetCoveredClass, 0, len(sets))
	ids := make([]int64, 0, len(sets))
	for _, s := range sets {
		covered = append(covered, r.stickerSetRowToCoveredCtx(ctx, uid, s))
		ids = append(ids, s.ID)
	}
	return &tl.MessagesFeaturedStickers{
		Hash:  hashInt64s(ids...),
		Count: int32(len(covered)),
		Sets:  covered,
	}
}

func (r *Router) messagesGetFeaturedStickersBridged(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	return r.featuredStickersResponse(ctx, uid, false), nil
}

func (r *Router) messagesGetOldFeaturedStickersBridged(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	return r.featuredStickersResponse(ctx, uid, false), nil
}

func (r *Router) messagesGetFeaturedEmojiStickersBridged(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	return r.featuredStickersResponse(ctx, uid, true), nil
}

func (r *Router) searchMatchingStickerDocs(ctx context.Context, query, emoticon string, isEmoji bool, limit int) ([]tl.DocumentClass, []int64) {
	if limit <= 0 || limit > 80 {
		limit = 40
	}
	seenDoc := make(map[int64]bool)
	var docs []tl.DocumentClass
	var docIDs []int64

	if emoticon != "" || query == "" {
		if items, err := r.store.SearchStickersByEmoji(ctx, emoticon); err == nil {
			ids := make([]int64, 0, len(items))
			for _, it := range items {
				ids = append(ids, it.DocumentID)
			}
			remoteMap, _ := r.store.ListRemoteStickerFilesByIDs(ctx, ids)
			for _, it := range items {
				rm := remoteMap[it.DocumentID]
				if isEmoji && (rm == nil || !rm.IsEmoji) {
					continue
				}
				if seenDoc[it.DocumentID] {
					continue
				}
				seenDoc[it.DocumentID] = true
				docs = append(docs, r.stickerItemDocTLWithMeta(ctx, it.DocumentID, it.Emoticon, it.SetID, stickers.StableAccessHash(it.SetID), isEmoji, rm))
				docIDs = append(docIDs, it.DocumentID)
				if len(docs) >= limit {
					return docs, docIDs
				}
			}
		}
	}

	searchQ := strings.TrimSpace(query)
	if searchQ == "" {
		searchQ = strings.TrimSpace(emoticon)
	}
	if r.bridge != nil && r.bridge.Enabled() {
		if remoteSets, err := r.bridge.SearchSets(ctx, searchQ, isEmoji, 6); err == nil {
			for i := range remoteSets {
				ss, items, sErr := r.syncRemoteStickerSet(ctx, &remoteSets[i])
				if sErr != nil || ss == nil {
					continue
				}
				remoteMap, _ := r.store.ListRemoteStickerFilesBySet(ctx, ss.ID)
				for _, it := range items {
					if emoticon != "" && it.Emoticon != emoticon {
						continue
					}
					if seenDoc[it.DocumentID] {
						continue
					}
					seenDoc[it.DocumentID] = true
					docs = append(docs, r.stickerItemDocTLWithMeta(ctx, it.DocumentID, it.Emoticon, ss.ID, ss.AccessHash, ss.IsEmoji, remoteMap[it.DocumentID]))
					docIDs = append(docIDs, it.DocumentID)
					if len(docs) >= limit {
						return docs, docIDs
					}
				}
				// If exact emoticon matched nothing in a matching pack, still include first few stickers from pack.
				if emoticon != "" && len(docs) == 0 {
					for _, it := range items {
						if seenDoc[it.DocumentID] {
							continue
						}
						seenDoc[it.DocumentID] = true
						docs = append(docs, r.stickerItemDocTLWithMeta(ctx, it.DocumentID, it.Emoticon, ss.ID, ss.AccessHash, ss.IsEmoji, remoteMap[it.DocumentID]))
						docIDs = append(docIDs, it.DocumentID)
						if len(docs) >= limit {
							return docs, docIDs
						}
					}
				}
			}
		}
	}
	return docs, docIDs
}

func (r *Router) messagesGetStickersBridged(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetStickersRequest)
	docs, ids := r.searchMatchingStickerDocs(ctx, "", strings.TrimSpace(in.Emoticon), false, 30)
	return &tl.MessagesStickers{
		Hash:     hashInt64s(ids...),
		Stickers: docs,
	}, nil
}

func (r *Router) messagesSearchStickersBridged(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSearchStickersRequest)
	lim := int(in.Limit)
	if lim <= 0 || lim > 50 {
		lim = 30
	}
	off := int(in.Offset)
	if off < 0 {
		off = 0
	}
	allDocs, allIDs := r.searchMatchingStickerDocs(ctx, in.Q, in.Emoticon, in.Emojis, off+lim+1)
	if off >= len(allDocs) {
		return &tl.MessagesFoundStickers{Hash: 1}, nil
	}
	end := off + lim
	var nextOff *int32
	if end < len(allDocs) {
		no := int32(end)
		nextOff = &no
	} else {
		end = len(allDocs)
	}
	return &tl.MessagesFoundStickers{
		NextOffset: nextOff,
		Hash:       hashInt64s(allIDs[off:end]...),
		Stickers:   allDocs[off:end],
	}, nil
}

func (r *Router) messagesSearchCustomEmojiBridged(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSearchCustomEmojiRequest)
	seen := make(map[int64]bool)
	var docIDs []int64

	if local, err := r.store.SearchCustomEmojiItems(ctx, in.Emoticon, 40); err == nil {
		for _, item := range local {
			if !seen[item.DocID] {
				seen[item.DocID] = true
				docIDs = append(docIDs, item.DocID)
			}
		}
	}
	_, bridgeIDs := r.searchMatchingStickerDocs(ctx, in.Emoticon, in.Emoticon, true, 40)
	for _, id := range bridgeIDs {
		if !seen[id] {
			seen[id] = true
			docIDs = append(docIDs, id)
		}
	}
	return &tl.EmojiList{
		Hash:       hashInt64s(docIDs...),
		DocumentId: docIDs,
	}, nil
}

func (r *Router) messagesGetCustomEmojiDocumentsBridged(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetCustomEmojiDocumentsRequest)
	remoteMap, _ := r.store.ListRemoteStickerFilesByIDs(ctx, in.DocumentId)
	docs := make([]tl.DocumentClass, 0, len(in.DocumentId))
	for _, docID := range in.DocumentId {
		if rm := remoteMap[docID]; rm != nil {
			docs = append(docs, r.stickerItemDocTLWithMeta(ctx, docID, rm.Emoticon, rm.SetID, stickers.StableAccessHash(rm.SetID), true, rm))
			continue
		}
		if fRow, err := r.store.GetFileByID(ctx, docID); err == nil && fRow != nil {
			docs = append(docs, fileRowToDocument(fRow))
			continue
		}
		docs = append(docs, r.stickerItemDocTLWithMeta(ctx, docID, "😀", store.Default3DStickerSetID, store.Default3DStickerSetID^0x51a7c3, true, nil))
	}
	return &tl.VectorObject[tl.DocumentClass]{Items: docs}, nil
}

func sliceUploadRange(data []byte, offset int64, rawLimit int32, mime string) *tl.UploadFile {
	if offset < 0 {
		offset = 0
	}
	limit := int64(rawLimit)
	if limit <= 0 || limit > 1024*1024 {
		limit = 512 * 1024
	}
	var chunk []byte
	if offset < int64(len(data)) {
		end := offset + limit
		if end > int64(len(data)) {
			end = int64(len(data))
		}
		chunk = data[offset:end]
	} else {
		chunk = []byte{}
	}
	return &tl.UploadFile{
		Type:  mimeToStorageFileType(mime),
		Mtime: 1700000000,
		Bytes: chunk,
	}
}

func (r *Router) uploadGetRemoteSticker(ctx context.Context, loc *tl.InputDocumentFileLocation, offset int64, limit int32) (tl.Object, error) {
	if loc == nil || loc.Id == 0 {
		return nil, &session.RPCError{Code: 400, Message: "FILE_REFERENCE_EXPIRED"}
	}
	rsf, err := r.store.GetRemoteStickerFile(ctx, loc.Id)
	if err != nil || rsf == nil {
		return nil, &session.RPCError{Code: 400, Message: "FILE_REFERENCE_EXPIRED"}
	}

	if strings.TrimSpace(loc.ThumbSize) != "" && rsf.ThumbFileID != "" {
		if cached, ok := r.thumbs.get(rsf.ThumbFileID); ok {
			return sliceUploadRange(cached.data, offset, limit, cached.mime), nil
		}
		if r.bridge != nil && r.bridge.Enabled() {
			data, mime, dlErr := r.bridge.DownloadFile(ctx, rsf.ThumbFileID, "static")
			if dlErr == nil && len(data) > 0 {
				r.thumbs.set(rsf.ThumbFileID, data, mime)
				return sliceUploadRange(data, offset, limit, mime), nil
			}
			log.Printf("[STICKER BRIDGE] thumb download failed doc=%d file_id=%q err=%v", rsf.DocID, rsf.ThumbFileID, dlErr)
		}
		if rsf.IsAnimated || rsf.IsVideo || rsf.RemoteFileID == "" {
			return nil, &session.RPCError{Code: 400, Message: "FILE_REFERENCE_EXPIRED"}
		}
	}

	if rsf.CachedBlobKey != "" && r.blob != nil {
		effLim := int64(limit)
		if effLim <= 0 || effLim > 1024*1024 {
			effLim = 512 * 1024
		}
		if data, readErr := r.blob.ReadRange(ctx, rsf.CachedBlobKey, offset, effLim); readErr == nil {
			return &tl.UploadFile{
				Type:  mimeToStorageFileType(rsf.MimeType),
				Mtime: 1700000000,
				Bytes: data,
			}, nil
		}
	}

	if r.bridge == nil || !r.bridge.Enabled() || rsf.RemoteFileID == "" {
		return nil, &session.RPCError{Code: 400, Message: "FILE_REFERENCE_EXPIRED"}
	}

	data, mime, dlErr := r.bridge.DownloadFile(ctx, rsf.RemoteFileID, formatFromRemoteMeta(rsf))
	if dlErr != nil || len(data) == 0 {
		log.Printf("[STICKER BRIDGE] sticker download failed doc=%d file_id=%q err=%v", rsf.DocID, rsf.RemoteFileID, dlErr)
		return nil, &session.RPCError{Code: 400, Message: "FILE_REFERENCE_EXPIRED"}
	}
	if r.blob != nil {
		if blobKey, sz, putErr := r.blob.Put(ctx, bytes.NewReader(data)); putErr == nil && blobKey != "" {
			_ = r.store.MarkRemoteStickerCached(ctx, rsf.DocID, blobKey, sz)
		}
	}
	return sliceUploadRange(data, offset, limit, mime), nil
}

func (r *Router) uploadGetStickerSetThumb(ctx context.Context, iss tl.InputStickerSetClass, offset int64, limit int32) (tl.Object, error) {
	ss, items, err := r.resolveStickerSetWithBridge(ctx, 0, iss)
	if err == nil && ss != nil && len(items) > 0 && r.bridge != nil && r.bridge.Enabled() {
		remoteMap, _ := r.store.ListRemoteStickerFilesBySet(ctx, ss.ID)
		for _, it := range items {
			rsf := remoteMap[it.DocumentID]
			if rsf == nil {
				continue
			}
			fileID := rsf.ThumbFileID
			format := "static"
			if fileID == "" && !rsf.IsAnimated && !rsf.IsVideo {
				fileID = rsf.RemoteFileID
			}
			if fileID == "" {
				continue
			}
			if cached, ok := r.thumbs.get(fileID); ok {
				return sliceUploadRange(cached.data, offset, limit, cached.mime), nil
			}
			if data, mime, dlErr := r.bridge.DownloadFile(ctx, fileID, format); dlErr == nil && len(data) > 0 {
				r.thumbs.set(fileID, data, mime)
				return sliceUploadRange(data, offset, limit, mime), nil
			}
		}
	}
	return sliceUploadRange(starGiftStickerBytes(9005009), offset, limit, "image/webp"), nil
}
