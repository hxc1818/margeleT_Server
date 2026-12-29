package rpc

import (
	"context"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerCommunities() {
	r.register(&tl.CommunitiesCreateRequest{}, r.communitiesCreate)
	r.register(&tl.CommunitiesTogglePeerLinkRequest{}, r.communitiesBoolOK)
	r.register(&tl.CommunitiesGetJoinedCommunitiesRequest{}, r.communitiesGetJoined)
	r.register(&tl.CommunitiesToggleCommunityCollapsedInDialogsRequest{}, r.communitiesEmptyUpdates)
	r.register(&tl.CommunitiesGetPeerLinkRequestsRequest{}, r.communitiesGetPeerLinkRequests)
	r.register(&tl.CommunitiesTogglePeerLinkRequestApprovalRequest{}, r.communitiesBoolOK)
	r.register(&tl.CommunitiesToggleAllPeerLinkRequestApprovalRequest{}, r.communitiesBoolOK)
	r.register(&tl.CommunitiesToggleParticipantBannedRequest{}, r.communitiesBoolOK)
	r.register(&tl.CommunitiesGetParticipantJoinedChatsRequest{}, r.communitiesGetParticipantJoinedChats)
}

func (r *Router) communitiesBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) communitiesEmptyUpdates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) communitiesCreate(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.CommunitiesCreateRequest)
	about := ""
	if in.About != nil {
		about = *in.About
	}
	c, err := r.store.CreateCommunity(ctx, uid, in.Title, about)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "COMMUNITY_CREATE_FAILED"}
	}
	return &tl.Updates{
		Chats: []tl.ChatClass{
			&tl.Community{
				Creator:             true,
				Id:                  c.ID,
				AccessHash:          tl.Ptr(c.AccessHash),
				Title:               c.Title,
				Photo:               &tl.ChatPhotoEmpty{},
				Date:                int32(c.CreatedAt.Unix()),
				AdminRights:         &tl.ChatAdminRights{ChangeInfo: true, BanUsers: true, InviteUsers: true},
				DefaultBannedRights: &tl.ChatBannedRights{},
			},
		},
		Date: int32(time.Now().Unix()),
	}, nil
}

func (r *Router) communitiesGetJoined(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListCommunities(ctx, uid)
	chats := make([]tl.ChatClass, 0, len(rows))
	for _, c := range rows {
		chats = append(chats, &tl.Community{
			Creator:    true,
			Id:         c.ID,
			AccessHash: tl.Ptr(c.AccessHash),
			Title:      c.Title,
			Photo:      &tl.ChatPhotoEmpty{},
			Date:       int32(c.CreatedAt.Unix()),
		})
	}
	return &tl.MessagesChats{Chats: chats}, nil
}

func (r *Router) communitiesGetPeerLinkRequests(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.CommunitiesPeerLinkRequests{}, nil
}

func (r *Router) communitiesGetParticipantJoinedChats(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.CommunitiesParticipantJoinedChats{}, nil
}
