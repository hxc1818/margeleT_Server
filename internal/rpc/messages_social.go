package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

var mediaRandomSeq atomic.Int64

func (r *Router) registerMessagesSocial() {
	// Reactions (17)
	r.register(&tl.MessagesSendReactionRequest{}, r.messagesSendReaction)
	r.register(&tl.MessagesGetMessagesReactionsRequest{}, r.messagesGetMessagesReactions)
	r.register(&tl.MessagesGetMessageReactionsListRequest{}, r.messagesGetMessageReactionsList)
	r.register(&tl.MessagesSetChatAvailableReactionsRequest{}, r.messagesSetChatAvailableReactions)
	r.register(&tl.MessagesSetDefaultReactionRequest{}, r.messagesSetDefaultReaction)
	r.register(&tl.MessagesReportReactionRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesClearRecentReactionsRequest{}, r.messagesClearRecentReactions)
	r.register(&tl.MessagesGetUnreadReactionsRequest{}, r.messagesEmptyMessages)
	r.register(&tl.MessagesReadReactionsRequest{}, r.messagesEmptyAffectedHistory)
	r.register(&tl.MessagesGetSavedReactionTagsRequest{}, r.messagesGetSavedReactionTags)
	r.register(&tl.MessagesUpdateSavedReactionTagRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesGetDefaultTagReactionsRequest{}, r.messagesGetDefaultTagReactions)
	r.register(&tl.MessagesSendPaidReactionRequest{}, r.messagesSendPaidReaction)
	r.register(&tl.MessagesTogglePaidReactionPrivacyRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesGetPaidReactionPrivacyRequest{}, r.messagesEmptyUpdates)
	r.register(&tl.MessagesDeleteParticipantReactionsRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesDeleteParticipantReactionRequest{}, r.messagesEmptyUpdates)

	// Polls (7)
	r.register(&tl.MessagesSendVoteRequest{}, r.messagesSendVote)
	r.register(&tl.MessagesGetPollResultsRequest{}, r.messagesGetPollResults)
	r.register(&tl.MessagesGetPollVotesRequest{}, r.messagesGetPollVotes)
	r.register(&tl.MessagesAddPollAnswerRequest{}, r.messagesAddPollAnswer)
	r.register(&tl.MessagesDeletePollAnswerRequest{}, r.messagesEmptyUpdates)
	r.register(&tl.MessagesGetUnreadPollVotesRequest{}, r.messagesEmptyMessages)
	r.register(&tl.MessagesReadPollVotesRequest{}, r.messagesEmptyAffectedHistory)

	// Invites & Join Requests (12)
	r.register(&tl.MessagesExportChatInviteRequest{}, r.messagesExportChatInvite)
	r.register(&tl.MessagesCheckChatInviteRequest{}, r.messagesCheckChatInvite)
	r.register(&tl.MessagesImportChatInviteRequest{}, r.messagesImportChatInvite)
	r.register(&tl.MessagesGetExportedChatInvitesRequest{}, r.messagesGetExportedChatInvites)
	r.register(&tl.MessagesGetExportedChatInviteRequest{}, r.messagesGetExportedChatInvite)
	r.register(&tl.MessagesEditExportedChatInviteRequest{}, r.messagesEditExportedChatInvite)
	r.register(&tl.MessagesDeleteRevokedExportedChatInvitesRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesDeleteExportedChatInviteRequest{}, r.messagesDeleteExportedChatInvite)
	r.register(&tl.MessagesGetAdminsWithInvitesRequest{}, r.messagesGetAdminsWithInvites)
	r.register(&tl.MessagesGetChatInviteImportersRequest{}, r.messagesGetChatInviteImporters)
	r.register(&tl.MessagesHideChatJoinRequestRequest{}, r.messagesEmptyUpdates)
	r.register(&tl.MessagesHideAllChatJoinRequestsRequest{}, r.messagesEmptyUpdates)

	// Dialog Filters, Pins & Drafts (11 including upgraded getDialogFilters)
	r.register(&tl.MessagesGetDialogFiltersRequest{}, r.messagesGetDialogFilters)
	r.register(&tl.MessagesUpdateDialogFilterRequest{}, r.messagesUpdateDialogFilter)
	r.register(&tl.MessagesUpdateDialogFiltersOrderRequest{}, r.messagesUpdateDialogFiltersOrder)
	r.register(&tl.MessagesToggleDialogFilterTagsRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesToggleDialogPinRequest{}, r.messagesToggleDialogPin)
	r.register(&tl.MessagesReorderPinnedDialogsRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesMarkDialogUnreadRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesGetDialogUnreadMarksRequest{}, r.messagesGetDialogUnreadMarks)
	r.register(&tl.MessagesSaveDraftRequest{}, r.messagesSaveDraft)
	r.register(&tl.MessagesGetAllDraftsRequest{}, r.messagesEmptyUpdates)
	r.register(&tl.MessagesClearAllDraftsRequest{}, r.messagesClearAllDrafts)

	// Forum Topics (7)
	r.register(&tl.MessagesCreateForumTopicRequest{}, r.messagesCreateForumTopic)
	r.register(&tl.MessagesEditForumTopicRequest{}, r.messagesEmptyUpdates)
	r.register(&tl.MessagesGetForumTopicsRequest{}, r.messagesGetForumTopics)
	r.register(&tl.MessagesGetForumTopicsByIDRequest{}, r.messagesGetForumTopicsByID)
	r.register(&tl.MessagesUpdatePinnedForumTopicRequest{}, r.messagesEmptyUpdates)
	r.register(&tl.MessagesReorderPinnedForumTopicsRequest{}, r.messagesEmptyUpdates)
	r.register(&tl.MessagesDeleteTopicHistoryRequest{}, r.messagesDeleteTopicHistory)

	// Scheduled, MultiMedia, Pins & Chat Mgmt (16)
	r.register(&tl.MessagesSendMultiMediaRequest{}, r.messagesSendMultiMedia)
	r.register(&tl.MessagesGetScheduledHistoryRequest{}, r.messagesGetScheduledHistory)
	r.register(&tl.MessagesGetScheduledMessagesRequest{}, r.messagesGetScheduledMessages)
	r.register(&tl.MessagesSendScheduledMessagesRequest{}, r.messagesEmptyUpdates)
	r.register(&tl.MessagesDeleteScheduledMessagesRequest{}, r.messagesEmptyUpdates)
	r.register(&tl.MessagesUpdatePinnedMessageRequest{}, r.messagesUpdatePinnedMessage)
	r.register(&tl.MessagesUnpinAllMessagesRequest{}, r.messagesEmptyAffectedHistory)
	r.register(&tl.MessagesEditChatPhotoRequest{}, r.messagesEditChatPhoto)
	r.register(&tl.MessagesEditChatAdminRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesMigrateChatRequest{}, r.messagesMigrateChat)
	r.register(&tl.MessagesEditChatAboutRequest{}, r.messagesEditChatAbout)
	r.register(&tl.MessagesEditChatDefaultBannedRightsRequest{}, r.messagesEmptyUpdates)
	r.register(&tl.MessagesDeleteChatRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesEditChatCreatorRequest{}, r.messagesEmptyUpdates)
	r.register(&tl.MessagesGetFutureChatCreatorAfterLeaveRequest{}, r.messagesGetFutureChatCreatorAfterLeave)
	r.register(&tl.MessagesEditChatParticipantRankRequest{}, r.messagesEmptyUpdates)

	// AI & Transcription (10)
	r.register(&tl.MessagesTranslateTextRequest{}, r.messagesTranslateText)
	r.register(&tl.MessagesTranslateRichMessageRequest{}, r.messagesTranslateRichMessage)
	r.register(&tl.MessagesComposeMessageWithAIRequest{}, r.messagesComposeMessageWithAI)
	r.register(&tl.MessagesComposeRichMessageWithAIRequest{}, r.messagesComposeRichMessageWithAI)
	r.register(&tl.MessagesSummarizeTextRequest{}, r.messagesSummarizeText)
	r.register(&tl.MessagesTranscribeAudioRequest{}, r.messagesTranscribeAudio)
	r.register(&tl.MessagesTranscribeAudioFileRequest{}, r.messagesTranscribeAudioFile)
	r.register(&tl.MessagesRateTranscribedAudioRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesGetTranscriptionLangsRequest{}, r.messagesGetTranscriptionLangs)
	r.register(&tl.MessagesGetTranscriptionModelsRequest{}, r.messagesGetTranscriptionModels)
}

func reactionToKey(rx tl.ReactionClass) string {
	switch v := rx.(type) {
	case *tl.ReactionEmoji:
		return v.Emoticon
	case *tl.ReactionCustomEmoji:
		return fmt.Sprintf("custom:%d", v.DocumentId)
	case *tl.ReactionPaid:
		return "paid"
	default:
		return ""
	}
}

func keyToTLReaction(k string) tl.ReactionClass {
	if k == "paid" {
		return &tl.ReactionPaid{}
	}
	if strings.HasPrefix(k, "custom:") {
		var id int64
		_, _ = fmt.Sscanf(k, "custom:%d", &id)
		return &tl.ReactionCustomEmoji{DocumentId: id}
	}
	return &tl.ReactionEmoji{Emoticon: k}
}

func (r *Router) buildMessageReactions(ctx context.Context, pt int16, pid int64, msgID int32, viewerID int64) tl.MessageReactionsClass {
	rows, _ := r.store.GetMessageReactions(ctx, pt, pid, msgID, viewerID)
	counts := make([]tl.ReactionCountClass, 0, len(rows))
	for i, row := range rows {
		var order *int32
		if row.Chosen {
			order = tl.Ptr(int32(i))
		}
		counts = append(counts, &tl.ReactionCount{
			ChosenOrder: order,
			Reaction:    keyToTLReaction(row.Reaction),
			Count:       row.Count,
		})
	}
	return &tl.MessageReactions{
		CanSeeList: true,
		Results:    counts,
	}
}

func (r *Router) messagesSendReaction(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSendReactionRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rx := ""
	if in.Reaction != nil && len(*in.Reaction) > 0 {
		rx = reactionToKey((*in.Reaction)[0])
	}
	_ = r.store.SetReaction(ctx, pt, pid, in.MsgId, uid, rx)
	tlRx := r.buildMessageReactions(ctx, pt, pid, in.MsgId, uid)
	upd := &tl.UpdateMessageReactions{
		Peer:      peerToTL(pt, pid),
		MsgId:     in.MsgId,
		Reactions: tlRx,
	}
	now := int32(time.Now().Unix())
	if r.bus != nil && pt == store.PeerTypeUser && pid != uid {
		r.bus.PublishToUser(pid, 0, &tl.Updates{
			Updates: []tl.UpdateClass{&tl.UpdateMessageReactions{
				Peer:      &tl.PeerUser{UserId: uid},
				MsgId:     in.MsgId,
				Reactions: r.buildMessageReactions(ctx, pt, pid, in.MsgId, pid),
			}},
			Date: now,
		})
	}
	return &tl.Updates{Updates: []tl.UpdateClass{upd}, Date: now}, nil
}

func (r *Router) messagesGetMessagesReactions(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetMessagesReactionsRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	upds := make([]tl.UpdateClass, 0, len(in.Id))
	for _, mid := range in.Id {
		upds = append(upds, &tl.UpdateMessageReactions{
			Peer:      peerToTL(pt, pid),
			MsgId:     mid,
			Reactions: r.buildMessageReactions(ctx, pt, pid, mid, uid),
		})
	}
	return &tl.Updates{Updates: upds, Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesGetMessageReactionsList(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetMessageReactionsListRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.GetMessageReactions(ctx, pt, pid, in.Id, uid)
	var total int32
	for _, row := range rows {
		total += row.Count
	}
	return &tl.MessagesMessageReactionsList{Count: total}, nil
}

func (r *Router) messagesSetChatAvailableReactions(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSetChatAvailableReactionsRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err == nil {
		_ = r.store.SetKV(ctx, uid, "chat_reactions", fmt.Sprintf("%d:%d", pt, pid), map[string]any{"updated": true})
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesSetDefaultReaction(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSetDefaultReactionRequest)
	_ = r.store.SetKV(ctx, uid, "settings", "default_reaction", map[string]string{"reaction": reactionToKey(in.Reaction)})
	return tl.FromBool(true), nil
}

func (r *Router) messagesClearRecentReactions(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	_ = r.store.DeleteKV(ctx, uid, "settings", "recent_reactions")
	return tl.FromBool(true), nil
}

func (r *Router) messagesGetSavedReactionTags(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesSavedReactionTags{Hash: 1}, nil
}

func (r *Router) messagesGetDefaultTagReactions(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesReactions{
		Hash: 1,
		Reactions: []tl.ReactionClass{
			&tl.ReactionEmoji{Emoticon: "❤️"},
			&tl.ReactionEmoji{Emoticon: "👍"},
			&tl.ReactionEmoji{Emoticon: "🔥"},
		},
	}, nil
}

func (r *Router) messagesSendPaidReaction(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSendPaidReactionRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	_ = r.store.SetReaction(ctx, pt, pid, in.MsgId, uid, "paid")
	return &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdateMessageReactions{
				Peer:      peerToTL(pt, pid),
				MsgId:     in.MsgId,
				Reactions: r.buildMessageReactions(ctx, pt, pid, in.MsgId, uid),
			},
		},
		Date: int32(time.Now().Unix()),
	}, nil
}

func (r *Router) messagesSendVote(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSendVoteRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	opts := make([]string, 0, len(in.Options))
	for _, o := range in.Options {
		opts = append(opts, string(o))
	}
	pollID := int64(pt)<<48 | (pid << 24) | int64(in.MsgId)
	_ = r.store.VotePoll(ctx, pollID, uid, opts)
	voters := make([]tl.PollAnswerVotersClass, 0, len(in.Options))
	for _, o := range in.Options {
		voters = append(voters, &tl.PollAnswerVoters{Chosen: true, Option: o, Voters: tl.Ptr(int32(1))})
	}
	return &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdateMessagePoll{
				Peer:    peerToTL(pt, pid),
				MsgId:   tl.Ptr(in.MsgId),
				PollId:  pollID,
				Results: &tl.PollResults{Results: &voters, TotalVoters: tl.Ptr(int32(1))},
			},
		},
		Date: int32(time.Now().Unix()),
	}, nil
}

func (r *Router) messagesGetPollResults(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetPollResultsRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	pollID := int64(pt)<<48 | (pid << 24) | int64(in.MsgId)
	return &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdateMessagePoll{
				Peer:    peerToTL(pt, pid),
				MsgId:   tl.Ptr(in.MsgId),
				PollId:  pollID,
				Results: &tl.PollResults{TotalVoters: tl.Ptr(int32(0))},
			},
		},
		Date: int32(time.Now().Unix()),
	}, nil
}

func (r *Router) messagesGetPollVotes(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesVotesList{}, nil
}

func (r *Router) messagesAddPollAnswer(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesAddPollAnswerRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	pollID := int64(pt)<<48 | (pid << 24) | int64(in.MsgId)
	return &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdateMessagePoll{
				Peer:    peerToTL(pt, pid),
				MsgId:   tl.Ptr(in.MsgId),
				PollId:  pollID,
				Results: &tl.PollResults{TotalVoters: tl.Ptr(int32(0))},
			},
		},
		Date: int32(time.Now().Unix()),
	}, nil
}

func inviteRowToTL(row *store.ChatInviteRow) *tl.ChatInviteExported {
	var exp *int32
	if row.ExpireDate != nil {
		exp = tl.Ptr(int32(row.ExpireDate.Unix()))
	}
	var limit *int32
	if row.UsageLimit > 0 {
		limit = tl.Ptr(row.UsageLimit)
	}
	var title *string
	if row.Title != "" {
		title = tl.Ptr(row.Title)
	}
	return &tl.ChatInviteExported{
		Revoked:       row.Revoked,
		Permanent:     row.Permanent,
		RequestNeeded: row.RequestNeeded,
		Link:          row.Link,
		AdminId:       row.AdminID,
		Date:          int32(row.CreatedAt.Unix()),
		ExpireDate:    exp,
		UsageLimit:    limit,
		Usage:         tl.Ptr(row.UsageCount),
		Title:         title,
	}
}

func (r *Router) messagesExportChatInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesExportChatInviteRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	var exp *time.Time
	if in.ExpireDate != nil && *in.ExpireDate > 0 {
		t := time.Unix(int64(*in.ExpireDate), 0)
		exp = &t
	}
	var limit int32
	if in.UsageLimit != nil {
		limit = *in.UsageLimit
	}
	title := ""
	if in.Title != nil {
		title = *in.Title
	}
	link := "https://t.me/+" + randomHex(8)
	row, err := r.store.CreateChatInvite(ctx, link, pt, pid, uid, title, exp, limit, in.RequestNeeded, in.LegacyRevokePermanent)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INVITE_CREATE_FAILED"}
	}
	return inviteRowToTL(row), nil
}

func normalizeInviteLink(hash string) string {
	if strings.HasPrefix(hash, "http://") || strings.HasPrefix(hash, "https://") {
		return hash
	}
	return "https://t.me/+" + strings.TrimPrefix(hash, "+")
}

func (r *Router) messagesCheckChatInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesCheckChatInviteRequest)
	row, _ := r.store.GetChatInvite(ctx, normalizeInviteLink(in.Hash))
	if row == nil {
		row, _ = r.store.GetChatInvite(ctx, in.Hash)
	}
	if row == nil {
		return nil, &session.RPCError{Code: 400, Message: "INVITE_HASH_INVALID"}
	}
	if row.Revoked {
		return nil, &session.RPCError{Code: 400, Message: "INVITE_HASH_EXPIRED"}
	}
	title := row.Title
	var isChannel, isMegagroup, isBroadcast bool
	var count int32 = 1
	if row.PeerType == store.PeerTypeChannel {
		if ch, _ := r.store.GetChannel(ctx, row.PeerID); ch != nil {
			if title == "" {
				title = ch.Title
			}
			isChannel = true
			isMegagroup = ch.Megagroup
			isBroadcast = ch.Broadcast
			count, _ = r.store.CountChannelParticipants(ctx, ch.ID)
		}
	} else if row.PeerType == store.PeerTypeChat {
		if c, _ := r.store.GetChat(ctx, row.PeerID); c != nil {
			if title == "" {
				title = c.Title
			}
			parts, _ := r.store.GetChatParticipants(ctx, c.ID)
			count = int32(len(parts))
		}
	}
	if title == "" {
		title = "Invited Chat"
	}
	return &tl.ChatInvite{
		Channel:           isChannel,
		Broadcast:         isBroadcast,
		Megagroup:         isMegagroup,
		RequestNeeded:     row.RequestNeeded,
		Title:             title,
		Photo:             &tl.PhotoEmpty{Id: 0},
		ParticipantsCount: count,
		Color:             1,
	}, nil
}

func (r *Router) messagesImportChatInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesImportChatInviteRequest)
	row, _ := r.store.GetChatInvite(ctx, normalizeInviteLink(in.Hash))
	if row == nil {
		row, _ = r.store.GetChatInvite(ctx, in.Hash)
	}
	if row == nil || row.Revoked {
		return nil, &session.RPCError{Code: 400, Message: "INVITE_HASH_INVALID"}
	}
	now := int32(time.Now().Unix())
	var chats []tl.ChatClass
	if row.PeerType == store.PeerTypeChannel {
		_ = r.store.JoinChannel(ctx, row.PeerID, uid, row.AdminID)
		if ch, _ := r.store.GetChannel(ctx, row.PeerID); ch != nil {
			cnt, _ := r.store.CountChannelParticipants(ctx, ch.ID)
			chats = append(chats, r.channelToTL(ch, cnt, ch.CreatorID == uid))
		}
	} else if row.PeerType == store.PeerTypeChat {
		_ = r.store.AddChatUser(ctx, row.PeerID, uid, row.AdminID)
		if c, _ := r.store.GetChat(ctx, row.PeerID); c != nil {
			parts, _ := r.store.GetChatParticipants(ctx, c.ID)
			chats = append(chats, r.chatToTL(c, int32(len(parts))))
		}
	}
	return &tl.MessagesChatInviteJoinResultOk{
		Updates: &tl.Updates{Chats: chats, Date: now},
	}, nil
}

func (r *Router) messagesGetExportedChatInvites(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetExportedChatInvitesRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListChatInvites(ctx, pt, pid, in.Revoked)
	out := make([]tl.ExportedChatInviteClass, 0, len(rows))
	for i := range rows {
		out = append(out, inviteRowToTL(&rows[i]))
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.MessagesExportedChatInvites{
		Count:   int32(len(out)),
		Invites: out,
		Users:   []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) messagesGetExportedChatInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetExportedChatInviteRequest)
	row, _ := r.store.GetChatInvite(ctx, in.Link)
	if row == nil {
		return nil, &session.RPCError{Code: 400, Message: "INVITE_HASH_INVALID"}
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.MessagesExportedChatInvite{
		Invite: inviteRowToTL(row),
		Users:  []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) messagesEditExportedChatInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesEditExportedChatInviteRequest)
	var row *store.ChatInviteRow
	if in.Revoked {
		row, _ = r.store.RevokeChatInvite(ctx, in.Link)
	} else {
		row, _ = r.store.GetChatInvite(ctx, in.Link)
	}
	if row == nil {
		return nil, &session.RPCError{Code: 400, Message: "INVITE_HASH_INVALID"}
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.MessagesExportedChatInvite{
		Invite: inviteRowToTL(row),
		Users:  []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) messagesDeleteExportedChatInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesDeleteExportedChatInviteRequest)
	_ = r.store.DeleteChatInvite(ctx, in.Link)
	return tl.FromBool(true), nil
}

func (r *Router) messagesGetAdminsWithInvites(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetAdminsWithInvitesRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	rows, _ := r.store.ListChatInvites(ctx, pt, pid, false)
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.MessagesChatAdminsWithInvites{
		Admins: []tl.ChatAdminWithInvitesClass{
			&tl.ChatAdminWithInvites{AdminId: uid, InvitesCount: int32(len(rows))},
		},
		Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) messagesGetChatInviteImporters(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesChatInviteImporters{}, nil
}

func (r *Router) messagesGetDialogFilters(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListDialogFilters(ctx, uid)
	filters := make([]tl.DialogFilterClass, 0, len(rows)+1)
	filters = append(filters, &tl.DialogFilterDefault{})
	for _, row := range rows {
		var saved struct {
			Title string `json:"title"`
		}
		_ = json.Unmarshal(row.DataJSON, &saved)
		title := row.Title
		if title == "" {
			title = saved.Title
		}
		if title == "" {
			title = fmt.Sprintf("Folder %d", row.FilterID)
		}
		filters = append(filters, &tl.DialogFilter{
			Id:       row.FilterID,
			Title:    &tl.TextWithEntities{Text: title},
			Contacts: true,
		})
	}
	return &tl.MessagesDialogFilters{Filters: filters}, nil
}

func (r *Router) messagesUpdateDialogFilter(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesUpdateDialogFilterRequest)
	if in.Filter == nil {
		_ = r.store.DeleteDialogFilter(ctx, uid, in.Id)
		return tl.FromBool(true), nil
	}
	title := fmt.Sprintf("Folder %d", in.Id)
	switch f := in.Filter.(type) {
	case *tl.DialogFilter:
		if tw, ok := f.Title.(*tl.TextWithEntities); ok && tw.Text != "" {
			title = tw.Text
		}
	case *tl.DialogFilterChatlist:
		if tw, ok := f.Title.(*tl.TextWithEntities); ok && tw.Text != "" {
			title = tw.Text
		}
	}
	_ = r.store.UpsertDialogFilter(ctx, uid, in.Id, title, map[string]any{"title": title, "id": in.Id})
	if r.bus != nil {
		r.bus.PublishToUser(uid, sc.AuthKeyID, &tl.UpdateShort{
			Update: &tl.UpdateDialogFilter{Id: in.Id, Filter: in.Filter},
			Date:   int32(time.Now().Unix()),
		})
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesUpdateDialogFiltersOrder(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesUpdateDialogFiltersOrderRequest)
	_ = r.store.ReorderDialogFilters(ctx, uid, in.Order)
	return tl.FromBool(true), nil
}

func (r *Router) messagesToggleDialogPin(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesToggleDialogPinRequest)
	if idp, ok := in.Peer.(*tl.InputDialogPeer); ok {
		pt, pid, err := resolveInputPeer(sc, idp.Peer)
		if err == nil {
			_ = r.store.ToggleDialogPin(ctx, uid, pt, pid, in.Pinned)
		}
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesGetDialogUnreadMarks(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.DialogPeerClass]{}, nil
}

func (r *Router) messagesSaveDraft(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSaveDraftRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err == nil {
		_ = r.store.SaveDraft(ctx, uid, pt, pid, in.Message)
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesClearAllDrafts(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	_ = r.store.ClearAllDrafts(ctx, uid)
	return tl.FromBool(true), nil
}

func forumTopicRowToTL(row store.ForumTopicRow) *tl.ForumTopic {
	var emojiID *int64
	if row.IconEmojiID != 0 {
		emojiID = tl.Ptr(row.IconEmojiID)
	}
	return &tl.ForumTopic{
		My:             true,
		Closed:         row.Closed,
		Pinned:         row.Pinned,
		Hidden:         row.Hidden,
		Id:             row.TopicID,
		Date:           int32(row.Date.Unix()),
		Peer:           &tl.PeerChannel{ChannelId: row.ChannelID},
		Title:          row.Title,
		IconColor:      row.IconColor,
		IconEmojiId:    emojiID,
		TopMessage:     row.TopMessage,
		FromId:         &tl.PeerUser{UserId: row.CreatorID},
		NotifySettings: defaultNotifySettings(),
	}
}

func (r *Router) messagesCreateForumTopic(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesCreateForumTopicRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil || pt != store.PeerTypeChannel {
		return nil, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
	}
	var iconColor int32
	if in.IconColor != nil {
		iconColor = *in.IconColor
	}
	var emojiID int64
	if in.IconEmojiId != nil {
		emojiID = *in.IconEmojiId
	}
	row, err := r.store.CreateForumTopic(ctx, pid, uid, in.Title, iconColor, emojiID)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "TOPIC_CREATE_FAILED"}
	}
	now := int32(time.Now().Unix())
	return &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdateMessageID{Id: row.TopicID, RandomId: in.RandomId},
		},
		Date: now,
	}, nil
}

func (r *Router) messagesGetForumTopics(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetForumTopicsRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil || pt != store.PeerTypeChannel {
		return nil, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
	}
	limit := int(in.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, _ := r.store.ListForumTopics(ctx, pid, limit)
	topics := make([]tl.ForumTopicClass, 0, len(rows))
	for _, row := range rows {
		if in.Q != nil && *in.Q != "" && !strings.Contains(strings.ToLower(row.Title), strings.ToLower(*in.Q)) {
			continue
		}
		topics = append(topics, forumTopicRowToTL(row))
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	var chats []tl.ChatClass
	if ch, _ := r.store.GetChannel(ctx, pid); ch != nil {
		cnt, _ := r.store.CountChannelParticipants(ctx, pid)
		chats = append(chats, r.channelToTL(ch, cnt, ch.CreatorID == uid))
	}
	return &tl.MessagesForumTopics{
		Count:  int32(len(topics)),
		Topics: topics,
		Chats:  chats,
		Users:  []tl.UserClass{r.userToTL(ctx, u, uid)},
		Pts:    1,
	}, nil
}

func (r *Router) messagesGetForumTopicsByID(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetForumTopicsByIDRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil || pt != store.PeerTypeChannel {
		return nil, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
	}
	want := map[int32]bool{}
	for _, id := range in.Topics {
		want[id] = true
	}
	rows, _ := r.store.ListForumTopics(ctx, pid, 200)
	topics := make([]tl.ForumTopicClass, 0, len(rows))
	for _, row := range rows {
		if want[row.TopicID] {
			topics = append(topics, forumTopicRowToTL(row))
		}
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.MessagesForumTopics{
		Count:  int32(len(topics)),
		Topics: topics,
		Users:  []tl.UserClass{r.userToTL(ctx, u, uid)},
		Pts:    1,
	}, nil
}

func (r *Router) messagesDeleteTopicHistory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesDeleteTopicHistoryRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	if pt == store.PeerTypeChannel {
		pts, _ := r.store.DeleteChannelMessages(ctx, pid, []int32{in.TopMsgId})
		return &tl.MessagesAffectedHistory{Pts: pts, PtsCount: 1, Offset: 0}, nil
	}
	return &tl.MessagesAffectedHistory{Pts: 1, PtsCount: 0, Offset: 0}, nil
}

func (r *Router) messagesSendMultiMedia(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSendMultiMediaRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	replyTo := extractReplyToMsgID(in.ReplyTo)
	allUpdates := make([]tl.UpdateClass, 0, len(in.MultiMedia)*2)
	var users []tl.UserClass
	var chats []tl.ChatClass
	now := int32(time.Now().Unix())
	for _, item := range in.MultiMedia {
		sm, ok := item.(*tl.InputSingleMedia)
		if !ok {
			continue
		}
		res, err := r.deliverMessage(ctx, sc, uid, pt, pid, sm.RandomId, sm.Message, "media", nil, replyTo)
		if err != nil {
			continue
		}
		if u, ok := res.(*tl.Updates); ok {
			allUpdates = append(allUpdates, u.Updates...)
			if len(users) == 0 {
				users = u.Users
			}
			if len(chats) == 0 {
				chats = u.Chats
			}
		}
	}
	return &tl.Updates{
		Updates: allUpdates,
		Users:   users,
		Chats:   chats,
		Date:    now,
	}, nil
}

func (r *Router) messagesGetScheduledHistory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetScheduledHistoryRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListScheduledMessages(ctx, uid, pt, pid)
	msgs := make([]tl.MessageClass, 0, len(rows))
	for _, row := range rows {
		msgs = append(msgs, r.messageRowToTL(row))
	}
	users, chats := r.collectPeersForMessages(ctx, uid, rows, nil, nil)
	return &tl.MessagesMessages{Messages: msgs, Chats: chats, Users: users}, nil
}

func (r *Router) messagesGetScheduledMessages(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetScheduledMessagesRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListScheduledMessages(ctx, uid, pt, pid)
	want := map[int32]bool{}
	for _, id := range in.Id {
		want[id] = true
	}
	msgs := make([]tl.MessageClass, 0, len(rows))
	for _, row := range rows {
		if want[row.MsgID] {
			msgs = append(msgs, r.messageRowToTL(row))
		}
	}
	users, chats := r.collectPeersForMessages(ctx, uid, rows, nil, nil)
	return &tl.MessagesMessages{Messages: msgs, Chats: chats, Users: users}, nil
}

func (r *Router) messagesUpdatePinnedMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesUpdatePinnedMessageRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	_ = r.store.SetKV(ctx, uid, "pinned_msg", fmt.Sprintf("%d:%d", pt, pid), map[string]any{"msg_id": in.Id, "pinned": !in.Unpin})
	return &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdatePinnedMessages{
				Pinned:   !in.Unpin,
				Peer:     peerToTL(pt, pid),
				Messages: []int32{in.Id},
				Pts:      1,
				PtsCount: 1,
			},
		},
		Date: int32(time.Now().Unix()),
	}, nil
}

func (r *Router) messagesEditChatPhoto(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesEditChatPhotoRequest)
	c, _ := r.store.GetChat(ctx, in.ChatId)
	var chats []tl.ChatClass
	if c != nil {
		parts, _ := r.store.GetChatParticipants(ctx, c.ID)
		chats = append(chats, r.chatToTL(c, int32(len(parts))))
	}
	return &tl.Updates{
		Updates: []tl.UpdateClass{&tl.UpdateChat{ChatId: in.ChatId}},
		Chats:   chats,
		Date:    int32(time.Now().Unix()),
	}, nil
}

func (r *Router) messagesMigrateChat(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesMigrateChatRequest)
	c, _ := r.store.GetChat(ctx, in.ChatId)
	title := "Migrated Group"
	if c != nil {
		title = c.Title
	}
	ch, err := r.store.CreateChannel(ctx, uid, title, "", false, true, false)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "MIGRATE_FAILED"}
	}
	parts, _ := r.store.GetChatParticipants(ctx, in.ChatId)
	for _, p := range parts {
		_ = r.store.JoinChannel(ctx, ch.ID, p.UserID, uid)
	}
	return &tl.Updates{
		Chats: []tl.ChatClass{r.channelToTL(ch, int32(len(parts)+1), true)},
		Date:  int32(time.Now().Unix()),
	}, nil
}

func (r *Router) messagesEditChatAbout(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesEditChatAboutRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err == nil && pt == store.PeerTypeChannel {
		_ = r.store.UpdateChannelField(ctx, pid, "about = $2", in.About)
	} else if err == nil {
		_ = r.store.SetKV(ctx, uid, "chat_about", fmt.Sprintf("%d:%d", pt, pid), in.About)
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesGetFutureChatCreatorAfterLeave(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return r.userToTL(ctx, u, uid), nil
}

func (r *Router) messagesTranslateText(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesTranslateTextRequest)
	var sources []string
	if in.Text != nil {
		for _, tw := range *in.Text {
			if t, ok := tw.(*tl.TextWithEntities); ok {
				sources = append(sources, t.Text)
			}
		}
	}
	if len(sources) == 0 && in.Id != nil {
		rows, _ := r.store.GetMessagesByIDs(ctx, uid, *in.Id)
		for _, row := range rows {
			sources = append(sources, row.Message)
		}
	}
	out := make([]tl.TextWithEntitiesClass, 0, len(sources))
	for _, s := range sources {
		tr, _ := r.ai.Translate(ctx, s, in.ToLang)
		out = append(out, &tl.TextWithEntities{Text: tr})
	}
	return &tl.MessagesTranslateResult{Result: out}, nil
}

func extractInputRichText(m tl.InputRichMessageClass) string {
	switch v := m.(type) {
	case *tl.InputRichMessageHTML:
		return v.Html
	case *tl.InputRichMessageMarkdown:
		return v.Markdown
	default:
		return ""
	}
}

func (r *Router) messagesTranslateRichMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesTranslateRichMessageRequest)
	var out []tl.RichMessageClass
	if in.Text != nil {
		for _, item := range *in.Text {
			txt := extractInputRichText(item)
			tr, _ := r.ai.Translate(ctx, txt, in.ToLang)
			_ = tr
			out = append(out, &tl.RichMessage{})
		}
	}
	if len(out) == 0 {
		out = append(out, &tl.RichMessage{})
	}
	return &tl.MessagesTranslatedRichMessage{Result: out}, nil
}

func extractAITonePrompt(tone tl.InputAiComposeToneClass) string {
	switch t := tone.(type) {
	case *tl.InputAiComposeToneDefault:
		return t.Tone
	case *tl.InputAiComposeToneSlug:
		return t.Slug
	case *tl.InputAiComposeToneSingleUse:
		return t.CustomPrompt
	default:
		return "natural"
	}
}

func (r *Router) messagesComposeMessageWithAI(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesComposeMessageWithAIRequest)
	src := ""
	if tw, ok := in.Text.(*tl.TextWithEntities); ok {
		src = tw.Text
	}
	prompt := extractAITonePrompt(in.Tone)
	if in.TranslateToLang != nil && *in.TranslateToLang != "" {
		prompt = fmt.Sprintf("%s; translate to %s", prompt, *in.TranslateToLang)
	}
	composed, _ := r.ai.Compose(ctx, prompt, src)
	return &tl.MessagesComposedMessageWithAI{
		ResultText: &tl.TextWithEntities{Text: composed},
	}, nil
}

func (r *Router) messagesComposeRichMessageWithAI(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesComposeRichMessageWithAIRequest)
	_, _ = r.ai.Compose(ctx, extractAITonePrompt(in.Tone), extractInputRichText(in.Text))
	return &tl.MessagesComposedRichMessageWithAI{Result: &tl.RichMessage{}}, nil
}

func (r *Router) messagesSummarizeText(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSummarizeTextRequest)
	rows, _ := r.store.GetMessagesByIDs(ctx, uid, []int32{in.Id})
	src := ""
	if len(rows) > 0 {
		src = rows[0].Message
	}
	out, _ := r.ai.Compose(ctx, "concise summary", src)
	return &tl.TextWithEntities{Text: out}, nil
}

func (r *Router) messagesTranscribeAudio(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	txt, _ := r.ai.Transcribe(ctx, "voice.ogg", nil)
	return &tl.MessagesTranscribedAudio{
		TranscriptionId: mediaRandomSeq.Add(1),
		Text:            txt,
	}, nil
}

func (r *Router) messagesTranscribeAudioFile(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesTranscribeAudioFileRequest)
	name := "audio.ogg"
	if f, ok := in.File.(*tl.InputFile); ok && f.Name != "" {
		name = f.Name
	}
	txt, _ := r.ai.Transcribe(ctx, name, nil)
	return &tl.MessagesTranscribedAudio{
		TranscriptionId: mediaRandomSeq.Add(1),
		Text:            txt,
	}, nil
}

func (r *Router) messagesGetTranscriptionLangs(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorString{Items: []string{"en", "zh", "ru", "es", "fr", "de", "ja", "ko"}}, nil
}

func (r *Router) messagesGetTranscriptionModels(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.TranscriptionModelClass]{}, nil
}
