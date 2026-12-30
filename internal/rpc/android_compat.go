package rpc

import (
	"context"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerAndroidCompat() {
	r.register(&tl.AndroidMessagesCreateChatRequest{}, r.androidMessagesCreateChat)
	r.register(&tl.AndroidMessagesAddChatUserRequest{}, r.androidMessagesAddChatUser)
	r.register(&tl.AndroidChannelsInviteToChannelRequest{}, r.androidChannelsInviteToChannel)
	r.register(&tl.AndroidMessagesGetMessagesRequest{}, r.androidMessagesGetMessages)
	r.register(&tl.AndroidChannelsGetMessagesRequest{}, r.androidChannelsGetMessages)
	r.register(&tl.AndroidMessagesForwardMessageRequest{}, r.androidMessagesForwardMessage)
	r.register(&tl.AndroidMessagesGetAllChatsRequest{}, r.androidMessagesGetAllChats)
	r.register(&tl.AndroidMessagesUploadMediaRequest{}, r.androidMessagesUploadMedia)
	r.register(&tl.AndroidChannelsEditCreatorRequest{}, r.androidChannelsEditCreator)
	r.register(&tl.AndroidMessagesReportReactionRequest{}, r.messagesBoolOK)
	r.register(&tl.AndroidFoldersDeleteFolderRequest{}, r.androidFoldersDeleteFolder)
	r.register(&tl.AndroidHelpGetAppChangelogRequest{}, r.androidHelpGetAppChangelog)
	r.register(&tl.AndroidUploadGetFileHashesRequest{}, r.uploadEmptyHashes)
	r.register(&tl.AndroidMessagesGetDocumentByHashRequest{}, r.androidMessagesGetDocumentByHash)
	r.register(&tl.AndroidMessagesGetStatsURLRequest{}, r.androidMessagesGetStatsURL)
	r.register(&tl.AndroidPaymentsRequestRecurringPaymentRequest{}, r.messagesEmptyUpdates)
}

func (r *Router) androidMessagesCreateChat(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AndroidMessagesCreateChatRequest)
	return r.messagesCreateChat(ctx, sc, &tl.MessagesCreateChatRequest{
		Users:     in.Users,
		Title:     in.Title,
		TtlPeriod: in.TtlPeriod,
	})
}

func (r *Router) androidMessagesAddChatUser(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AndroidMessagesAddChatUserRequest)
	return r.messagesAddChatUser(ctx, sc, &tl.MessagesAddChatUserRequest{
		ChatId:   in.ChatId,
		UserId:   in.UserId,
		FwdLimit: in.FwdLimit,
	})
}

func (r *Router) androidChannelsInviteToChannel(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AndroidChannelsInviteToChannelRequest)
	return r.channelsInviteToChannel(ctx, sc, &tl.ChannelsInviteToChannelRequest{
		Channel: in.Channel,
		Users:   in.Users,
	})
}

func (r *Router) androidMessagesGetMessages(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AndroidMessagesGetMessagesRequest)
	ids := make([]tl.InputMessageClass, 0, len(in.Id))
	for _, id := range in.Id {
		ids = append(ids, &tl.InputMessageID{Id: id})
	}
	return r.messagesGetMessages(ctx, sc, &tl.MessagesGetMessagesRequest{Id: ids})
}

func (r *Router) androidChannelsGetMessages(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AndroidChannelsGetMessagesRequest)
	ids := make([]tl.InputMessageClass, 0, len(in.Id))
	for _, id := range in.Id {
		ids = append(ids, &tl.InputMessageID{Id: id})
	}
	return r.channelsGetMessages(ctx, sc, &tl.ChannelsGetMessagesRequest{
		Channel: in.Channel,
		Id:      ids,
	})
}

func (r *Router) androidMessagesForwardMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AndroidMessagesForwardMessageRequest)
	return r.messagesForwardMessages(ctx, sc, &tl.MessagesForwardMessagesRequest{
		FromPeer: &tl.InputPeerSelf{},
		Id:       []int32{in.Id},
		RandomId: []int64{in.RandomId},
		ToPeer:   in.Peer,
	})
}

func (r *Router) androidMessagesGetAllChats(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AndroidMessagesGetAllChatsRequest)
	except := make(map[int64]bool, len(in.ExceptIds))
	for _, id := range in.ExceptIds {
		except[id] = true
	}
	dialogs, _ := r.store.GetDialogs(ctx, uid, 200)
	var chatIDs, chIDs []int64
	seenChat := make(map[int64]bool)
	seenChan := make(map[int64]bool)
	for _, d := range dialogs {
		if except[d.PeerID] {
			continue
		}
		if d.PeerType == store.PeerTypeChat && !seenChat[d.PeerID] {
			seenChat[d.PeerID] = true
			chatIDs = append(chatIDs, d.PeerID)
		} else if d.PeerType == store.PeerTypeChannel && !seenChan[d.PeerID] {
			seenChan[d.PeerID] = true
			chIDs = append(chIDs, d.PeerID)
		}
	}
	var out []tl.ChatClass
	if len(chatIDs) > 0 {
		cRows, _ := r.store.GetChatsByIDs(ctx, chatIDs)
		for _, c := range cRows {
			parts, _ := r.store.GetChatParticipants(ctx, c.ID)
			out = append(out, r.chatToTL(c, int32(len(parts)), uid))
		}
	}
	if len(chIDs) > 0 {
		chRows, _ := r.store.GetChannelsByIDs(ctx, chIDs)
		for _, ch := range chRows {
			cnt, _ := r.store.CountChannelParticipants(ctx, ch.ID)
			out = append(out, r.channelToTL(ch, cnt, ch.CreatorID == uid))
		}
	}
	return &tl.MessagesChats{Chats: out}, nil
}

func (r *Router) androidMessagesUploadMedia(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AndroidMessagesUploadMediaRequest)
	return r.messagesEmptyMedia(ctx, sc, &tl.MessagesUploadMediaRequest{
		Peer:  in.Peer,
		Media: in.Media,
	})
}

func (r *Router) androidChannelsEditCreator(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AndroidChannelsEditCreatorRequest)
	var peer tl.InputPeerClass = &tl.InputPeerEmpty{}
	if ic, ok := in.Channel.(*tl.InputChannel); ok {
		peer = &tl.InputPeerChannel{ChannelId: ic.ChannelId, AccessHash: ic.AccessHash}
	}
	return r.messagesEditChatCreator(ctx, sc, &tl.MessagesEditChatCreatorRequest{
		Peer:     peer,
		UserId:   in.UserId,
		Password: in.Password,
	})
}

func (r *Router) androidFoldersDeleteFolder(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AndroidFoldersDeleteFolderRequest)
	_ = r.store.DeleteDialogFilter(ctx, uid, in.FolderId)
	return &tl.Updates{
		Updates: []tl.UpdateClass{&tl.UpdateDialogFilter{Id: in.FolderId}},
		Date:    int32(time.Now().Unix()),
	}, nil
}

func (r *Router) androidHelpGetAppChangelog(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) androidMessagesGetDocumentByHash(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AndroidMessagesGetDocumentByHashRequest)
	return r.messagesGetDocumentByHash(ctx, sc, &tl.MessagesGetDocumentByHashRequest{
		Sha256:   in.Sha256,
		Size:     int64(in.Size),
		MimeType: in.MimeType,
	})
}

func (r *Router) androidMessagesGetStatsURL(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.StatsURL{Url: r.httpBaseURL() + "/stats"}, nil
}
