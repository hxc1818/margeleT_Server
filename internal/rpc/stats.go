package rpc

import (
	"context"
	"time"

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

func emptyStatsGraph() tl.StatsGraphClass {
	return &tl.StatsGraphAsync{Token: "sync"}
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
	now := int32(time.Now().Unix())
	g := emptyStatsGraph()
	return &tl.StatsBroadcastStats{
		Period:                       &tl.StatsDateRangeDays{MinDate: now - 7*86400, MaxDate: now},
		Followers:                    &tl.StatsAbsValueAndPrev{Current: float64(cnt), Previous: float64(cnt)},
		ViewsPerPost:                 &tl.StatsAbsValueAndPrev{Current: 1, Previous: 1},
		SharesPerPost:                &tl.StatsAbsValueAndPrev{},
		ReactionsPerPost:             &tl.StatsAbsValueAndPrev{},
		ViewsPerStory:                &tl.StatsAbsValueAndPrev{},
		SharesPerStory:               &tl.StatsAbsValueAndPrev{},
		ReactionsPerStory:            &tl.StatsAbsValueAndPrev{},
		EnabledNotifications:         &tl.StatsPercentValue{Part: float64(cnt), Total: float64(max1(cnt))},
		GrowthGraph:                  g,
		FollowersGraph:               g,
		MuteGraph:                    g,
		TopHoursGraph:                g,
		InteractionsGraph:            g,
		IvInteractionsGraph:          g,
		ViewsBySourceGraph:           g,
		NewFollowersBySourceGraph:    g,
		LanguagesGraph:               g,
		ReactionsByEmotionGraph:      g,
		StoryInteractionsGraph:       g,
		StoryReactionsByEmotionGraph: g,
	}, nil
}

func max1(v int32) int32 {
	if v < 1 {
		return 1
	}
	return v
}

func (r *Router) statsLoadAsyncGraph(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.StatsGraphError{Error: "GRAPH_DATA_EMPTY"}, nil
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
	now := int32(time.Now().Unix())
	g := emptyStatsGraph()
	return &tl.StatsMegagroupStats{
		Period:                  &tl.StatsDateRangeDays{MinDate: now - 7*86400, MaxDate: now},
		Members:                 &tl.StatsAbsValueAndPrev{Current: float64(cnt), Previous: float64(cnt)},
		Messages:                &tl.StatsAbsValueAndPrev{},
		Viewers:                 &tl.StatsAbsValueAndPrev{},
		Posters:                 &tl.StatsAbsValueAndPrev{},
		GrowthGraph:             g,
		MembersGraph:            g,
		NewMembersBySourceGraph: g,
		LanguagesGraph:          g,
		MessagesGraph:           g,
		ActionsGraph:            g,
		TopHoursGraph:           g,
		WeekdaysGraph:           g,
	}, nil
}

func (r *Router) statsGetPublicForwards(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.StatsPublicForwards{}, nil
}

func (r *Router) statsGetMessageStats(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	g := emptyStatsGraph()
	return &tl.StatsMessageStats{ViewsGraph: g, ReactionsByEmotionGraph: g}, nil
}

func (r *Router) statsGetStoryStats(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	g := emptyStatsGraph()
	return &tl.StatsStoryStats{ViewsGraph: g, ReactionsByEmotionGraph: g}, nil
}

func (r *Router) statsGetPollStats(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.StatsPollStats{VotesGraph: emptyStatsGraph()}, nil
}
