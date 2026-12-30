package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerChannels() {
	r.register(&tl.ChannelsReadHistoryRequest{}, r.channelsReadHistory)
	r.register(&tl.ChannelsDeleteMessagesRequest{}, r.channelsDeleteMessages)
	r.register(&tl.ChannelsReportSpamRequest{}, r.channelsReportSpam)
	r.register(&tl.ChannelsGetMessagesRequest{}, r.channelsGetMessages)
	r.register(&tl.ChannelsGetParticipantsRequest{}, r.channelsGetParticipants)
	r.register(&tl.ChannelsGetParticipantRequest{}, r.channelsGetParticipant)
	r.register(&tl.ChannelsGetChannelsRequest{}, r.channelsGetChannels)
	r.register(&tl.ChannelsGetFullChannelRequest{}, r.channelsGetFullChannel)
	r.register(&tl.ChannelsCreateChannelRequest{}, r.channelsCreateChannel)
	r.register(&tl.ChannelsEditAdminRequest{}, r.channelsEditAdmin)
	r.register(&tl.ChannelsEditTitleRequest{}, r.channelsEditTitle)
	r.register(&tl.ChannelsEditPhotoRequest{}, r.channelsEditPhoto)
	r.register(&tl.ChannelsCheckUsernameRequest{}, r.channelsCheckUsername)
	r.register(&tl.ChannelsUpdateUsernameRequest{}, r.channelsUpdateUsername)
	r.register(&tl.ChannelsJoinChannelRequest{}, r.channelsJoinChannel)
	r.register(&tl.ChannelsLeaveChannelRequest{}, r.channelsLeaveChannel)
	r.register(&tl.ChannelsInviteToChannelRequest{}, r.channelsInviteToChannel)
	r.register(&tl.ChannelsDeleteChannelRequest{}, r.channelsDeleteChannel)
	r.register(&tl.ChannelsExportMessageLinkRequest{}, r.channelsExportMessageLink)
	r.register(&tl.ChannelsToggleSignaturesRequest{}, r.channelsToggleSignatures)
	r.register(&tl.ChannelsGetAdminedPublicChannelsRequest{}, r.channelsGetAdminedPublicChannels)
	r.register(&tl.ChannelsEditBannedRequest{}, r.channelsEditBanned)
	r.register(&tl.ChannelsGetAdminLogRequest{}, r.channelsGetAdminLog)
	r.register(&tl.ChannelsSetStickersRequest{}, r.channelsSetStickers)
	r.register(&tl.ChannelsReadMessageContentsRequest{}, r.channelsReadMessageContents)
	r.register(&tl.ChannelsDeleteHistoryRequest{}, r.channelsDeleteHistory)
	r.register(&tl.ChannelsTogglePreHistoryHiddenRequest{}, r.channelsToggleBoolField("prehistory_hidden = $2"))
	r.register(&tl.ChannelsGetLeftChannelsRequest{}, r.channelsGetLeftChannels)
	r.register(&tl.ChannelsGetGroupsForDiscussionRequest{}, r.channelsGetGroupsForDiscussion)
	r.register(&tl.ChannelsSetDiscussionGroupRequest{}, r.channelsSetDiscussionGroup)
	r.register(&tl.ChannelsEditLocationRequest{}, r.channelsEditLocation)
	r.register(&tl.ChannelsToggleSlowModeRequest{}, r.channelsToggleSlowMode)
	r.register(&tl.ChannelsGetInactiveChannelsRequest{}, r.channelsGetInactiveChannels)
	r.register(&tl.ChannelsConvertToGigagroupRequest{}, r.channelsConvertToGigagroup)
	r.register(&tl.ChannelsGetSendAsRequest{}, r.channelsGetSendAs)
	r.register(&tl.ChannelsDeleteParticipantHistoryRequest{}, r.channelsDeleteParticipantHistory)
	r.register(&tl.ChannelsToggleJoinToSendRequest{}, r.channelsToggleBoolField("join_to_send = $2"))
	r.register(&tl.ChannelsToggleJoinRequestRequest{}, r.channelsToggleJoinRequest)
	r.register(&tl.ChannelsReorderUsernamesRequest{}, r.channelsReorderUsernames)
	r.register(&tl.ChannelsToggleUsernameRequest{}, r.channelsToggleUsername)
	r.register(&tl.ChannelsDeactivateAllUsernamesRequest{}, r.channelsDeactivateAllUsernames)
	r.register(&tl.ChannelsToggleForumRequest{}, r.channelsToggleForum)
	r.register(&tl.ChannelsToggleAntiSpamRequest{}, r.channelsToggleBoolField("antispam = $2"))
	r.register(&tl.ChannelsReportAntiSpamFalsePositiveRequest{}, r.channelsBoolOK)
	r.register(&tl.ChannelsToggleParticipantsHiddenRequest{}, r.channelsToggleBoolField("participants_hidden = $2"))
	r.register(&tl.ChannelsUpdateColorRequest{}, r.channelsUpdateColor)
	r.register(&tl.ChannelsToggleViewForumAsMessagesRequest{}, r.channelsToggleViewForumAsMessages)
	r.register(&tl.ChannelsGetChannelRecommendationsRequest{}, r.channelsGetChannelRecommendations)
	r.register(&tl.ChannelsUpdateEmojiStatusRequest{}, r.channelsUpdateEmojiStatus)
	r.register(&tl.ChannelsSetBoostsToUnblockRestrictionsRequest{}, r.channelsSetBoosts)
	r.register(&tl.ChannelsSetEmojiStickersRequest{}, r.channelsSetEmojiStickers)
	r.register(&tl.ChannelsRestrictSponsoredMessagesRequest{}, r.channelsRestrictSponsored)
	r.register(&tl.ChannelsSearchPostsRequest{}, r.channelsSearchPosts)
	r.register(&tl.ChannelsUpdatePaidMessagesPriceRequest{}, r.channelsUpdatePaidMessagesPrice)
	r.register(&tl.ChannelsToggleAutotranslationRequest{}, r.channelsToggleAutotranslation)
	r.register(&tl.ChannelsGetMessageAuthorRequest{}, r.channelsGetMessageAuthor)
	r.register(&tl.ChannelsCheckSearchPostsFloodRequest{}, r.channelsCheckSearchPostsFlood)
	r.register(&tl.ChannelsSetMainProfileTabRequest{}, r.channelsBoolOK)
	r.register(&tl.ChannelsEditChannelNewsRequest{}, r.channelsEditChannelNews)
}

func (r *Router) channelsBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) channelUpdatesResp(ctx context.Context, uid, chID int64) tl.UpdatesClass {
	ch, _ := r.store.GetChannel(ctx, chID)
	cnt, _ := r.store.CountChannelParticipants(ctx, chID)
	var chats []tl.ChatClass
	if ch != nil {
		chats = append(chats, r.channelToTL(ch, cnt, ch.CreatorID == uid))
	}
	return &tl.Updates{Chats: chats, Date: int32(time.Now().Unix())}
}

func (r *Router) channelsCreateChannel(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsCreateChannelRequest)
	broadcast := in.Broadcast
	megagroup := in.Megagroup
	if !broadcast && !megagroup {
		broadcast = true
	}
	ch, err := r.store.CreateChannel(ctx, uid, in.Title, in.About, broadcast, megagroup, in.Forum)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "CHANNEL_CREATE_FAILED"}
	}
	r.store.LogChannelAdminAction(ctx, ch.ID, uid, "create_channel", map[string]any{"title": in.Title})
	chTL := r.channelToTL(ch, 1, true)
	upds := []tl.UpdateClass{&tl.UpdateChannel{ChannelId: ch.ID}}
	if mjson := r.marshalServiceMediaJSON(&tl.MessageActionChannelCreate{Title: ch.Title}); len(mjson) > 0 {
		cm, pts, _, merr := r.store.SendChannelMessage(ctx, ch.ID, uid, "", "service", mjson, nil, 0, 0,
			func(msg store.ChannelMessageRow, p int32) ([]byte, error) {
				return tl.Marshal(&tl.UpdateNewChannelMessage{
					Message:  r.channelMessageToTL(msg, ch, 0),
					Pts:      p,
					PtsCount: 1,
				})
			})
		if merr == nil {
			upds = append(upds, &tl.UpdateNewChannelMessage{
				Message:  r.channelMessageToTL(cm, ch, uid),
				Pts:      pts,
				PtsCount: 1,
			})
		}
	}
	now := int32(time.Now().Unix())
	resp := &tl.Updates{
		Updates: upds,
		Chats:   []tl.ChatClass{chTL},
		Date:    now,
	}
	if r.bus != nil && sc != nil {
		r.bus.PublishToUser(uid, sc.AuthKeyID, resp)
	}
	return resp, nil
}

func (r *Router) channelsGetChannels(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsGetChannelsRequest)
	var ids []int64
	for _, ic := range in.Id {
		if id, err := resolveInputChannelID(ic); err == nil {
			ids = append(ids, id)
		}
	}
	rows, _ := r.store.GetChannelsByIDs(ctx, ids)
	chats := make([]tl.ChatClass, 0, len(rows))
	for _, ch := range rows {
		cnt, _ := r.store.CountChannelParticipants(ctx, ch.ID)
		chats = append(chats, r.channelToTL(ch, cnt, ch.CreatorID == uid))
	}
	return &tl.MessagesChats{Chats: chats}, nil
}

func (r *Router) channelsGetFullChannel(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsGetFullChannelRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	ch, err := r.store.GetChannel(ctx, chID)
	if err != nil || ch == nil {
		return nil, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
	}
	cnt, _ := r.store.CountChannelParticipants(ctx, chID)
	var linked *int64
	if ch.LinkedChatID != 0 {
		linked = tl.Ptr(ch.LinkedChatID)
	}
	return &tl.MessagesChatFull{
		FullChat: &tl.ChannelFull{
			CanViewParticipants: true,
			CanSetUsername:      ch.CreatorID == uid,
			CanViewStats:        true,
			CanDeleteChannel:    ch.CreatorID == uid,
			HiddenPrehistory:    ch.PrehistoryHidden,
			Antispam:            ch.Antispam,
			ParticipantsHidden:  ch.ParticipantsHidden,
			Id:                  ch.ID,
			About:               ch.About,
			ParticipantsCount:   tl.Ptr(cnt),
			ChatPhoto:           &tl.PhotoEmpty{},
			NotifySettings:      defaultNotifySettings(),
			LinkedChatId:        linked,
			SlowmodeSeconds:     tl.Ptr(ch.SlowmodeSeconds),
			Pts:                 ch.PTS,
		},
		Chats: []tl.ChatClass{r.channelToTL(ch, cnt, ch.CreatorID == uid)},
	}, nil
}

func (r *Router) channelsGetParticipants(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsGetParticipantsRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	ch, err := r.store.GetChannel(ctx, chID)
	if err != nil || ch == nil {
		return nil, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
	}
	parts, _ := r.store.GetChannelParticipants(ctx, chID, int(in.Limit))
	tlParts := make([]tl.ChannelParticipantClass, 0, len(parts))
	uIDs := make([]int64, 0, len(parts))
	for _, p := range parts {
		uIDs = append(uIDs, p.UserID)
		switch p.Role {
		case "creator":
			tlParts = append(tlParts, &tl.ChannelParticipantCreator{
				UserId: p.UserID,
				AdminRights: &tl.ChatAdminRights{
					ChangeInfo: true, PostMessages: true, EditMessages: true, DeleteMessages: true,
					BanUsers: true, InviteUsers: true, PinMessages: true, AddAdmins: true,
				},
			})
		case "admin":
			tlParts = append(tlParts, &tl.ChannelParticipantAdmin{
				UserId: p.UserID, PromotedBy: ch.CreatorID, Date: int32(p.Date.Unix()),
				AdminRights: &tl.ChatAdminRights{PostMessages: true, DeleteMessages: true, InviteUsers: true},
			})
		default:
			if p.UserID == uid {
				tlParts = append(tlParts, &tl.ChannelParticipantSelf{UserId: p.UserID, InviterId: p.InviterID, Date: int32(p.Date.Unix())})
			} else {
				tlParts = append(tlParts, &tl.ChannelParticipant{UserId: p.UserID, Date: int32(p.Date.Unix())})
			}
		}
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, uIDs)
	users := make([]tl.UserClass, 0, len(uRows))
	for _, u := range uRows {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.ChannelsChannelParticipants{
		Count:        int32(len(parts)),
		Participants: tlParts,
		Chats:        []tl.ChatClass{r.channelToTL(ch, int32(len(parts)), ch.CreatorID == uid)},
		Users:        users,
	}, nil
}

func (r *Router) channelsGetParticipant(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsGetParticipantRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_, targetID, err := resolveInputPeer(sc, in.Participant)
	if err != nil {
		return nil, err
	}
	ch, err := r.store.GetChannel(ctx, chID)
	if err != nil || ch == nil {
		return nil, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
	}
	p, _ := r.store.GetChannelParticipant(ctx, chID, targetID)
	if p == nil {
		return nil, &session.RPCError{Code: 400, Message: "USER_NOT_PARTICIPANT"}
	}
	var partTL tl.ChannelParticipantClass = &tl.ChannelParticipant{UserId: p.UserID, Date: int32(p.Date.Unix())}
	if p.Role == "creator" {
		partTL = &tl.ChannelParticipantCreator{UserId: p.UserID, AdminRights: &tl.ChatAdminRights{ChangeInfo: true, PostMessages: true}}
	}
	u, _ := r.store.GetUserByID(ctx, targetID)
	return &tl.ChannelsChannelParticipant{
		Participant: partTL,
		Chats:       []tl.ChatClass{r.channelToTL(ch, 1, ch.CreatorID == uid)},
		Users:       []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) channelsJoinChannel(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsJoinChannelRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	ch, err := r.store.GetChannel(ctx, chID)
	if err != nil || ch == nil {
		return nil, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
	}
	if err := r.store.JoinChannel(ctx, chID, uid, uid); err != nil {
		return nil, &session.RPCError{Code: 500, Message: "JOIN_FAILED"}
	}
	return &tl.MessagesChatInviteJoinResultOk{
		Updates: r.channelUpdatesResp(ctx, uid, chID),
	}, nil
}

func (r *Router) channelsLeaveChannel(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsLeaveChannelRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_ = r.store.LeaveChannel(ctx, chID, uid)
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsInviteToChannel(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsInviteToChannelRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	var added []int64
	for _, iu := range in.Users {
		if targetID, err := resolveInputUserID(sc, iu); err == nil && targetID != 0 {
			_ = r.store.JoinChannel(ctx, chID, targetID, uid)
			added = append(added, targetID)
		}
	}
	ch, _ := r.store.GetChannel(ctx, chID)
	cnt, _ := r.store.CountChannelParticipants(ctx, chID)
	now := int32(time.Now().Unix())
	upds := []tl.UpdateClass{&tl.UpdateChannel{ChannelId: chID}}
	var svcCM *store.ChannelMessageRow
	var svcPTS int32
	var memberIDs []int64
	if ch != nil && ch.Megagroup && len(added) > 0 {
		if mjson := r.marshalServiceMediaJSON(&tl.MessageActionChatAddUser{Users: added}); len(mjson) > 0 {
			cm, pts, mids, merr := r.store.SendChannelMessage(ctx, chID, uid, "", "service", mjson, nil, 0, 0,
				func(msg store.ChannelMessageRow, p int32) ([]byte, error) {
					return tl.Marshal(&tl.UpdateNewChannelMessage{
						Message:  r.channelMessageToTL(msg, ch, 0),
						Pts:      p,
						PtsCount: 1,
					})
				})
			if merr == nil {
				svcCM = &cm
				svcPTS = pts
				memberIDs = mids
				upds = append(upds, &tl.UpdateNewChannelMessage{
					Message:  r.channelMessageToTL(cm, ch, uid),
					Pts:      pts,
					PtsCount: 1,
				})
			}
		}
	}
	if r.bus != nil && ch != nil {
		notifySet := make(map[int64]bool)
		for _, id := range added {
			notifySet[id] = true
		}
		for _, id := range memberIDs {
			notifySet[id] = true
		}
		for targetID := range notifySet {
			tUpds := []tl.UpdateClass{&tl.UpdateChannel{ChannelId: chID}}
			if svcCM != nil {
				tUpds = append(tUpds, &tl.UpdateNewChannelMessage{
					Message:  r.channelMessageToTL(*svcCM, ch, targetID),
					Pts:      svcPTS,
					PtsCount: 1,
				})
			}
			excl := int64(0)
			if targetID == uid && sc != nil {
				excl = sc.AuthKeyID
			}
			r.bus.PublishToUser(targetID, excl, &tl.Updates{
				Updates: tUpds,
				Chats:   []tl.ChatClass{r.channelToTL(ch, cnt, ch.CreatorID == targetID)},
				Date:    now,
			})
		}
	}
	var chats []tl.ChatClass
	if ch != nil {
		chats = append(chats, r.channelToTL(ch, cnt, ch.CreatorID == uid))
	}
	return &tl.MessagesInvitedUsers{
		Updates: &tl.Updates{
			Updates: upds,
			Chats:   chats,
			Date:    now,
		},
	}, nil
}

func (r *Router) channelsEditAdmin(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsEditAdminRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	targetID, err := resolveInputUserID(sc, in.UserId)
	if err != nil {
		return nil, err
	}
	rank := ""
	if in.Rank != nil {
		rank = *in.Rank
	}
	_ = r.store.SetChannelParticipantRole(ctx, chID, targetID, "admin", rank)
	r.store.LogChannelAdminAction(ctx, chID, uid, "edit_admin", map[string]any{"user_id": targetID})
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsEditBanned(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsEditBannedRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_, targetID, err := resolveInputPeer(sc, in.Participant)
	if err != nil {
		return nil, err
	}
	_ = r.store.LeaveChannel(ctx, chID, targetID)
	r.store.LogChannelAdminAction(ctx, chID, uid, "edit_banned", map[string]any{"user_id": targetID})
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsEditTitle(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsEditTitleRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	prevTitle := ""
	if ch, _ := r.store.GetChannel(ctx, chID); ch != nil {
		prevTitle = ch.Title
	}
	_ = r.store.UpdateChannelField(ctx, chID, "title = $2", in.Title)
	r.store.LogChannelAdminAction(ctx, chID, uid, "edit_title", map[string]any{"prev": prevTitle, "new": in.Title})
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsEditPhoto(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsEditPhotoRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	var photoID int64
	switch p := in.Photo.(type) {
	case *tl.InputChatUploadedPhoto:
		if p.File != nil {
			if fRow, ferr := r.assembleInputFile(ctx, sc.AuthKeyID, uid, p.File, "photo", "image/jpeg"); ferr == nil && fRow != nil {
				photoID = fRow.ID
			}
		}
	case *tl.InputChatPhoto:
		if ip, ok := p.Id.(*tl.InputPhoto); ok {
			photoID = ip.Id
		}
	case *tl.InputChatPhotoEmpty:
		photoID = 0
	}
	_ = r.store.UpdateChannelField(ctx, chID, "photo_id = $2", photoID)
	r.store.LogChannelAdminAction(ctx, chID, uid, "edit_photo", map[string]any{"photo_id": photoID})
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsCheckUsername(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsCheckUsernameRequest)
	uname := strings.TrimSpace(in.Username)
	if len(uname) < 4 {
		return tl.FromBool(false), nil
	}
	ch, _ := r.store.GetChannelByUsername(ctx, uname)
	u, _ := r.store.GetUserByUsername(ctx, uname)
	return tl.FromBool(ch == nil && u == nil), nil
}

func (r *Router) channelsUpdateUsername(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsUpdateUsernameRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	uname := strings.TrimSpace(in.Username)
	var uPtr *string
	if uname != "" {
		uPtr = &uname
	}
	if err := r.store.UpdateChannelField(ctx, chID, "username = $2", uPtr); err != nil {
		return nil, &session.RPCError{Code: 400, Message: "USERNAME_OCCUPIED"}
	}
	return tl.FromBool(true), nil
}

func (r *Router) channelsDeleteChannel(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsDeleteChannelRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_ = r.store.UpdateChannelField(ctx, chID, "deleted = $2", true)
	return &tl.Updates{Updates: []tl.UpdateClass{&tl.UpdateChannel{ChannelId: chID}}, Date: int32(time.Now().Unix())}, func() error { _ = uid; return nil }()
}

func (r *Router) channelsReadHistory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsReadHistoryRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_, _ = r.store.MarkHistoryRead(ctx, uid, store.PeerTypeChannel, chID, in.MaxId)
	return tl.FromBool(true), nil
}

func (r *Router) channelsDeleteMessages(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsDeleteMessagesRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	pts, deletedIDs, memberIDs, err := r.store.DeleteChannelMessagesWithMembers(ctx, chID, in.Id)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	if r.bus != nil && len(deletedIDs) > 0 {
		now := int32(time.Now().Unix())
		upd := &tl.UpdateDeleteChannelMessages{ChannelId: chID, Messages: deletedIDs, Pts: pts, PtsCount: 1}
		for _, mid := range memberIDs {
			excl := int64(0)
			if mid == uid && sc != nil {
				excl = sc.AuthKeyID
			}
			r.bus.PublishToUser(mid, excl, &tl.Updates{Updates: []tl.UpdateClass{upd}, Date: now})
		}
	}
	return &tl.MessagesAffectedMessages{Pts: pts, PtsCount: 1}, nil
}

func (r *Router) channelsGetMessages(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsGetMessagesRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	ch, _ := r.store.GetChannel(ctx, chID)
	var ids []int32
	for _, im := range in.Id {
		if mid, ok := im.(*tl.InputMessageID); ok {
			ids = append(ids, mid.Id)
		}
	}
	rows, _ := r.store.GetChannelMessagesByIDs(ctx, chID, ids)
	msgs := make([]tl.MessageClass, 0, len(rows))
	for _, m := range rows {
		msgs = append(msgs, r.channelMessageToTL(m, ch, uid))
	}
	r.hydrateMessageReactions(ctx, uid, msgs)
	var chats []tl.ChatClass
	if ch != nil {
		chats = append(chats, r.channelToTL(ch, 1, ch.CreatorID == uid))
	}
	return &tl.MessagesMessages{Messages: msgs, Chats: chats}, nil
}

func (r *Router) channelsExportMessageLink(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsExportMessageLinkRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	link := fmt.Sprintf("https://t.me/c/%d/%d", chID, in.Id)
	return &tl.ExportedMessageLink{Link: link, Html: fmt.Sprintf(`<a href="%s">%s</a>`, link, link)}, nil
}

func (r *Router) channelsToggleSignatures(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsToggleSignaturesRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_ = r.store.UpdateChannelField(ctx, chID, "signatures = $2", in.SignaturesEnabled)
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsGetAdminedPublicChannels(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListChannelsByCreator(ctx, uid)
	chats := make([]tl.ChatClass, 0, len(rows))
	for _, c := range rows {
		cnt, _ := r.store.CountChannelParticipants(ctx, c.ID)
		chats = append(chats, r.channelToTL(c, cnt, true))
	}
	return &tl.MessagesChats{Chats: chats}, nil
}

func (r *Router) channelsGetAdminLog(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsGetAdminLogRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListChannelAdminLog(ctx, chID, int(in.Limit))
	events := make([]tl.ChannelAdminLogEventClass, 0, len(rows))
	seenUIDs := make(map[int64]bool)
	var uIDs []int64
	qLower := strings.ToLower(strings.TrimSpace(in.Q))
	for _, row := range rows {
		var details map[string]any
		_ = json.Unmarshal(row.Details, &details)
		if qLower != "" && !strings.Contains(strings.ToLower(row.Action), qLower) && !strings.Contains(strings.ToLower(string(row.Details)), qLower) {
			continue
		}
		var act tl.ChannelAdminLogEventActionClass
		switch row.Action {
		case "edit_title":
			prevV, _ := details["prev"].(string)
			newV, _ := details["new"].(string)
			act = &tl.ChannelAdminLogEventActionChangeTitle{PrevValue: prevV, NewValue: newV}
		case "edit_photo":
			pid, _ := details["photo_id"].(float64)
			var np tl.PhotoClass = &tl.PhotoEmpty{}
			if pid > 0 {
				if f, ferr := r.store.GetFileByID(ctx, int64(pid)); ferr == nil && f != nil {
					np = fileRowToPhoto(f)
				}
			}
			act = &tl.ChannelAdminLogEventActionChangePhoto{PrevPhoto: &tl.PhotoEmpty{}, NewPhoto: np}
		default:
			act = &tl.ChannelAdminLogEventActionChangeAbout{PrevValue: row.Action, NewValue: string(row.Details)}
		}
		events = append(events, &tl.ChannelAdminLogEvent{
			Id:     row.ID,
			Date:   int32(row.Date.Unix()),
			UserId: row.UserID,
			Action: act,
		})
		if row.UserID != 0 && !seenUIDs[row.UserID] {
			seenUIDs[row.UserID] = true
			uIDs = append(uIDs, row.UserID)
		}
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, uIDs)
	users := make([]tl.UserClass, 0, len(uRows))
	for _, u := range uRows {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	var chats []tl.ChatClass
	if ch, _ := r.store.GetChannel(ctx, chID); ch != nil {
		cnt, _ := r.store.CountChannelParticipants(ctx, chID)
		chats = append(chats, r.channelToTL(ch, cnt, ch.CreatorID == uid))
	}
	return &tl.ChannelsAdminLogResults{
		Events: events,
		Chats:  chats,
		Users:  users,
	}, nil
}

func (r *Router) channelsDeleteHistory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsDeleteHistoryRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	deletedIDs, pts, memberIDs, _ := r.store.DeleteChannelHistoryWithMembers(ctx, chID, in.MaxId)
	r.store.LogChannelAdminAction(ctx, chID, uid, "delete_history", map[string]any{"max_id": in.MaxId, "deleted": len(deletedIDs)})
	now := int32(time.Now().Unix())
	upd := &tl.UpdateDeleteChannelMessages{ChannelId: chID, Messages: deletedIDs, Pts: pts, PtsCount: 1}
	if r.bus != nil && len(deletedIDs) > 0 {
		for _, mid := range memberIDs {
			excl := int64(0)
			if mid == uid && sc != nil {
				excl = sc.AuthKeyID
			}
			r.bus.PublishToUser(mid, excl, &tl.Updates{Updates: []tl.UpdateClass{upd}, Date: now})
		}
	}
	resp := r.channelUpdatesResp(ctx, uid, chID)
	if u, ok := resp.(*tl.Updates); ok && len(deletedIDs) > 0 {
		u.Updates = append([]tl.UpdateClass{upd}, u.Updates...)
	}
	return resp, nil
}

func (r *Router) channelsToggleBoolField(sqlSet string) HandlerFunc {
	return func(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
		uid, err := requireAuth(sc)
		if err != nil {
			return nil, err
		}
		var chIn tl.InputChannelClass
		var enabled tl.BoolClass
		switch v := req.(type) {
		case *tl.ChannelsTogglePreHistoryHiddenRequest:
			chIn, enabled = v.Channel, v.Enabled
		case *tl.ChannelsToggleJoinToSendRequest:
			chIn, enabled = v.Channel, v.Enabled
		case *tl.ChannelsToggleAntiSpamRequest:
			chIn, enabled = v.Channel, v.Enabled
		case *tl.ChannelsToggleParticipantsHiddenRequest:
			chIn, enabled = v.Channel, v.Enabled
		}
		chID, err := resolveInputChannelID(chIn)
		if err != nil {
			return nil, err
		}
		_ = r.store.UpdateChannelField(ctx, chID, sqlSet, tl.IsTrue(enabled))
		return r.channelUpdatesResp(ctx, uid, chID), nil
	}
}

func (r *Router) channelsGetLeftChannels(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsGetLeftChannelsRequest)
	rows, _ := r.store.ListLeftChannels(ctx, uid, in.Offset)
	chats := make([]tl.ChatClass, 0, len(rows))
	for _, c := range rows {
		cnt, _ := r.store.CountChannelParticipants(ctx, c.ID)
		chats = append(chats, r.channelToTL(c, cnt, c.CreatorID == uid))
	}
	return &tl.MessagesChats{Chats: chats}, nil
}

func (r *Router) channelsGetGroupsForDiscussion(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListChannelsByCreator(ctx, uid)
	var chats []tl.ChatClass
	for _, c := range rows {
		if c.Megagroup {
			cnt, _ := r.store.CountChannelParticipants(ctx, c.ID)
			chats = append(chats, r.channelToTL(c, cnt, true))
		}
	}
	return &tl.MessagesChats{Chats: chats}, nil
}

func (r *Router) channelsSetDiscussionGroup(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsSetDiscussionGroupRequest)
	bcID, err := resolveInputChannelID(in.Broadcast)
	if err != nil {
		return nil, err
	}
	grpID, _ := resolveInputChannelID(in.Group)
	_ = r.store.UpdateChannelField(ctx, bcID, "linked_chat_id = $2", grpID)
	return tl.FromBool(true), nil
}

func (r *Router) channelsToggleSlowMode(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsToggleSlowModeRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_ = r.store.UpdateChannelField(ctx, chID, "slowmode_seconds = $2", in.Seconds)
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsGetInactiveChannels(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListInactiveChannels(ctx, uid)
	chats := make([]tl.ChatClass, 0, len(rows))
	dates := make([]int32, 0, len(rows))
	for _, c := range rows {
		cnt, _ := r.store.CountChannelParticipants(ctx, c.ID)
		chats = append(chats, r.channelToTL(c, cnt, c.CreatorID == uid))
		dates = append(dates, int32(c.Date.Unix()))
	}
	return &tl.MessagesInactiveChats{Dates: dates, Chats: chats}, nil
}

func (r *Router) channelsConvertToGigagroup(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsConvertToGigagroupRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_ = r.store.UpdateChannelField(ctx, chID, "gigagroup = $2", true)
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsGetSendAs(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.ChannelsSendAsPeers{
		Peers: []tl.SendAsPeerClass{&tl.SendAsPeer{Peer: &tl.PeerUser{UserId: uid}}},
		Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) channelsDeleteParticipantHistory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsDeleteParticipantHistoryRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_, partID, _ := resolveInputPeer(sc, in.Participant)
	deleted, _ := r.store.DeleteChannelParticipantHistory(ctx, chID, partID)
	r.store.LogChannelAdminAction(ctx, chID, uid, "delete_participant_history", map[string]any{"participant": partID, "deleted": deleted})
	return &tl.MessagesAffectedHistory{Pts: deleted + 1, PtsCount: deleted, Offset: 0}, nil
}

func (r *Router) channelsToggleJoinRequest(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsToggleJoinRequestRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_ = r.store.UpdateChannelField(ctx, chID, "join_request = $2", tl.IsTrue(in.Enabled))
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsDeactivateAllUsernames(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsDeactivateAllUsernamesRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	var nilStr *string
	_ = r.store.UpdateChannelField(ctx, chID, "username = $2", nilStr)
	return tl.FromBool(true), nil
}

func (r *Router) channelsToggleForum(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsToggleForumRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_ = r.store.UpdateChannelField(ctx, chID, "forum = $2", tl.IsTrue(in.Enabled))
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsUpdateColor(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsUpdateColorRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	if in.Color != nil {
		_ = r.store.UpdateChannelField(ctx, chID, "color_id = $2", *in.Color)
	}
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsToggleViewForumAsMessages(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsToggleViewForumAsMessagesRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_ = r.store.UpdateChannelField(ctx, chID, "view_forum_as_messages = $2", tl.IsTrue(in.Enabled))
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsReportSpam(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsReportSpamRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err == nil {
		_, partID, _ := resolveInputPeer(sc, in.Participant)
		r.store.LogChannelAdminAction(ctx, chID, uid, "report_spam", map[string]any{"participant": partID, "msg_ids": in.Id})
	}
	return tl.FromBool(true), nil
}

func (r *Router) channelsSetStickers(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsSetStickersRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	sid, short := inputStickerSetID(in.Stickerset)
	if sid == 0 && short != "" {
		if row, _ := r.store.GetStickerSetByShortName(ctx, short); row != nil {
			sid = row.ID
		}
	}
	_ = r.store.UpdateChannelField(ctx, chID, "stickerset_id = $2", sid)
	return tl.FromBool(true), nil
}

func (r *Router) channelsSetEmojiStickers(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsSetEmojiStickersRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	sid, short := inputStickerSetID(in.Stickerset)
	if sid == 0 && short != "" {
		if row, _ := r.store.GetStickerSetByShortName(ctx, short); row != nil {
			sid = row.ID
		}
	}
	_ = r.store.UpdateChannelField(ctx, chID, "stickerset_id = $2", sid)
	return tl.FromBool(true), nil
}

func (r *Router) channelsReadMessageContents(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsReadMessageContentsRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err == nil && len(in.Id) > 0 {
		for _, mid := range in.Id {
			_ = r.store.RecordMessageRead(ctx, store.PeerTypeChannel, chID, mid, uid)
		}
	}
	return tl.FromBool(true), nil
}

func (r *Router) channelsEditLocation(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsEditLocationRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	locBytes, _ := json.Marshal(map[string]any{"address": in.Address, "has_geo": in.GeoPoint != nil})
	_ = r.store.UpdateChannelField(ctx, chID, "location_json = $2", locBytes)
	return tl.FromBool(true), nil
}

func (r *Router) channelsReorderUsernames(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsReorderUsernamesRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_ = r.store.ReorderPeerUsernames(ctx, store.PeerTypeChannel, chID, in.Order)
	return tl.FromBool(true), nil
}

func (r *Router) channelsToggleUsername(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsToggleUsernameRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	active := tl.IsTrue(in.Active)
	_ = r.store.UpsertPeerUsername(ctx, store.PeerTypeChannel, chID, in.Username, active)
	if active {
		uname := strings.TrimSpace(in.Username)
		_ = r.store.UpdateChannelField(ctx, chID, "username = $2", &uname)
	}
	return tl.FromBool(true), nil
}

func (r *Router) channelsGetChannelRecommendations(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.SearchChannels(ctx, "", 10)
	chats := make([]tl.ChatClass, 0, len(rows))
	for _, c := range rows {
		cnt, _ := r.store.CountChannelParticipants(ctx, c.ID)
		chats = append(chats, r.channelToTL(c, cnt, c.CreatorID == uid))
	}
	return &tl.MessagesChats{Chats: chats}, nil
}

func (r *Router) channelsUpdateEmojiStatus(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsUpdateEmojiStatusRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsSetBoosts(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsSetBoostsToUnblockRestrictionsRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsRestrictSponsored(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsRestrictSponsoredMessagesRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsSearchPosts(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsSearchPostsRequest)
	q := ""
	if in.Query != nil {
		q = *in.Query
	} else if in.Hashtag != nil {
		q = *in.Hashtag
	}
	rows, _ := r.store.SearchChannelPosts(ctx, q, int(in.Limit))
	chSet := map[int64]*store.ChannelRow{}
	msgs := make([]tl.MessageClass, 0, len(rows))
	var chats []tl.ChatClass
	for _, m := range rows {
		ch, ok := chSet[m.ChannelID]
		if !ok {
			ch, _ = r.store.GetChannel(ctx, m.ChannelID)
			chSet[m.ChannelID] = ch
			if ch != nil {
				chats = append(chats, r.channelToTL(ch, 1, ch.CreatorID == uid))
			}
		}
		msgs = append(msgs, r.channelMessageToTL(m, ch, uid))
	}
	return &tl.MessagesMessagesSlice{Count: int32(len(msgs)), Messages: msgs, Chats: chats}, nil
}

func (r *Router) channelsUpdatePaidMessagesPrice(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsUpdatePaidMessagesPriceRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	_ = r.store.UpdateChannelField(ctx, chID, "paid_messages_stars = $2", in.SendPaidMessagesStars)
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsToggleAutotranslation(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsToggleAutotranslationRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	return r.channelUpdatesResp(ctx, uid, chID), nil
}

func (r *Router) channelsGetMessageAuthor(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsGetMessageAuthorRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.GetChannelMessagesByIDs(ctx, chID, []int32{in.Id})
	if len(rows) == 0 || rows[0].FromID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "MESSAGE_ID_INVALID"}
	}
	u, _ := r.store.GetUserByID(ctx, rows[0].FromID)
	return r.userToTL(ctx, u, uid), nil
}

func (r *Router) channelsCheckSearchPostsFlood(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.SearchPostsFlood{QueryIsFree: true, TotalDaily: 100, Remains: 100}, nil
}

func (r *Router) channelsEditChannelNews(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ChannelsEditChannelNewsRequest)
	chID, err := resolveInputChannelID(in.Channel)
	if err != nil {
		return nil, err
	}
	return r.channelUpdatesResp(ctx, uid, chID), nil
}
