package rpc

import (
	"context"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerCommunities() {
	r.register(&tl.CommunitiesCreateRequest{}, r.communitiesCreate)
	r.register(&tl.CommunitiesTogglePeerLinkRequest{}, r.communitiesTogglePeerLink)
	r.register(&tl.CommunitiesGetJoinedCommunitiesRequest{}, r.communitiesGetJoined)
	r.register(&tl.CommunitiesToggleCommunityCollapsedInDialogsRequest{}, r.communitiesToggleCollapsed)
	r.register(&tl.CommunitiesGetPeerLinkRequestsRequest{}, r.communitiesGetPeerLinkRequests)
	r.register(&tl.CommunitiesTogglePeerLinkRequestApprovalRequest{}, r.communitiesTogglePeerLinkRequestApproval)
	r.register(&tl.CommunitiesToggleAllPeerLinkRequestApprovalRequest{}, r.communitiesToggleAllPeerLinkRequestApproval)
	r.register(&tl.CommunitiesToggleParticipantBannedRequest{}, r.communitiesToggleParticipantBanned)
	r.register(&tl.CommunitiesGetParticipantJoinedChatsRequest{}, r.communitiesGetParticipantJoinedChats)
}

func (r *Router) communitiesToggleCollapsed(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	_ = r.store.SetKV(ctx, uid, "communities", "collapsed", req)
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

func (r *Router) communitiesTogglePeerLink(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.CommunitiesTogglePeerLinkRequest)
	cid, err := resolveInputChannelID(in.Community)
	if err != nil {
		return nil, err
	}
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	if perr != nil {
		return nil, perr
	}
	status := "visible"
	if in.Deleted {
		status = "deleted"
	} else if in.Hidden || !in.Visible {
		status = "hidden"
	}
	_ = r.store.SetCommunityPeerStatus(ctx, cid, pt, pid, status)
	return tl.FromBool(true), nil
}

func (r *Router) communitiesGetPeerLinkRequests(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.CommunitiesGetPeerLinkRequestsRequest)
	cid, err := resolveInputChannelID(in.Community)
	if err != nil {
		return nil, err
	}
	peers, _ := r.store.ListCommunityPeers(ctx, cid, "requested")
	reqs := make([]tl.CommunityPeerRequestClass, 0, len(peers))
	var chats []tl.ChatClass
	var users []tl.UserClass
	now := int32(time.Now().Unix())
	for _, p := range peers {
		reqs = append(reqs, &tl.CommunityPeerRequest{
			Visible:     true,
			Peer:        peerToTL(p.PeerType, p.PeerID),
			RequestedBy: uid,
			Date:        now,
		})
		switch p.PeerType {
		case store.PeerTypeUser:
			if u, err := r.store.GetUserByID(ctx, p.PeerID); err == nil && u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		case store.PeerTypeChat:
			if c, err := r.store.GetChat(ctx, p.PeerID); err == nil && c != nil {
				chats = append(chats, r.chatToTL(c, 1, uid))
			}
		case store.PeerTypeChannel:
			if ch, err := r.store.GetChannel(ctx, p.PeerID); err == nil && ch != nil {
				chats = append(chats, r.channelToTL(ch, 1, false))
			}
		}
	}
	return &tl.CommunitiesPeerLinkRequests{
		TotalCount: int32(len(reqs)),
		Requests:   reqs,
		Chats:      chats,
		Users:      users,
	}, nil
}

func (r *Router) communitiesTogglePeerLinkRequestApproval(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.CommunitiesTogglePeerLinkRequestApprovalRequest)
	cid, err := resolveInputChannelID(in.Community)
	if err != nil {
		return nil, err
	}
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	if perr != nil {
		return nil, perr
	}
	status := "visible"
	if in.Reject {
		status = "rejected"
	}
	_ = r.store.SetCommunityPeerStatus(ctx, cid, pt, pid, status)
	return tl.FromBool(true), nil
}

func (r *Router) communitiesToggleAllPeerLinkRequestApproval(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.CommunitiesToggleAllPeerLinkRequestApprovalRequest)
	cid, err := resolveInputChannelID(in.Community)
	if err != nil {
		return nil, err
	}
	peers, _ := r.store.ListCommunityPeers(ctx, cid, "requested")
	status := "visible"
	if in.Reject {
		status = "rejected"
	}
	for _, p := range peers {
		_ = r.store.SetCommunityPeerStatus(ctx, cid, p.PeerType, p.PeerID, status)
	}
	return tl.FromBool(true), nil
}

func (r *Router) communitiesToggleParticipantBanned(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.CommunitiesToggleParticipantBannedRequest)
	cid, err := resolveInputChannelID(in.Community)
	if err != nil {
		return nil, err
	}
	pt, pid, perr := resolveInputPeer(sc, in.Participant)
	if perr != nil {
		return nil, perr
	}
	status := "banned"
	if in.Unban {
		status = "visible"
	}
	_ = r.store.SetCommunityPeerStatus(ctx, cid, pt, pid, status)
	return tl.FromBool(true), nil
}

func (r *Router) communitiesGetParticipantJoinedChats(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.CommunitiesGetParticipantJoinedChatsRequest)
	_, pid, err := resolveInputPeer(sc, in.Participant)
	if err != nil || pid == 0 {
		pid = uid
	}
	channels, _ := r.store.ListUserJoinedChannels(ctx, pid)
	var creatorIDs []int64
	var joinedIDs []int64
	chats := make([]tl.ChatClass, 0, len(channels))
	for _, ch := range channels {
		joinedIDs = append(joinedIDs, ch.ID)
		if ch.CreatorID == pid {
			creatorIDs = append(creatorIDs, ch.ID)
		}
		chats = append(chats, r.channelToTL(ch, 1, true))
	}
	var users []tl.UserClass
	if u, err := r.store.GetUserByID(ctx, pid); err == nil && u != nil {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.CommunitiesParticipantJoinedChats{
		CreatorChatIds: creatorIDs,
		JoinedChatIds:  joinedIDs,
		Chats:          chats,
		Users:          users,
	}, nil
}
