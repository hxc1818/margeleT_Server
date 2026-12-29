package rpc

import (
	"context"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerFeed() {
	r.register(&tl.FeedGetFeedRequest{}, r.feedGetFeed)
	r.register(&tl.FeedReadFeedRequest{}, r.feedReadFeed)
	r.register(&tl.FeedGetForYouRequest{}, r.feedGetForYou)
	r.register(&tl.FeedGetInterestCategoriesRequest{}, r.feedGetInterestCategories)
	r.register(&tl.FeedSetInterestCategoriesRequest{}, r.feedSetInterestCategories)
	r.register(&tl.FeedLikePostRequest{}, r.feedLikePost)
	r.register(&tl.FeedDislikePostRequest{}, r.feedDislikePost)
	r.register(&tl.FeedGetSponsoredMessagesRequest{}, r.feedGetSponsoredMessages)
	r.register(&tl.FeedGetSettingsRequest{}, r.feedGetSettings)
	r.register(&tl.FeedSetSelectedTabRequest{}, r.feedSetSelectedTab)
	r.register(&tl.FeedSetExpandedViewRequest{}, r.feedSetExpandedView)
	r.register(&tl.FeedSetForYouSettingsRequest{}, r.feedSetForYouSettings)
	r.register(&tl.FeedTranslatePostsRequest{}, r.feedTranslatePosts)
	r.register(&tl.FeedGetHiddenChannelsRequest{}, r.feedGetHiddenChannels)
	r.register(&tl.FeedSetChannelHiddenRequest{}, r.feedSetChannelHidden)
}

func (r *Router) loadFeedSettings(ctx context.Context, uid int64) *tl.FeedSettings {
	var fs struct {
		OpenAdded    bool   `json:"open_added"`
		ExpandedView bool   `json:"expanded_view"`
		TranslateTo  string `json:"translate_to"`
	}
	_, _ = r.store.GetKV(ctx, uid, "feed", "settings", &fs)
	var langPtr *string
	if fs.TranslateTo != "" {
		langPtr = &fs.TranslateTo
	}
	return &tl.FeedSettings{
		OpenAdded:             fs.OpenAdded,
		ExpandedView:          fs.ExpandedView,
		ForYouTranslateToLang: langPtr,
	}
}

func (r *Router) feedGetFeed(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	return &tl.FeedFeedMessagesNotModified{Settings: r.loadFeedSettings(ctx, uid)}, nil
}

func (r *Router) feedReadFeed(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) feedGetForYou(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.FeedForYouFeed{}, nil
}

func (r *Router) feedGetInterestCategories(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.FeedInterestCategoriesNotModified{}, nil
}

func (r *Router) feedSetInterestCategories(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.FeedSetInterestCategoriesRequest)
	_ = r.store.SetKV(ctx, uid, "feed", "interests", in.CategoryIds)
	return tl.FromBool(true), nil
}

func (r *Router) feedLikePost(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) feedDislikePost(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) feedGetSponsoredMessages(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesSponsoredMessagesEmpty{}, nil
}

func (r *Router) feedGetSettings(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	return r.loadFeedSettings(ctx, uid), nil
}

func (r *Router) feedSetSelectedTab(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.FeedSetSelectedTabRequest)
	cur := r.loadFeedSettings(ctx, uid)
	cur.OpenAdded = tl.IsTrue(in.OpenAdded)
	_ = r.store.SetKV(ctx, uid, "feed", "settings", map[string]any{"open_added": cur.OpenAdded, "expanded_view": cur.ExpandedView})
	return cur, nil
}

func (r *Router) feedSetExpandedView(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.FeedSetExpandedViewRequest)
	cur := r.loadFeedSettings(ctx, uid)
	cur.ExpandedView = tl.IsTrue(in.ExpandedView)
	_ = r.store.SetKV(ctx, uid, "feed", "settings", map[string]any{"open_added": cur.OpenAdded, "expanded_view": cur.ExpandedView})
	return cur, nil
}

func (r *Router) feedSetForYouSettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.FeedSetForYouSettingsRequest)
	cur := r.loadFeedSettings(ctx, uid)
	cur.ForYouTranslateToLang = in.TranslateToLang
	cur.ForYouDoNotTranslateLangs = in.DoNotTranslateLangs
	lang := ""
	if in.TranslateToLang != nil {
		lang = *in.TranslateToLang
	}
	_ = r.store.SetKV(ctx, uid, "feed", "settings", map[string]any{"open_added": cur.OpenAdded, "expanded_view": cur.ExpandedView, "translate_to": lang})
	return cur, nil
}

func (r *Router) feedTranslatePosts(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.FeedTranslatePostsRequest)
	res := make([]tl.TextWithEntitiesClass, len(in.Posts))
	for i := range in.Posts {
		res[i] = &tl.TextWithEntities{Text: ""}
	}
	return &tl.MessagesTranslateResult{Result: res}, nil
}

func (r *Router) feedGetHiddenChannels(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.FeedHiddenChannels{}, nil
}

func (r *Router) feedSetChannelHidden(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.FeedSetChannelHiddenRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	if tl.IsTrue(in.Hidden) {
		_ = r.store.SetKV(ctx, uid, "feed_hidden", string(rune(chID)), chID)
	} else {
		_ = r.store.DeleteKV(ctx, uid, "feed_hidden", string(rune(chID)))
	}
	return tl.FromBool(true), nil
}
