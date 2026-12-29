package rpc

import (
	"context"
	"encoding/json"
	"fmt"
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
	r.register(&tl.StoriesToggleAllStoriesHiddenRequest{}, r.storiesBoolOK)
	r.register(&tl.StoriesReadStoriesRequest{}, r.storiesReadStories)
	r.register(&tl.StoriesIncrementStoryViewsRequest{}, r.storiesIncrementStoryViews)
	r.register(&tl.StoriesGetStoryViewsListRequest{}, r.storiesGetStoryViewsList)
	r.register(&tl.StoriesGetStoriesViewsRequest{}, r.storiesGetStoriesViews)
	r.register(&tl.StoriesExportStoryLinkRequest{}, r.storiesExportStoryLink)
	r.register(&tl.StoriesReportRequest{}, r.storiesReport)
	r.register(&tl.StoriesActivateStealthModeRequest{}, r.storiesActivateStealthMode)
	r.register(&tl.StoriesSendReactionRequest{}, r.storiesSendReaction)
	r.register(&tl.StoriesGetPeerStoriesRequest{}, r.storiesGetPeerStories)
	r.register(&tl.StoriesGetAllReadPeerStoriesRequest{}, r.storiesEmptyUpdates)
	r.register(&tl.StoriesGetPeerMaxIDsRequest{}, r.storiesGetPeerMaxIDs)
	r.register(&tl.StoriesGetChatsToSendRequest{}, r.storiesGetChatsToSend)
	r.register(&tl.StoriesTogglePeerStoriesHiddenRequest{}, r.storiesBoolOK)
	r.register(&tl.StoriesGetStoryReactionsListRequest{}, r.storiesGetStoryReactionsList)
	r.register(&tl.StoriesTogglePinnedToTopRequest{}, r.storiesBoolOK)
	r.register(&tl.StoriesSearchPostsRequest{}, r.storiesSearchPosts)
	r.register(&tl.StoriesCreateAlbumRequest{}, r.storiesCreateAlbum)
	r.register(&tl.StoriesUpdateAlbumRequest{}, r.storiesUpdateAlbum)
	r.register(&tl.StoriesReorderAlbumsRequest{}, r.storiesBoolOK)
	r.register(&tl.StoriesDeleteAlbumRequest{}, r.storiesBoolOK)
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

func (r *Router) storiesTogglePinned(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesTogglePinnedRequest)
	return &tl.VectorInt32{Items: in.Id}, nil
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
	return &tl.StoriesAllStories{
		Count:       int32(len(peers)),
		State:       fmt.Sprintf("%d", time.Now().Unix()),
		PeerStories: peers,
		Users:       []tl.UserClass{r.userToTL(ctx, u, uid)},
		StealthMode: &tl.StoriesStealthMode{},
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

func (r *Router) storiesReadStories(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesReadStoriesRequest)
	return &tl.VectorInt32{Items: []int32{in.MaxId}}, nil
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

func (r *Router) storiesGetStoryViewsList(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.StoriesStoryViewsList{}, nil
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

func (r *Router) storiesActivateStealthMode(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) storiesSendReaction(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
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

func (r *Router) storiesGetPeerMaxIDs(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesGetPeerMaxIDsRequest)
	out := make([]tl.RecentStoryClass, len(in.Id))
	for i := range in.Id {
		out[i] = &tl.RecentStory{}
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

func (r *Router) storiesGetStoryReactionsList(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.StoriesStoryReactionsList{}, nil
}

func (r *Router) storiesSearchPosts(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.StoriesFoundStories{}, nil
}

func (r *Router) storiesCreateAlbum(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesCreateAlbumRequest)
	return &tl.StoryAlbum{AlbumId: int32(time.Now().Unix() & 0xffff), Title: in.Title}, nil
}

func (r *Router) storiesUpdateAlbum(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StoriesUpdateAlbumRequest)
	title := "Album"
	if in.Title != nil {
		title = *in.Title
	}
	return &tl.StoryAlbum{AlbumId: in.AlbumId, Title: title}, nil
}

func (r *Router) storiesGetAlbums(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.StoriesAlbums{Hash: 1}, nil
}

func (r *Router) storiesGetAlbumStories(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.StoriesStories{}, nil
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
