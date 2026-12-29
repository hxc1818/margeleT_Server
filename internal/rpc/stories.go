package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerStories() {
	r.register(&tl.StoriesCanSendStoryRequest{}, r.storiesCanSendStory)
	r.register(&tl.StoriesSendStoryRequest{}, r.storiesSendStory)
	r.register(&tl.StoriesEditStoryRequest{}, r.storiesEditStory)
	r.register(&tl.StoriesDeleteStoriesRequest{}, r.storiesDeleteStories)
	r.register(&tl.StoriesTogglePinnedRequest{}, r.storiesTogglePinned)
	r.register(&tl.StoriesGetAllStoriesRequest{}, r.storiesGetAllStories)
	r.register(&tl.StoriesGetPinnedStoriesRequest{}, r.storiesGetPinnedStories)
	r.register(&tl.StoriesGetStoriesArchiveRequest{}, r.storiesGetStoriesArchive)
	r.register(&tl.StoriesGetStoriesByIDRequest{}, r.storiesGetStoriesByID)
	r.register(&tl.StoriesToggleAllStoriesHiddenRequest{}, r.storiesToggleAllStoriesHidden)
	r.register(&tl.StoriesReadStoriesRequest{}, r.storiesReadStories)
	r.register(&tl.StoriesIncrementStoryViewsRequest{}, r.storiesIncrementStoryViews)
	r.register(&tl.StoriesGetStoryViewsListRequest{}, r.storiesGetStoryViewsList)
	r.register(&tl.StoriesGetStoriesViewsRequest{}, r.storiesGetStoriesViews)
	r.register(&tl.StoriesExportStoryLinkRequest{}, r.storiesExportStoryLink)
	r.register(&tl.StoriesReportRequest{}, r.storiesReport)
	r.register(&tl.StoriesActivateStealthModeRequest{}, r.storiesActivateStealthMode)
	r.register(&tl.StoriesSendReactionRequest{}, r.storiesSendReaction)
	r.register(&tl.StoriesGetPeerStoriesRequest{}, r.storiesGetPeerStories)
	r.register(&tl.StoriesGetAllReadPeerStoriesRequest{}, r.storiesGetAllReadPeerStories)
	r.register(&tl.StoriesGetPeerMaxIDsRequest{}, r.storiesGetPeerMaxIDs)
	r.register(&tl.StoriesGetChatsToSendRequest{}, r.storiesGetChatsToSend)
	r.register(&tl.StoriesTogglePeerStoriesHiddenRequest{}, r.storiesTogglePeerStoriesHidden)
	r.register(&tl.StoriesGetStoryReactionsListRequest{}, r.storiesGetStoryReactionsList)
	r.register(&tl.StoriesTogglePinnedToTopRequest{}, r.storiesTogglePinnedToTop)
	r.register(&tl.StoriesSearchPostsRequest{}, r.storiesSearchPosts)
	r.register(&tl.StoriesCreateAlbumRequest{}, r.storiesCreateAlbum)
	r.register(&tl.StoriesUpdateAlbumRequest{}, r.storiesUpdateAlbum)
	r.register(&tl.StoriesReorderAlbumsRequest{}, r.storiesReorderAlbums)
	r.register(&tl.StoriesDeleteAlbumRequest{}, r.storiesDeleteAlbum)
	r.register(&tl.StoriesGetAlbumsRequest{}, r.storiesGetAlbums)
	r.register(&tl.StoriesGetAlbumStoriesRequest{}, r.storiesGetAlbumStories)
	r.register(&tl.StoriesStartLiveRequest{}, r.storiesStartLive)
}

func (r *Router) storiesBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) storiesEmptyUpdates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func storyRowToTL(s store.StoryRow, viewerID int64) tl.StoryItemClass {
	var media tl.MessageMediaClass = &tl.MessageMediaEmpty{}
	var meta storedMediaMeta
	if err := json.Unmarshal(s.MediaJSON, &meta); err == nil && meta.FileID != 0 {
		media = &tl.MessageMediaPhoto{
			Photo: &tl.Photo{
				Id: meta.FileID, AccessHash: meta.AccessHash, FileReference: meta.FileRef,
				Date: meta.Date, DcId: meta.DCID,
				Sizes: []tl.PhotoSizeClass{&tl.PhotoSize{Type: "x", W: 720, H: 1280, Size: int32(meta.Size)}},
			},
		}
	}
	var capPtr *string
	if s.Caption != "" {
		capPtr = tl.Ptr(s.Caption)
	}
	return &tl.StoryItem{
		Pinned:     s.Pinned,
		Public:     true,
		Out:        s.FromID == viewerID,
		Id:         s.StoryID,
		Date:       int32(s.Date.Unix()),
		FromId:     &tl.PeerUser{UserId: s.FromID},
		ExpireDate: int32(s.ExpireDate.Unix()),
		Caption:    capPtr,
		Media:      media,
		Views:      &tl.StoryViews{HasViewers: true, ViewsCount: s.ViewsCount},
	}
}

func (r *Router) storiesCanSendStory(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.StoriesCanSendStoryCount{CountRemains: 100}, nil
}

func (r *Router) storiesSendStory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesSendStoryRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		pt, pid = store.PeerTypeUser, uid
	}
	caption := ""
	if in.Caption != nil {
		caption = *in.Caption
	}
	var period int32 = 86400
	if in.Period != nil && *in.Period > 0 {
		period = *in.Period
	}
	var mediaBytes []byte
	if imp, ok := in.Media.(*tl.InputMediaUploadedPhoto); ok {
		if fRow, err := r.assembleInputFile(ctx, sc.AuthKeyID, uid, imp.File, "photo", "image/jpeg"); err == nil {
			mediaBytes, _ = json.Marshal(storedMediaMeta{
				FileID: fRow.ID, AccessHash: fRow.AccessHash, FileRef: fRow.FileReference,
				Size: fRow.Size, DCID: fRow.DCID, Date: int32(fRow.CreatedAt.Unix()),
			})
		}
	}
	st, err := r.store.CreateStory(ctx, pt, pid, uid, caption, mediaBytes, in.Pinned, period)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "STORY_CREATE_FAILED"}
	}
	item := storyRowToTL(*st, uid)
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.Updates{
		Updates: []tl.UpdateClass{&tl.UpdateStory{Peer: peerToTL(pt, pid), Story: item}},
		Users:   []tl.UserClass{r.userToTL(ctx, u, uid)},
		Date:    int32(time.Now().Unix()),
	}, nil
}

func (r *Router) storiesEditStory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesEditStoryRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	rows, _ := r.store.ListStories(ctx, pt, pid, true)
	var updates []tl.UpdateClass
	for _, s := range rows {
		if s.StoryID == in.Id {
			updates = append(updates, &tl.UpdateStory{Peer: peerToTL(pt, pid), Story: storyRowToTL(s, uid)})
		}
	}
	return &tl.Updates{Updates: updates, Date: int32(time.Now().Unix())}, nil
}

func (r *Router) storiesDeleteStories(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesDeleteStoriesRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	_ = r.store.DeleteStories(ctx, pt, pid, in.Id)
	return &tl.VectorInt32{Items: in.Id}, nil
}

func (r *Router) storiesTogglePinned(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesTogglePinnedRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	pinned := tl.IsTrue(in.Pinned)
	_ = r.store.SetStoryPinned(ctx, pt, pid, in.Id, pinned)
	return &tl.VectorInt32{Items: in.Id}, nil
}

func (r *Router) storiesTogglePinnedToTop(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesTogglePinnedToTopRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	_ = r.store.SetStoryPinnedToTop(ctx, pt, pid, in.Id, true)
	return tl.FromBool(true), nil
}

func (r *Router) storiesToggleAllStoriesHidden(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesToggleAllStoriesHiddenRequest)
	_ = r.store.SetKV(ctx, uid, "account", "stories_hidden_all", tl.IsTrue(in.Hidden))
	return tl.FromBool(true), nil
}

func (r *Router) storiesTogglePeerStoriesHidden(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesTogglePeerStoriesHiddenRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	if pt == store.PeerTypeUser {
		_ = r.store.SetStoryPeerHidden(ctx, uid, pid, tl.IsTrue(in.Hidden))
	}
	return tl.FromBool(true), nil
}

func (r *Router) getUserStealthMode(ctx context.Context, uid int64) *tl.StoriesStealthMode {
	var saved struct {
		ActiveUntil   int32 `json:"active_until"`
		CooldownUntil int32 `json:"cooldown_until"`
	}
	sm := &tl.StoriesStealthMode{}
	if ok, _ := r.store.GetKV(ctx, uid, "account", "stories_stealth", &saved); ok {
		now := int32(time.Now().Unix())
		if saved.ActiveUntil > now {
			v := saved.ActiveUntil
			sm.ActiveUntilDate = &v
		}
		if saved.CooldownUntil > now {
			v := saved.CooldownUntil
			sm.CooldownUntilDate = &v
		}
	}
	return sm
}

func (r *Router) storiesGetAllStories(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListStories(ctx, store.PeerTypeUser, uid, false)
	items := make([]tl.StoryItemClass, 0, len(rows))
	for _, s := range rows {
		items = append(items, storyRowToTL(s, uid))
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	var peers []tl.PeerStoriesClass
	if len(items) > 0 {
		peers = append(peers, &tl.PeerStories{
			Peer:    &tl.PeerUser{UserId: uid},
			Stories: items,
		})
	}
	var hiddenAll bool
	_, _ = r.store.GetKV(ctx, uid, "account", "stories_hidden_all", &hiddenAll)
	return &tl.StoriesAllStories{
		HasMore:     false,
		Count:       int32(len(peers)),
		State:       fmt.Sprintf("%d", time.Now().Unix()),
		PeerStories: peers,
		Users:       []tl.UserClass{r.userToTL(ctx, u, uid)},
		StealthMode: r.getUserStealthMode(ctx, uid),
	}, nil
}

func (r *Router) storiesGetPinnedStories(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesGetPinnedStoriesRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListStories(ctx, pt, pid, true)
	var items []tl.StoryItemClass
	for _, s := range rows {
		if s.Pinned {
			items = append(items, storyRowToTL(s, uid))
		}
	}
	return &tl.StoriesStories{Count: int32(len(items)), Stories: items}, nil
}

func (r *Router) storiesGetStoriesArchive(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesGetStoriesArchiveRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListStories(ctx, pt, pid, true)
	items := make([]tl.StoryItemClass, 0, len(rows))
	for _, s := range rows {
		items = append(items, storyRowToTL(s, uid))
	}
	return &tl.StoriesStories{Count: int32(len(items)), Stories: items}, nil
}

func (r *Router) storiesGetStoriesByID(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesGetStoriesByIDRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	wanted := make(map[int32]bool, len(in.Id))
	for _, id := range in.Id {
		wanted[id] = true
	}
	rows, _ := r.store.ListStories(ctx, pt, pid, true)
	var items []tl.StoryItemClass
	for _, s := range rows {
		if wanted[s.StoryID] {
			items = append(items, storyRowToTL(s, uid))
		}
	}
	return &tl.StoriesStories{Count: int32(len(items)), Stories: items}, nil
}

func reactionClassToString(rx tl.ReactionClass) string {
	switch v := rx.(type) {
	case *tl.ReactionEmoji:
		return v.Emoticon
	case *tl.ReactionCustomEmoji:
		return fmt.Sprintf("custom:%d", v.DocumentId)
	default:
		return ""
	}
}

func stringToReactionClass(s string) tl.ReactionClass {
	if s == "" {
		return nil
	}
	if strings.HasPrefix(s, "custom:") {
		if id, err := strconv.ParseInt(strings.TrimPrefix(s, "custom:"), 10, 64); err == nil {
			return &tl.ReactionCustomEmoji{DocumentId: id}
		}
	}
	return &tl.ReactionEmoji{Emoticon: s}
}

func (r *Router) storiesReadStories(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesReadStoriesRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	readIDs, _ := r.store.MarkStoriesRead(ctx, uid, pt, pid, in.MaxId)
	if len(readIDs) == 0 && in.MaxId > 0 {
		readIDs = []int32{in.MaxId}
	}
	if r.bus != nil {
		r.bus.PublishToUser(uid, sc.AuthKeyID, &tl.Updates{
			Updates: []tl.UpdateClass{&tl.UpdateReadStories{Peer: peerToTL(pt, pid), MaxId: in.MaxId}},
			Date:    int32(time.Now().Unix()),
		})
	}
	return &tl.VectorInt32{Items: readIDs}, nil
}

func (r *Router) storiesIncrementStoryViews(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesIncrementStoryViewsRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	_ = r.store.IncrementStoryViews(ctx, pt, pid, in.Id)
	return tl.FromBool(true), nil
}

func (r *Router) storiesGetStoryViewsList(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesGetStoryViewsListRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListStoryViews(ctx, pt, pid, in.Id, false)
	views := make([]tl.StoryViewClass, 0, len(rows))
	users := make([]tl.UserClass, 0, len(rows))
	seenUsers := map[int64]bool{}
	var rxCount int32
	q := ""
	if in.Q != nil {
		q = strings.ToLower(strings.TrimSpace(*in.Q))
	}
	for _, v := range rows {
		u, _ := r.store.GetUserByID(ctx, v.ViewerID)
		if q != "" && u != nil {
			un := ""
			if u.Username != nil {
				un = *u.Username
			}
			full := strings.ToLower(u.FirstName + " " + u.LastName + " " + un)
			if !strings.Contains(full, q) {
				continue
			}
		}
		if v.Reaction != "" {
			rxCount++
		}
		blocked, _ := r.store.IsBlocked(ctx, uid, v.ViewerID)
		hidden, _ := r.store.IsStoryPeerHidden(ctx, uid, v.ViewerID)
		views = append(views, &tl.StoryView{
			Blocked:              blocked,
			BlockedMyStoriesFrom: hidden,
			UserId:               v.ViewerID,
			Date:                 int32(v.ViewedAt.Unix()),
			Reaction:             stringToReactionClass(v.Reaction),
		})
		if u != nil && !seenUsers[u.ID] {
			seenUsers[u.ID] = true
			users = append(users, r.userToTL(ctx, u, uid))
		}
	}
	return &tl.StoriesStoryViewsList{
		Count:          int32(len(views)),
		ViewsCount:     int32(len(views)),
		ReactionsCount: rxCount,
		Views:          views,
		Users:          users,
	}, nil
}

func (r *Router) storiesGetStoriesViews(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesGetStoriesViewsRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	rows, _ := r.store.ListStories(ctx, pt, pid, true)
	views := make([]tl.StoryViewsClass, 0, len(in.Id))
	byID := make(map[int32]int32, len(rows))
	for _, s := range rows {
		byID[s.StoryID] = s.ViewsCount
	}
	for _, id := range in.Id {
		views = append(views, &tl.StoryViews{HasViewers: true, ViewsCount: byID[id]})
	}
	return &tl.StoriesStoryViews{Views: views}, nil
}

func (r *Router) storiesExportStoryLink(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesExportStoryLinkRequest)
	return &tl.ExportedStoryLink{Link: fmt.Sprintf("https://t.me/s/%d/%d", uid, in.Id)}, nil
}

func (r *Router) storiesReport(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.ReportResultReported{}, nil
}

func (r *Router) storiesActivateStealthMode(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesActivateStealthModeRequest)
	now := int32(time.Now().Unix())
	activeUntil := now + 300
	if in.Future {
		activeUntil = now + 1500
	}
	cooldownUntil := now + 3600
	_ = r.store.SetKV(ctx, uid, "account", "stories_stealth", map[string]int32{
		"active_until":   activeUntil,
		"cooldown_until": cooldownUntil,
	})
	sm := &tl.StoriesStealthMode{
		ActiveUntilDate:   &activeUntil,
		CooldownUntilDate: &cooldownUntil,
	}
	upd := &tl.UpdateStoriesStealthMode{StealthMode: sm}
	if r.bus != nil {
		r.bus.PublishToUser(uid, sc.AuthKeyID, &tl.Updates{Updates: []tl.UpdateClass{upd}, Date: now})
	}
	return &tl.Updates{Updates: []tl.UpdateClass{upd}, Date: now}, nil
}

func (r *Router) storiesSendReaction(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesSendReactionRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rxStr := reactionClassToString(in.Reaction)
	_ = r.store.RecordStoryReaction(ctx, uid, pt, pid, in.StoryId, rxStr)
	upd := &tl.UpdateSentStoryReaction{
		Peer:     peerToTL(pt, pid),
		StoryId:  in.StoryId,
		Reaction: in.Reaction,
	}
	now := int32(time.Now().Unix())
	if r.bus != nil {
		r.bus.PublishToUser(uid, sc.AuthKeyID, &tl.Updates{Updates: []tl.UpdateClass{upd}, Date: now})
	}
	return &tl.Updates{Updates: []tl.UpdateClass{upd}, Date: now}, nil
}

func (r *Router) storiesGetAllReadPeerStories(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	peerIDs, _ := r.store.ListDialogUserPeerIDs(ctx, uid)
	hasSelf := false
	for _, id := range peerIDs {
		if id == uid {
			hasSelf = true
			break
		}
	}
	if !hasSelf {
		peerIDs = append(peerIDs, uid)
	}
	maxMap, _ := r.store.ListPeerStoryReadMaxIDs(ctx, uid, peerIDs)
	upds := make([]tl.UpdateClass, 0, len(maxMap))
	users := make([]tl.UserClass, 0, len(maxMap))
	for pid, maxID := range maxMap {
		if maxID <= 0 {
			continue
		}
		upds = append(upds, &tl.UpdateReadStories{Peer: &tl.PeerUser{UserId: pid}, MaxId: maxID})
		if u, err := r.store.GetUserByID(ctx, pid); err == nil && u != nil {
			users = append(users, r.userToTL(ctx, u, uid))
		}
	}
	return &tl.Updates{Updates: upds, Users: users, Date: int32(time.Now().Unix())}, nil
}

func (r *Router) storiesGetPeerStories(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesGetPeerStoriesRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListStories(ctx, pt, pid, false)
	items := make([]tl.StoryItemClass, 0, len(rows))
	for _, s := range rows {
		items = append(items, storyRowToTL(s, uid))
	}
	return &tl.StoriesPeerStories{
		Stories: &tl.PeerStories{
			Peer:    peerToTL(pt, pid),
			Stories: items,
		},
	}, nil
}

func (r *Router) storiesGetPeerMaxIDs(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesGetPeerMaxIDsRequest)
	out := make([]tl.RecentStoryClass, len(in.Id))
	for i, ip := range in.Id {
		pt, pid, err := resolveInputPeer(sc, ip)
		if err != nil {
			out[i] = &tl.RecentStory{}
			continue
		}
		maxID, _ := r.store.GetPeerMaxStoryID(ctx, pt, pid)
		if maxID > 0 {
			m := maxID
			out[i] = &tl.RecentStory{MaxId: &m}
		} else {
			out[i] = &tl.RecentStory{}
		}
	}
	return &tl.VectorObject[tl.RecentStoryClass]{Items: out}, nil
}

func (r *Router) storiesGetChatsToSend(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListChannelsByCreator(ctx, uid)
	chats := make([]tl.ChatClass, 0, len(rows))
	for _, c := range rows {
		chats = append(chats, r.channelToTL(c, 1, true))
	}
	return &tl.MessagesChats{Chats: chats}, nil
}

func (r *Router) storiesGetStoryReactionsList(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesGetStoryReactionsListRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListStoryViews(ctx, pt, pid, in.Id, true)
	filterRx := reactionClassToString(in.Reaction)
	reactions := make([]tl.StoryReactionClass, 0, len(rows))
	users := make([]tl.UserClass, 0, len(rows))
	seen := map[int64]bool{}
	for _, v := range rows {
		if filterRx != "" && v.Reaction != filterRx {
			continue
		}
		rx := stringToReactionClass(v.Reaction)
		if rx == nil {
			continue
		}
		reactions = append(reactions, &tl.StoryReaction{
			PeerId:   &tl.PeerUser{UserId: v.ViewerID},
			Date:     int32(v.ViewedAt.Unix()),
			Reaction: rx,
		})
		if !seen[v.ViewerID] {
			seen[v.ViewerID] = true
			if u, err := r.store.GetUserByID(ctx, v.ViewerID); err == nil && u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		}
	}
	return &tl.StoriesStoryReactionsList{
		Count:     int32(len(reactions)),
		Reactions: reactions,
		Users:     users,
	}, nil
}

func (r *Router) storiesSearchPosts(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesSearchPostsRequest)
	q := ""
	if in.Hashtag != nil {
		q = *in.Hashtag
	}
	rows, _ := r.store.SearchPublicStories(ctx, q, int(in.Limit))
	var filterPT int16
	var filterPID int64
	if in.Peer != nil {
		filterPT, filterPID, _ = resolveInputPeer(sc, in.Peer)
	}
	found := make([]tl.FoundStoryClass, 0, len(rows))
	uSet := map[int64]bool{}
	cSet := map[int64]bool{}
	var users []tl.UserClass
	var chats []tl.ChatClass
	for _, s := range rows {
		if filterPID != 0 && (s.PeerType != filterPT || s.PeerID != filterPID) {
			continue
		}
		found = append(found, &tl.FoundStory{
			Peer:  peerToTL(s.PeerType, s.PeerID),
			Story: storyRowToTL(s, uid),
		})
		if s.PeerType == store.PeerTypeUser && !uSet[s.PeerID] {
			uSet[s.PeerID] = true
			if u, err := r.store.GetUserByID(ctx, s.PeerID); err == nil && u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		} else if s.PeerType == store.PeerTypeChannel && !cSet[s.PeerID] {
			cSet[s.PeerID] = true
			if ch, err := r.store.GetChannel(ctx, s.PeerID); err == nil && ch != nil {
				chats = append(chats, r.channelToTL(ch, 1, false))
			}
		}
	}
	return &tl.StoriesFoundStories{
		Count:   int32(len(found)),
		Stories: found,
		Chats:   chats,
		Users:   users,
	}, nil
}

func (r *Router) storiesCreateAlbum(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesCreateAlbumRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	row, err := r.store.CreateStoryAlbum(ctx, pt, pid, in.Title, in.Stories)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "ALBUM_CREATE_FAILED"}
	}
	return &tl.StoryAlbum{AlbumId: row.AlbumID, Title: row.Title}, nil
}

func (r *Router) storiesUpdateAlbum(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesUpdateAlbumRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	row, err := r.store.UpdateStoryAlbum(ctx, pt, pid, in.AlbumId, in.Title, in.DeleteStories, in.AddStories, in.Order)
	if err != nil {
		return nil, &session.RPCError{Code: 400, Message: "ALBUM_NOT_FOUND"}
	}
	return &tl.StoryAlbum{AlbumId: row.AlbumID, Title: row.Title}, nil
}

func (r *Router) storiesReorderAlbums(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesReorderAlbumsRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	_ = r.store.ReorderStoryAlbums(ctx, pt, pid, in.Order)
	return tl.FromBool(true), nil
}

func (r *Router) storiesDeleteAlbum(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesDeleteAlbumRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	_ = r.store.DeleteStoryAlbum(ctx, pt, pid, in.AlbumId)
	return tl.FromBool(true), nil
}

func (r *Router) storiesGetAlbums(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesGetAlbumsRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListStoryAlbums(ctx, pt, pid)
	albums := make([]tl.StoryAlbumClass, 0, len(rows))
	var hash int64 = 1
	for _, a := range rows {
		albums = append(albums, &tl.StoryAlbum{AlbumId: a.AlbumID, Title: a.Title})
		hash = hash*31 + int64(a.AlbumID)
	}
	return &tl.StoriesAlbums{Hash: hash, Albums: albums}, nil
}

func (r *Router) storiesGetAlbumStories(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesGetAlbumStoriesRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rows, total, _ := r.store.ListStoryAlbumStories(ctx, pt, pid, in.AlbumId, in.Offset, in.Limit)
	items := make([]tl.StoryItemClass, 0, len(rows))
	for _, s := range rows {
		items = append(items, storyRowToTL(s, uid))
	}
	return &tl.StoriesStories{Count: total, Stories: items}, nil
}

func (r *Router) storiesStartLive(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesStartLiveRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	caption := ""
	if in.Caption != nil {
		caption = *in.Caption
	}
	st, err := r.store.CreateStory(ctx, pt, pid, uid, caption, nil, in.Pinned, 86400)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "LIVE_STORY_FAILED"}
	}
	return &tl.Updates{
		Updates: []tl.UpdateClass{&tl.UpdateStory{Peer: peerToTL(pt, pid), Story: storyRowToTL(*st, uid)}},
		Date:    int32(time.Now().Unix()),
	}, nil
}
