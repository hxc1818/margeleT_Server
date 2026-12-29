package rpc

import (
	"context"
	"fmt"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerChatlists() {
	r.register(&tl.FoldersEditPeerFoldersRequest{}, r.foldersEditPeerFolders)

	r.register(&tl.ChatlistsExportChatlistInviteRequest{}, r.chatlistsExportChatlistInvite)
	r.register(&tl.ChatlistsDeleteExportedInviteRequest{}, r.chatlistsDeleteExportedInvite)
	r.register(&tl.ChatlistsEditExportedInviteRequest{}, r.chatlistsEditExportedInvite)
	r.register(&tl.ChatlistsGetExportedInvitesRequest{}, r.chatlistsGetExportedInvites)
	r.register(&tl.ChatlistsCheckChatlistInviteRequest{}, r.chatlistsCheckChatlistInvite)
	r.register(&tl.ChatlistsJoinChatlistInviteRequest{}, r.chatlistsJoinChatlistInvite)
	r.register(&tl.ChatlistsGetChatlistUpdatesRequest{}, r.chatlistsGetChatlistUpdates)
	r.register(&tl.ChatlistsJoinChatlistUpdatesRequest{}, r.chatlistsJoinChatlistUpdates)
	r.register(&tl.ChatlistsHideChatlistUpdatesRequest{}, r.chatlistsHideChatlistUpdates)
	r.register(&tl.ChatlistsGetLeaveChatlistSuggestionsRequest{}, r.chatlistsGetLeaveChatlistSuggestions)
	r.register(&tl.ChatlistsLeaveChatlistRequest{}, r.chatlistsLeaveChatlist)
}

func extractChatlistFilterID(cl tl.InputChatlistClass) int32 {
	if df, ok := cl.(*tl.InputChatlistDialogFilter); ok && df.FilterId > 0 {
		return df.FilterId
	}
	return 1
}

func (r *Router) collectChatlistPeersInfo(ctx context.Context, uid int64, peers []store.PeerRef) ([]tl.PeerClass, []tl.ChatClass, []tl.UserClass) {
	tlPeers := make([]tl.PeerClass, 0, len(peers))
	var chIDs, uIDs []int64
	for _, p := range peers {
		if p.PeerID == 0 {
			continue
		}
		tlPeers = append(tlPeers, peerToTL(p.PeerType, p.PeerID))
		switch p.PeerType {
		case store.PeerTypeChannel:
			chIDs = append(chIDs, p.PeerID)
		case store.PeerTypeUser:
			uIDs = append(uIDs, p.PeerID)
		}
	}
	var chats []tl.ChatClass
	if len(chIDs) > 0 {
		chRows, _ := r.store.GetChannelsByIDs(ctx, chIDs)
		for _, ch := range chRows {
			cnt, _ := r.store.CountChannelParticipants(ctx, ch.ID)
			chats = append(chats, r.channelToTL(ch, cnt, ch.CreatorID == uid))
		}
	}
	var users []tl.UserClass
	if len(uIDs) > 0 {
		uRows, _ := r.store.GetUsersByIDs(ctx, uIDs)
		for _, u := range uRows {
			users = append(users, r.userToTL(ctx, u, uid))
		}
	}
	return tlPeers, chats, users
}

func (r *Router) foldersEditPeerFolders(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.FoldersEditPeerFoldersRequest)
	byFolder := make(map[int32][]store.PeerRef)
	var folderPeers []tl.FolderPeerClass
	for _, ifp := range in.FolderPeers {
		fp, ok := ifp.(*tl.InputFolderPeer)
		if !ok {
			continue
		}
		pt, pid, perr := resolveInputPeer(sc, fp.Peer)
		if perr != nil || pid == 0 {
			continue
		}
		byFolder[fp.FolderId] = append(byFolder[fp.FolderId], store.PeerRef{PeerType: pt, PeerID: pid})
		folderPeers = append(folderPeers, &tl.FolderPeer{
			Peer:     peerToTL(pt, pid),
			FolderId: fp.FolderId,
		})
	}
	for fid, peers := range byFolder {
		_ = r.store.SetDialogsFolder(ctx, uid, peers, fid)
	}
	upd := &tl.UpdateFolderPeers{
		FolderPeers: folderPeers,
		Pts:         1,
		PtsCount:    int32(len(folderPeers)),
	}
	out := &tl.Updates{
		Updates: []tl.UpdateClass{upd},
		Date:    int32(time.Now().Unix()),
	}
	if r.bus != nil && len(folderPeers) > 0 {
		r.bus.PublishToUser(uid, sc.AuthKeyID, out)
	}
	return out, nil
}

func (r *Router) resolveInputPeerRefs(sc *session.SessionContext, peers []tl.InputPeerClass) []store.PeerRef {
	out := make([]store.PeerRef, 0, len(peers))
	for _, ip := range peers {
		if pt, pid, err := resolveInputPeer(sc, ip); err == nil && pid != 0 {
			out = append(out, store.PeerRef{PeerType: pt, PeerID: pid})
		}
	}
	return out
}

func (r *Router) chatlistsExportChatlistInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsExportChatlistInviteRequest)
	filterID := extractChatlistFilterID(in.Chatlist)
	peers := r.resolveInputPeerRefs(sc, in.Peers)
	slug := randomHex(8)
	title := in.Title
	if title == "" {
		title = fmt.Sprintf("Folder %d", filterID)
	}
	row, err := r.store.UpsertChatlistInvite(ctx, slug, uid, filterID, title, peers)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	_ = r.store.UpsertDialogFilter(ctx, uid, filterID, title, map[string]any{"title": title, "id": filterID, "peers": peers})
	tlPeers, _, _ := r.collectChatlistPeersInfo(ctx, uid, row.Peers)
	if len(tlPeers) == 0 {
		tlPeers = []tl.PeerClass{}
	}
	return &tl.ChatlistsExportedChatlistInvite{
		Filter: &tl.DialogFilterChatlist{
			HasMyInvites: true,
			Id:           filterID,
			Title:        &tl.TextWithEntities{Text: row.Title},
			IncludePeers: in.Peers,
		},
		Invite: &tl.ExportedChatlistInvite{
			Title: row.Title,
			Url:   "https://t.me/addlist/" + row.Slug,
			Peers: tlPeers,
		},
	}, nil
}

func (r *Router) chatlistsDeleteExportedInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsDeleteExportedInviteRequest)
	_ = r.store.DeleteChatlistInvite(ctx, uid, in.Slug)
	return tl.FromBool(true), nil
}

func (r *Router) chatlistsEditExportedInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsEditExportedInviteRequest)
	existing, _ := r.store.GetChatlistInviteBySlug(ctx, in.Slug)
	title := ""
	var peers []store.PeerRef
	filterID := extractChatlistFilterID(in.Chatlist)
	if existing != nil {
		title = existing.Title
		peers = existing.Peers
		filterID = existing.FilterID
	}
	if in.Title != nil {
		title = *in.Title
	}
	if in.Peers != nil {
		peers = r.resolveInputPeerRefs(sc, *in.Peers)
	}
	row, err := r.store.UpsertChatlistInvite(ctx, in.Slug, uid, filterID, title, peers)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	tlPeers, _, _ := r.collectChatlistPeersInfo(ctx, uid, row.Peers)
	return &tl.ExportedChatlistInvite{
		Title: row.Title,
		Url:   "https://t.me/addlist/" + row.Slug,
		Peers: tlPeers,
	}, nil
}

func (r *Router) chatlistsGetExportedInvites(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsGetExportedInvitesRequest)
	filterID := extractChatlistFilterID(in.Chatlist)
	rows, _ := r.store.ListChatlistInvitesByFilter(ctx, uid, filterID)
	invites := make([]tl.ExportedChatlistInviteClass, 0, len(rows))
	var allPeers []store.PeerRef
	for _, row := range rows {
		tlPeers, _, _ := r.collectChatlistPeersInfo(ctx, uid, row.Peers)
		invites = append(invites, &tl.ExportedChatlistInvite{
			Title: row.Title,
			Url:   "https://t.me/addlist/" + row.Slug,
			Peers: tlPeers,
		})
		allPeers = append(allPeers, row.Peers...)
	}
	_, chats, users := r.collectChatlistPeersInfo(ctx, uid, allPeers)
	return &tl.ChatlistsExportedInvites{
		Invites: invites,
		Chats:   chats,
		Users:   users,
	}, nil
}

func (r *Router) chatlistsCheckChatlistInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsCheckChatlistInviteRequest)
	row, _ := r.store.GetChatlistInviteBySlug(ctx, in.Slug)
	if row == nil {
		return &tl.ChatlistsChatlistInvite{
			Title: &tl.TextWithEntities{Text: in.Slug},
		}, nil
	}
	joinedIDs, _ := r.store.ListChannelIDsForUser(ctx, uid)
	joined := make(map[int64]bool, len(joinedIDs))
	for _, cid := range joinedIDs {
		joined[cid] = true
	}
	var missing, already []store.PeerRef
	for _, p := range row.Peers {
		if p.PeerType == store.PeerTypeChannel && joined[p.PeerID] {
			already = append(already, p)
		} else {
			missing = append(missing, p)
		}
	}
	if len(already) > 0 && len(missing) > 0 {
		tlMissing, c1, u1 := r.collectChatlistPeersInfo(ctx, uid, missing)
		tlAlready, c2, u2 := r.collectChatlistPeersInfo(ctx, uid, already)
		return &tl.ChatlistsChatlistInviteAlready{
			FilterId:     row.FilterID,
			MissingPeers: tlMissing,
			AlreadyPeers: tlAlready,
			Chats:        append(c1, c2...),
			Users:        append(u1, u2...),
		}, nil
	}
	tlPeers, chats, users := r.collectChatlistPeersInfo(ctx, uid, row.Peers)
	return &tl.ChatlistsChatlistInvite{
		Title: &tl.TextWithEntities{Text: row.Title},
		Peers: tlPeers,
		Chats: chats,
		Users: users,
	}, nil
}

func (r *Router) chatlistsJoinChatlistInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsJoinChatlistInviteRequest)
	row, _ := r.store.GetChatlistInviteBySlug(ctx, in.Slug)
	peers := r.resolveInputPeerRefs(sc, in.Peers)
	title := in.Slug
	filterID := int32(2)
	if row != nil {
		if row.Title != "" {
			title = row.Title
		}
		if row.FilterID > 0 {
			filterID = row.FilterID
		}
		if len(peers) == 0 {
			peers = row.Peers
		}
	}
	for _, p := range peers {
		if p.PeerType == store.PeerTypeChannel {
			_ = r.store.JoinChannel(ctx, p.PeerID, uid, 0)
		}
	}
	_ = r.store.UpsertDialogFilter(ctx, uid, filterID, title, map[string]any{"title": title, "id": filterID, "peers": peers})
	_, chats, users := r.collectChatlistPeersInfo(ctx, uid, peers)
	upd := &tl.UpdateDialogFilter{
		Id: filterID,
		Filter: &tl.DialogFilterChatlist{
			Id:           filterID,
			Title:        &tl.TextWithEntities{Text: title},
			IncludePeers: in.Peers,
		},
	}
	return &tl.Updates{
		Updates: []tl.UpdateClass{upd},
		Chats:   chats,
		Users:   users,
		Date:    int32(time.Now().Unix()),
	}, nil
}

func (r *Router) chatlistsGetChatlistUpdates(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsGetChatlistUpdatesRequest)
	filterID := extractChatlistFilterID(in.Chatlist)
	invites, _ := r.store.ListChatlistInvitesByFilter(ctx, uid, filterID)
	joinedIDs, _ := r.store.ListChannelIDsForUser(ctx, uid)
	joined := make(map[int64]bool, len(joinedIDs))
	for _, cid := range joinedIDs {
		joined[cid] = true
	}
	var missing []store.PeerRef
	for _, inv := range invites {
		for _, p := range inv.Peers {
			if p.PeerType == store.PeerTypeChannel && !joined[p.PeerID] {
				missing = append(missing, p)
			}
		}
	}
	tlMissing, chats, users := r.collectChatlistPeersInfo(ctx, uid, missing)
	return &tl.ChatlistsChatlistUpdates{
		MissingPeers: tlMissing,
		Chats:        chats,
		Users:        users,
	}, nil
}

func (r *Router) chatlistsJoinChatlistUpdates(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsJoinChatlistUpdatesRequest)
	peers := r.resolveInputPeerRefs(sc, in.Peers)
	for _, p := range peers {
		if p.PeerType == store.PeerTypeChannel {
			_ = r.store.JoinChannel(ctx, p.PeerID, uid, 0)
		}
	}
	_, chats, users := r.collectChatlistPeersInfo(ctx, uid, peers)
	return &tl.Updates{
		Chats: chats,
		Users: users,
		Date:  int32(time.Now().Unix()),
	}, nil
}

func (r *Router) chatlistsHideChatlistUpdates(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsHideChatlistUpdatesRequest)
	filterID := extractChatlistFilterID(in.Chatlist)
	_ = r.store.SetKV(ctx, uid, "chatlist_updates_hidden", fmt.Sprintf("%d", filterID), map[string]bool{"hidden": true})
	return tl.FromBool(true), nil
}

func (r *Router) chatlistsGetLeaveChatlistSuggestions(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsGetLeaveChatlistSuggestionsRequest)
	filterID := extractChatlistFilterID(in.Chatlist)
	invites, _ := r.store.ListChatlistInvitesByFilter(ctx, uid, filterID)
	var peers []tl.PeerClass
	seen := make(map[int64]bool)
	for _, inv := range invites {
		for _, p := range inv.Peers {
			if p.PeerID != 0 && !seen[p.PeerID] {
				seen[p.PeerID] = true
				peers = append(peers, peerToTL(p.PeerType, p.PeerID))
			}
		}
	}
	return &tl.VectorObject[tl.PeerClass]{Items: peers}, nil
}

func (r *Router) chatlistsLeaveChatlist(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsLeaveChatlistRequest)
	filterID := extractChatlistFilterID(in.Chatlist)
	peers := r.resolveInputPeerRefs(sc, in.Peers)
	for _, p := range peers {
		if p.PeerType == store.PeerTypeChannel {
			_ = r.store.LeaveChannel(ctx, p.PeerID, uid)
		}
	}
	_ = r.store.DeleteDialogFilter(ctx, uid, filterID)
	return &tl.Updates{
		Updates: []tl.UpdateClass{&tl.UpdateDialogFilter{Id: filterID}},
		Date:    int32(time.Now().Unix()),
	}, nil
}
