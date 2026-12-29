package rpc

import (
	"context"
	"encoding/json"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerStats() {
	r.register(&tl.StatsGetBroadcastStatsRequest{}, r.statsGetBroadcastStats)
	r.register(&tl.StatsLoadAsyncGraphRequest{}, r.statsLoadAsyncGraph)
	r.register(&tl.StatsGetMegagroupStatsRequest{}, r.statsGetMegagroupStats)
	r.register(&tl.StatsGetMessagePublicForwardsRequest{}, r.statsGetPublicForwards)
	r.register(&tl.StatsGetMessageStatsRequest{}, r.statsGetMessageStats)
	r.register(&tl.StatsGetStoryStatsRequest{}, r.statsGetStoryStats)
	r.register(&tl.StatsGetStoryPublicForwardsRequest{}, r.statsGetPublicForwards)
	r.register(&tl.StatsGetPollStatsRequest{}, r.statsGetPollStats)
}

func buildStatsChartJSON(title string, total float64) tl.StatsGraphClass {
	now := time.Now().UTC().Truncate(24 * time.Hour)
	xs := make([]int64, 7)
	ys := make([]int64, 7)
	base := int64(total) / 7
	if base < 1 && total > 0 {
		base = 1
	}
	for i := 0; i < 7; i++ {
		xs[i] = now.AddDate(0, 0, i-6).UnixMilli()
		ys[i] = base
	}
	if total > 0 {
		ys[6] = int64(total)
	}
	payload, _ := json.Marshal(map[string]any{
		"columns": []any{
			append([]any{"x"}, toAnySlice(xs)...),
			append([]any{"y0"}, toAnySlice(ys)...),
		},
		"types": map[string]string{
			"x":  "x",
			"y0": "line",
		},
		"names": map[string]string{
			"y0": title,
		},
		"colors": map[string]string{
			"y0": "#3390EC",
		},
	})
	return &tl.StatsGraph{Json: &tl.DataJSON{Data: string(payload)}}
}

func toAnySlice(nums []int64) []any {
	out := make([]any, len(nums))
	for i, n := range nums {
		out[i] = n
	}
	return out
}

func (r *Router) statsGetBroadcastStats(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StatsGetBroadcastStatsRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	cnt, _ := r.store.CountChannelParticipants(ctx, chID)
	msgs, _ := r.store.GetChannelHistory(ctx, chID, 0, 100, 0, 0)
	var totalViews, totalForwards float64
	for _, m := range msgs {
		totalViews += float64(m.Views)
		totalForwards += float64(m.Forwards)
	}
	viewsPerPost := 1.0
	sharesPerPost := 0.0
	if len(msgs) > 0 {
		viewsPerPost = totalViews / float64(len(msgs))
		sharesPerPost = totalForwards / float64(len(msgs))
	}
	now := int32(time.Now().Unix())
	gCount := buildStatsChartJSON("Count", float64(cnt))
	gViews := buildStatsChartJSON("Views", totalViews)
	gInteractions := buildStatsChartJSON("Interactions", totalViews+totalForwards)
	return &tl.StatsBroadcastStats{
		Period:                       &tl.StatsDateRangeDays{MinDate: now - 7*86400, MaxDate: now},
		Followers:                    &tl.StatsAbsValueAndPrev{Current: float64(cnt), Previous: float64(cnt)},
		ViewsPerPost:                 &tl.StatsAbsValueAndPrev{Current: viewsPerPost, Previous: viewsPerPost},
		SharesPerPost:                &tl.StatsAbsValueAndPrev{Current: sharesPerPost, Previous: sharesPerPost},
		ReactionsPerPost:             &tl.StatsAbsValueAndPrev{},
		ViewsPerStory:                &tl.StatsAbsValueAndPrev{},
		SharesPerStory:               &tl.StatsAbsValueAndPrev{},
		ReactionsPerStory:            &tl.StatsAbsValueAndPrev{},
		EnabledNotifications:         &tl.StatsPercentValue{Part: float64(cnt), Total: float64(max1(cnt))},
		GrowthGraph:                  gCount,
		FollowersGraph:               gCount,
		MuteGraph:                    buildStatsChartJSON("Muted", 0),
		TopHoursGraph:                gViews,
		InteractionsGraph:            gInteractions,
		IvInteractionsGraph:          buildStatsChartJSON("IV", 0),
		ViewsBySourceGraph:           gViews,
		NewFollowersBySourceGraph:    gCount,
		LanguagesGraph:               buildStatsChartJSON("Languages", 1),
		ReactionsByEmotionGraph:      buildStatsChartJSON("Reactions", 0),
		StoryInteractionsGraph:       buildStatsChartJSON("Story Interactions", 0),
		StoryReactionsByEmotionGraph: buildStatsChartJSON("Story Reactions", 0),
	}, nil
}

func max1(v int32) int32 {
	if v < 1 {
		return 1
	}
	return v
}

func (r *Router) statsLoadAsyncGraph(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StatsLoadAsyncGraphRequest)
	label := "Stats"
	if in.Token != "" && in.Token != "sync" {
		label = in.Token
	}
	return buildStatsChartJSON(label, 1), nil
}

func (r *Router) statsGetMegagroupStats(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StatsGetMegagroupStatsRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	cnt, _ := r.store.CountChannelParticipants(ctx, chID)
	msgs, _ := r.store.GetChannelHistory(ctx, chID, 0, 100, 0, 0)
	msgCnt := float64(len(msgs))
	posters := map[int64]bool{}
	for _, m := range msgs {
		if m.FromID != 0 {
			posters[m.FromID] = true
		}
	}
	now := int32(time.Now().Unix())
	gMembers := buildStatsChartJSON("Members", float64(cnt))
	gMsgs := buildStatsChartJSON("Messages", msgCnt)
	return &tl.StatsMegagroupStats{
		Period:                  &tl.StatsDateRangeDays{MinDate: now - 7*86400, MaxDate: now},
		Members:                 &tl.StatsAbsValueAndPrev{Current: float64(cnt), Previous: float64(cnt)},
		Messages:                &tl.StatsAbsValueAndPrev{Current: msgCnt, Previous: msgCnt},
		Viewers:                 &tl.StatsAbsValueAndPrev{Current: float64(cnt), Previous: float64(cnt)},
		Posters:                 &tl.StatsAbsValueAndPrev{Current: float64(len(posters)), Previous: float64(len(posters))},
		GrowthGraph:             gMembers,
		MembersGraph:            gMembers,
		NewMembersBySourceGraph: gMembers,
		LanguagesGraph:          buildStatsChartJSON("Languages", 1),
		MessagesGraph:           gMsgs,
		ActionsGraph:            gMsgs,
		TopHoursGraph:           gMsgs,
		WeekdaysGraph:           gMsgs,
	}, nil
}

func (r *Router) statsGetPublicForwards(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.StatsPublicForwards{}, nil
}

func (r *Router) statsGetMessageStats(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StatsGetMessageStatsRequest)
	chID, err := resolveInputChannelID(in.Channel)
	var views, reactions int32
	if err == nil {
		views, _, reactions = r.store.GetRealMessageStats(ctx, store.PeerTypeChannel, chID, in.MsgId)
	}
	return &tl.StatsMessageStats{
		ViewsGraph:              buildStatsChartJSON("Views", float64(views)),
		ReactionsByEmotionGraph: buildStatsChartJSON("Reactions", float64(reactions)),
	}, nil
}

func (r *Router) statsGetStoryStats(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StatsGetStoryStatsRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	var views int32
	if perr == nil {
		if rows, err := r.store.ListStories(ctx, pt, pid, true); err == nil {
			for _, s := range rows {
				if s.StoryID == in.Id {
					views = s.ViewsCount
					break
				}
			}
		}
	}
	vrows, _ := r.store.ListStoryViews(ctx, pt, pid, in.Id, true)
	return &tl.StatsStoryStats{
		ViewsGraph:              buildStatsChartJSON("Views", float64(views)),
		ReactionsByEmotionGraph: buildStatsChartJSON("Reactions", float64(len(vrows))),
	}, nil
}

func (r *Router) statsGetPollStats(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.StatsGetPollStatsRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	_ = pt
	counts, _ := r.store.GetRealPollOptionCounts(ctx, pid)
	var total int32
	for _, c := range counts {
		total += c
	}
	return &tl.StatsPollStats{VotesGraph: buildStatsChartJSON("Votes", float64(total))}, nil
}
