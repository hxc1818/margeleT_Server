package rpc

import (
	"context"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerChatlists() {
	r.register(&tl.FoldersEditPeerFoldersRequest{}, r.foldersEditPeerFolders)

	r.register(&tl.ChatlistsExportChatlistInviteRequest{}, r.chatlistsExportChatlistInvite)
	r.register(&tl.ChatlistsDeleteExportedInviteRequest{}, r.chatlistsBoolOK)
	r.register(&tl.ChatlistsEditExportedInviteRequest{}, r.chatlistsEditExportedInvite)
	r.register(&tl.ChatlistsGetExportedInvitesRequest{}, r.chatlistsGetExportedInvites)
	r.register(&tl.ChatlistsCheckChatlistInviteRequest{}, r.chatlistsCheckChatlistInvite)
	r.register(&tl.ChatlistsJoinChatlistInviteRequest{}, r.chatlistsEmptyUpdates)
	r.register(&tl.ChatlistsGetChatlistUpdatesRequest{}, r.chatlistsGetChatlistUpdates)
	r.register(&tl.ChatlistsJoinChatlistUpdatesRequest{}, r.chatlistsEmptyUpdates)
	r.register(&tl.ChatlistsHideChatlistUpdatesRequest{}, r.chatlistsBoolOK)
	r.register(&tl.ChatlistsGetLeaveChatlistSuggestionsRequest{}, r.chatlistsGetLeaveChatlistSuggestions)
	r.register(&tl.ChatlistsLeaveChatlistRequest{}, r.chatlistsEmptyUpdates)
}

func (r *Router) chatlistsBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) chatlistsEmptyUpdates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) foldersEditPeerFolders(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) chatlistsExportChatlistInvite(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsExportChatlistInviteRequest)
	slug := randomHex(8)
	return &tl.ChatlistsExportedChatlistInvite{
		Filter: &tl.DialogFilterChatlist{
			HasMyInvites: true,
			Id:           1,
			Title:        &tl.TextWithEntities{Text: in.Title},
			IncludePeers: in.Peers,
		},
		Invite: &tl.ExportedChatlistInvite{
			Title: in.Title,
			Url:   "https://t.me/addlist/" + slug,
		},
	}, nil
}

func (r *Router) chatlistsEditExportedInvite(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsEditExportedInviteRequest)
	title := ""
	if in.Title != nil {
		title = *in.Title
	}
	return &tl.ExportedChatlistInvite{
		Title: title,
		Url:   "https://t.me/addlist/" + in.Slug,
	}, nil
}

func (r *Router) chatlistsGetExportedInvites(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.ChatlistsExportedInvites{}, nil
}

func (r *Router) chatlistsCheckChatlistInvite(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChatlistsCheckChatlistInviteRequest)
	return &tl.ChatlistsChatlistInvite{
		Title: &tl.TextWithEntities{Text: in.Slug},
	}, nil
}

func (r *Router) chatlistsGetChatlistUpdates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.ChatlistsChatlistUpdates{}, nil
}

func (r *Router) chatlistsGetLeaveChatlistSuggestions(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.PeerClass]{}, nil
}
