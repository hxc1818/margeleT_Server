package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/internal/webpage"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerMessagesExt() {
	// Remaining simple Bool handlers
	for _, fn := range []tl.Function{
		&tl.MessagesReportSpamRequest{},
		&tl.MessagesReadFeaturedStickersRequest{},
		&tl.MessagesSetInlineGameScoreRequest{},
		&tl.MessagesSetBotShippingResultsRequest{},
		&tl.MessagesSetBotPrecheckoutResultsRequest{},
		&tl.MessagesReadDiscussionRequest{},
		&tl.MessagesStartHistoryImportRequest{},
		&tl.MessagesToggleBotInAttachMenuRequest{},
		&tl.MessagesProlongWebViewRequest{},
		&tl.MessagesCheckQuickReplyShortcutRequest{},
		&tl.MessagesViewSponsoredMessageRequest{},
		&tl.MessagesClickSponsoredMessageRequest{},
		&tl.MessagesReportMessagesDeliveryRequest{},
		&tl.MessagesReadSavedHistoryRequest{},
		&tl.MessagesDeclineUrlAuthRequest{},
		&tl.MessagesCheckUrlAuthMatchCodeRequest{},
		&tl.MessagesReportReadMetricsRequest{},
		&tl.MessagesReportMusicListenRequest{},
		&tl.MessagesSetShareThemeRequest{},
		&tl.MessagesEditInlineBotMessageWidgetDataRequest{},
		&tl.MessagesInviteUsersToBotRequest{},
		&tl.MessagesReportFeedEventsRequest{},
		&tl.MessagesReportNotSpamRequest{},
	} {
		r.register(fn, r.messagesBoolOK)
	}

	// Stateful Bool handlers
	r.register(&tl.MessagesUninstallStickerSetRequest{}, r.messagesUninstallStickerSet)
	r.register(&tl.MessagesReorderStickerSetsRequest{}, r.messagesReorderStickerSets)
	r.register(&tl.MessagesSaveGifRequest{}, r.messagesSaveGif)
	r.register(&tl.MessagesSetInlineBotResultsRequest{}, r.messagesSetInlineBotResults)
	r.register(&tl.MessagesEditInlineBotMessageRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesSetBotCallbackAnswerRequest{}, r.messagesSetBotCallbackAnswer)
	r.register(&tl.MessagesSaveRecentStickerRequest{}, r.messagesSaveRecentSticker)
	r.register(&tl.MessagesClearRecentStickersRequest{}, r.messagesClearRecentStickers)
	r.register(&tl.MessagesFaveStickerRequest{}, r.messagesFaveSticker)
	r.register(&tl.MessagesToggleStickerSetsRequest{}, r.messagesToggleStickerSets)
	r.register(&tl.MessagesHidePeerSettingsBarRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesSaveDefaultSendAsRequest{}, r.messagesSaveDefaultSendAs)
	r.register(&tl.MessagesSetDefaultHistoryTTLRequest{}, r.messagesSetDefaultHistoryTTL)
	r.register(&tl.MessagesTogglePeerTranslationsRequest{}, r.messagesTogglePeerTranslations)
	r.register(&tl.MessagesToggleSavedDialogPinRequest{}, r.messagesToggleSavedDialogPin)
	r.register(&tl.MessagesReorderPinnedSavedDialogsRequest{}, r.messagesBoolOK)
	r.register(&tl.MessagesReorderQuickRepliesRequest{}, r.messagesReorderQuickReplies)
	r.register(&tl.MessagesEditQuickReplyShortcutRequest{}, r.messagesEditQuickReplyShortcut)
	r.register(&tl.MessagesDeleteQuickReplyShortcutRequest{}, r.messagesDeleteQuickReplyShortcut)
	r.register(&tl.MessagesSetBotWidgetQueryAnswerRequest{}, r.messagesSetBotWidgetQueryAnswer)
	r.register(&tl.MessagesEditWidgetDataRequest{}, r.messagesEditWidgetData)

	// Stateful Updates handlers
	r.register(&tl.MessagesSetHistoryTTLRequest{}, r.messagesSetHistoryTTL)
	r.register(&tl.MessagesSetChatThemeRequest{}, r.messagesSetChatTheme)
	r.register(&tl.MessagesToggleNoForwardsRequest{}, r.messagesToggleNoForwards)
	r.register(&tl.MessagesSetChatWallPaperRequest{}, r.messagesSetChatWallPaper)
	r.register(&tl.MessagesEditFactCheckRequest{}, r.messagesEditFactCheck)
	r.register(&tl.MessagesDeleteFactCheckRequest{}, r.messagesDeleteFactCheck)
	r.register(&tl.MessagesToggleTodoCompletedRequest{}, r.messagesToggleTodoCompleted)
	r.register(&tl.MessagesAppendTodoListRequest{}, r.messagesAppendTodoList)
	r.register(&tl.MessagesEditMessageWidgetDataRequest{}, r.messagesEditMessageWidgetData)

	r.register(&tl.MessagesStartBotRequest{}, r.messagesStartBot)

	for _, fn := range []tl.Function{
		&tl.MessagesSendInlineBotResultRequest{},
		&tl.MessagesSetGameScoreRequest{},
		&tl.MessagesSendScreenshotNotificationRequest{},
		&tl.MessagesSendWebViewDataRequest{},
		&tl.MessagesGetExtendedMediaRequest{},
		&tl.MessagesSendBotRequestedPeerRequest{},
		&tl.MessagesSendQuickReplyMessagesRequest{},
		&tl.MessagesDeleteQuickReplyMessagesRequest{},
		&tl.MessagesToggleSuggestedPostApprovalRequest{},
	} {
		r.register(fn, r.messagesEmptyUpdates)
	}

	// Messages list handlers
	r.register(&tl.MessagesGetSavedHistoryRequest{}, r.messagesGetSavedHistory)
	for _, fn := range []tl.Function{
		&tl.MessagesGetUnreadMentionsRequest{},
		&tl.MessagesGetRecentLocationsRequest{},
		&tl.MessagesGetRepliesRequest{},
		&tl.MessagesSearchSentMediaRequest{},
		&tl.MessagesGetQuickReplyMessagesRequest{},
		&tl.MessagesGetPersonalChannelHistoryRequest{},
		&tl.MessagesGetRichMessageRequest{},
	} {
		r.register(fn, r.messagesEmptyMessages)
	}

	// Affected* handlers
	r.register(&tl.MessagesReadMessageContentsRequest{}, r.messagesReadMessageContents)
	r.register(&tl.MessagesReadMentionsRequest{}, r.messagesReadMentions)
	r.register(&tl.MessagesDeleteSavedHistoryRequest{}, r.messagesEmptyAffectedHistory)
	r.register(&tl.MessagesDeletePhoneCallHistoryRequest{}, r.messagesDeletePhoneCallHistory)

	// Specialized typed RPCs (with DB & WebPage backing)
	r.register(&tl.MessagesReceivedMessagesRequest{}, r.messagesReceivedMessages)
	r.register(&tl.MessagesReportRequest{}, r.messagesReport)
	r.register(&tl.MessagesGetWebPagePreviewRequest{}, r.messagesGetWebPagePreview)
	r.register(&tl.MessagesInstallStickerSetRequest{}, r.messagesInstallStickerSetBridged)
	r.register(&tl.MessagesGetMessagesViewsRequest{}, r.messagesGetMessagesViews)
	r.register(&tl.MessagesGetDocumentByHashRequest{}, r.messagesGetDocumentByHash)
	r.register(&tl.MessagesGetInlineBotResultsRequest{}, r.messagesGetInlineBotResults)
	r.register(&tl.MessagesGetMessageEditDataRequest{}, r.messagesGetMessageEditData)
	r.register(&tl.MessagesGetBotCallbackAnswerRequest{}, r.messagesGetBotCallbackAnswer)
	r.register(&tl.MessagesGetArchivedStickersRequest{}, r.messagesGetArchivedStickers)
	r.register(&tl.MessagesGetMaskStickersRequest{}, r.messagesGetMaskStickers)
	r.register(&tl.MessagesGetAttachedStickersRequest{}, r.messagesGetAttachedStickers)
	r.register(&tl.MessagesGetGameHighScoresRequest{}, r.messagesGetGameHighScores)
	r.register(&tl.MessagesGetInlineGameHighScoresRequest{}, r.messagesGetGameHighScores)
	r.register(&tl.MessagesGetCommonChatsRequest{}, r.messagesGetCommonChats)
	r.register(&tl.MessagesGetWebPageRequest{}, r.messagesGetWebPage)
	r.register(&tl.MessagesUploadMediaRequest{}, r.messagesEmptyMedia)
	r.register(&tl.MessagesUploadImportedMediaRequest{}, r.messagesEmptyMedia)
	r.register(&tl.MessagesSearchStickerSetsRequest{}, r.messagesSearchStickerSetsBridged)
	r.register(&tl.MessagesSearchEmojiStickerSetsRequest{}, r.messagesSearchStickerSetsBridged)
	r.register(&tl.MessagesGetSplitRangesRequest{}, r.messagesGetSplitRanges)
	r.register(&tl.MessagesGetOnlinesRequest{}, r.messagesGetOnlines)
	r.register(&tl.MessagesGetEmojiKeywordsRequest{}, r.messagesGetEmojiKeywords)
	r.register(&tl.MessagesGetEmojiKeywordsDifferenceRequest{}, r.messagesGetEmojiKeywordsDifference)
	r.register(&tl.MessagesGetEmojiKeywordsLanguagesRequest{}, r.messagesGetEmojiKeywordsLanguages)
	r.register(&tl.MessagesGetEmojiURLRequest{}, r.messagesGetEmojiURL)
	r.register(&tl.MessagesRequestUrlAuthRequest{}, r.messagesUrlAuthResult)
	r.register(&tl.MessagesAcceptUrlAuthRequest{}, r.messagesUrlAuthResult)
	r.register(&tl.MessagesGetOldFeaturedStickersRequest{}, r.messagesGetOldFeaturedStickersBridged)
	r.register(&tl.MessagesGetFeaturedEmojiStickersRequest{}, r.messagesGetFeaturedEmojiStickersBridged)
	r.register(&tl.MessagesGetDiscussionMessageRequest{}, r.messagesGetDiscussionMessage)
	r.register(&tl.MessagesCheckHistoryImportRequest{}, r.messagesCheckHistoryImport)
	r.register(&tl.MessagesInitHistoryImportRequest{}, r.messagesInitHistoryImport)
	r.register(&tl.MessagesCheckHistoryImportPeerRequest{}, r.messagesCheckHistoryImportPeer)
	r.register(&tl.MessagesGetMessageReadParticipantsRequest{}, r.messagesGetMessageReadParticipants)
	r.register(&tl.MessagesGetSearchResultsCalendarRequest{}, r.messagesGetSearchResultsCalendar)
	r.register(&tl.MessagesGetSearchResultsPositionsRequest{}, r.messagesGetSearchResultsPositions)
	r.register(&tl.MessagesGetAttachMenuBotRequest{}, r.messagesGetAttachMenuBot)
	r.register(&tl.MessagesRequestWebViewRequest{}, r.messagesWebViewResult)
	r.register(&tl.MessagesRequestSimpleWebViewRequest{}, r.messagesWebViewResult)
	r.register(&tl.MessagesRequestAppWebViewRequest{}, r.messagesWebViewResult)
	r.register(&tl.MessagesRequestMainWebViewRequest{}, r.messagesWebViewResult)
	r.register(&tl.MessagesRequestChatJoinWebViewRequest{}, r.messagesWebViewResult)
	r.register(&tl.MessagesSendWebViewResultMessageRequest{}, r.messagesSendWebViewResultMessage)
	r.register(&tl.MessagesGetCustomEmojiDocumentsRequest{}, r.messagesGetCustomEmojiDocumentsBridged)
	r.register(&tl.MessagesGetEmojiStickersRequest{}, r.messagesGetEmojiStickersBridged)
	r.register(&tl.MessagesGetDefaultHistoryTTLRequest{}, r.messagesGetDefaultHistoryTTL)
	r.register(&tl.MessagesGetEmojiGroupsRequest{}, r.messagesGetEmojiGroups)
	r.register(&tl.MessagesGetEmojiStatusGroupsRequest{}, r.messagesGetEmojiGroups)
	r.register(&tl.MessagesGetEmojiProfilePhotoGroupsRequest{}, r.messagesGetEmojiGroups)
	r.register(&tl.MessagesGetEmojiStickerGroupsRequest{}, r.messagesGetEmojiGroups)
	r.register(&tl.MessagesSearchCustomEmojiRequest{}, r.messagesSearchCustomEmojiBridged)
	r.register(&tl.MessagesGetBotAppRequest{}, r.messagesGetBotApp)
	r.register(&tl.MessagesGetPinnedSavedDialogsRequest{}, r.messagesGetPinnedSavedDialogs)
	r.register(&tl.MessagesGetSavedDialogsByIDRequest{}, r.messagesGetPinnedSavedDialogs)
	r.register(&tl.MessagesGetOutboxReadDateRequest{}, r.messagesGetOutboxReadDate)
	r.register(&tl.MessagesGetQuickRepliesRequest{}, r.messagesGetQuickReplies)
	r.register(&tl.MessagesGetMyStickersRequest{}, r.messagesGetMyStickers)
	r.register(&tl.MessagesGetFactCheckRequest{}, r.messagesGetFactCheck)
	r.register(&tl.MessagesReportSponsoredMessageRequest{}, r.messagesReportSponsoredMessage)
	r.register(&tl.MessagesGetSponsoredMessagesRequest{}, r.messagesGetSponsoredMessages)
	r.register(&tl.MessagesSavePreparedInlineMessageRequest{}, r.messagesSavePreparedInlineMessage)
	r.register(&tl.MessagesGetPreparedInlineMessageRequest{}, r.messagesGetPreparedInlineMessage)
	r.register(&tl.MessagesSearchStickersRequest{}, r.messagesSearchStickersBridged)
	r.register(&tl.MessagesGetEmojiGameInfoRequest{}, r.messagesGetEmojiGameInfo)
	r.register(&tl.MessagesSetBotGuestChatResultRequest{}, r.messagesSetBotGuestChatResult)
	r.register(&tl.MessagesGetShareThemeBackdropsRequest{}, r.messagesGetShareThemeBackdrops)
	r.register(&tl.MessagesGetBotWidgetQueryAnswerRequest{}, r.messagesGetBotWidgetQueryAnswer)
	r.register(&tl.MessagesGetWidgetPublicDataRequest{}, r.messagesGetWidgetPublicData)
	r.register(&tl.MessagesGetVoipModelsRequest{}, r.messagesGetVoipModels)
}

func (r *Router) messagesBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesEmptyUpdates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesEmptyMessages(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesMessages{}, nil
}

func (r *Router) messagesEmptyAffectedHistory(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesAffectedHistory{Pts: 1, PtsCount: 0}, nil
}

func (r *Router) messagesReadMessageContents(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesReadMessageContentsRequest)
	cnt, _ := r.store.MarkMessagesFlag(ctx, uid, store.PeerTypeUser, uid, "contents_read", in.Id)
	if cnt == 0 {
		cnt = int32(len(in.Id))
	}
	return &tl.MessagesAffectedMessages{Pts: 1, PtsCount: cnt}, nil
}

func (r *Router) messagesReadMentions(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesReadMentionsRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	var cnt int32
	if perr == nil {
		cnt, _ = r.store.MarkMessagesFlag(ctx, uid, pt, pid, "mentions_read", nil)
	}
	return &tl.MessagesAffectedHistory{Pts: 1, PtsCount: cnt}, nil
}

func (r *Router) messagesDeletePhoneCallHistory(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	cnt, _ := r.store.DeleteCallHistory(ctx, uid)
	return &tl.MessagesAffectedFoundMessages{Pts: 1, PtsCount: cnt}, nil
}

func (r *Router) messagesReceivedMessages(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.ReceivedNotifyMessageClass]{}, nil
}

func (r *Router) messagesReport(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.ReportResultReported{}, nil
}

// --- Real WebPage OpenGraph Fetcher ---

func (r *Router) messagesGetWebPagePreview(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetWebPagePreviewRequest)
	u := webpage.ExtractFirstURL(in.Message)
	if u == "" {
		return &tl.MessagesWebPagePreview{Media: &tl.MessageMediaEmpty{}}, nil
	}
	wp := webpage.Fetch(ctx, u)
	return &tl.MessagesWebPagePreview{
		Media: &tl.MessageMediaWebPage{Webpage: wp},
	}, nil
}

func (r *Router) messagesGetWebPage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetWebPageRequest)
	return &tl.MessagesWebPage{
		Webpage: webpage.Fetch(ctx, in.Url),
	}, nil
}

// --- Real Stickers & GIF Persistence ---

func inputStickerSetID(iss tl.InputStickerSetClass) (int64, string) {
	switch s := iss.(type) {
	case *tl.InputStickerSetID:
		return s.Id, ""
	case *tl.InputStickerSetShortName:
		return 0, s.ShortName
	case *tl.InputStickerSetAnimatedEmoji,
		*tl.InputStickerSetAnimatedEmojiAnimations,
		*tl.InputStickerSetDice,
		*tl.InputStickerSetPremiumGifts,
		*tl.InputStickerSetEmojiGenericAnimations,
		*tl.InputStickerSetEmojiDefaultStatuses,
		*tl.InputStickerSetEmojiDefaultTopicIcons,
		*tl.InputStickerSetEmojiChannelDefaultStatuses,
		*tl.InputStickerSetTonGifts:
		return store.Default3DStickerSetID, store.Default3DStickerSetShortName
	default:
		return 0, ""
	}
}

func (r *Router) messagesInstallStickerSet(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesInstallStickerSetRequest)
	setID, short := inputStickerSetID(in.Stickerset)
	if setID == 0 && short != "" {
		if row, _ := r.store.GetStickerSetByShortName(ctx, short); row != nil {
			setID = row.ID
		}
	}
	if setID != 0 {
		_ = r.store.InstallStickerSet(ctx, uid, setID, tl.IsTrue(in.Archived))
	}
	return &tl.MessagesStickerSetInstallResultSuccess{}, nil
}

func (r *Router) messagesUninstallStickerSet(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesUninstallStickerSetRequest)
	setID, short := inputStickerSetID(in.Stickerset)
	if setID == 0 && short != "" {
		if row, _ := r.store.GetStickerSetByShortName(ctx, short); row != nil {
			setID = row.ID
		}
	}
	if setID != 0 {
		_ = r.store.UninstallStickerSet(ctx, uid, setID)
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesReorderStickerSets(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesReorderStickerSetsRequest)
	_ = r.store.ReorderUserStickerSets(ctx, uid, in.Order)
	return tl.FromBool(true), nil
}

func (r *Router) messagesToggleStickerSets(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesToggleStickerSetsRequest)
	for _, s := range in.Stickersets {
		id, short := inputStickerSetID(s)
		if id == 0 && short != "" {
			if row, _ := r.store.GetStickerSetByShortName(ctx, short); row != nil {
				id = row.ID
			}
		}
		if id == 0 {
			continue
		}
		if in.Uninstall {
			_ = r.store.UninstallStickerSet(ctx, uid, id)
		} else {
			_ = r.store.InstallStickerSet(ctx, uid, id, in.Archive)
		}
	}
	return tl.FromBool(true), nil
}

func inputDocID(id tl.InputDocumentClass) int64 {
	if d, ok := id.(*tl.InputDocument); ok {
		return d.Id
	}
	return 0
}

func (r *Router) messagesSaveGif(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSaveGifRequest)
	if did := inputDocID(in.Id); did != 0 {
		_ = r.store.SaveGif(ctx, uid, did, tl.IsTrue(in.Unsave))
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesSaveRecentSticker(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSaveRecentStickerRequest)
	kind := "recent"
	if in.Attached {
		kind = "attached"
	}
	if did := inputDocID(in.Id); did != 0 {
		_ = r.store.SetStickerState(ctx, uid, kind, did, tl.IsTrue(in.Unsave))
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesClearRecentStickers(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesClearRecentStickersRequest)
	kind := "recent"
	if in.Attached {
		kind = "attached"
	}
	_ = r.store.ClearStickerState(ctx, uid, kind)
	return tl.FromBool(true), nil
}

func (r *Router) messagesFaveSticker(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesFaveStickerRequest)
	if did := inputDocID(in.Id); did != 0 {
		_ = r.store.SetStickerState(ctx, uid, "faved", did, tl.IsTrue(in.Unfave))
	}
	return tl.FromBool(true), nil
}

func stickerSetRowToCovered(row store.StickerSetRow) tl.StickerSetCoveredClass {
	return &tl.StickerSetNoCovered{
		Set: &tl.StickerSet{
			Id:            row.ID,
			AccessHash:    row.AccessHash,
			Title:         row.Title,
			ShortName:     row.ShortName,
			Masks:         row.IsMask,
			Emojis:        row.IsEmoji,
			Archived:      row.Archived,
			Count:         row.Count,
			InstalledDate: tl.Ptr(int32(time.Now().Unix())),
		},
	}
}

func (r *Router) messagesGetArchivedStickers(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListInstalledStickerSets(ctx, uid, true)
	sets := make([]tl.StickerSetCoveredClass, 0, len(rows))
	for _, row := range rows {
		sets = append(sets, stickerSetRowToCovered(row))
	}
	return &tl.MessagesArchivedStickers{Count: int32(len(sets)), Sets: sets}, nil
}

func (r *Router) messagesSearchStickerSets(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	q := ""
	switch v := req.(type) {
	case *tl.MessagesSearchStickerSetsRequest:
		q = v.Q
	case *tl.MessagesSearchEmojiStickerSetsRequest:
		q = v.Q
	}
	rows, _ := r.store.SearchStickerSets(ctx, q, 20)
	sets := make([]tl.StickerSetCoveredClass, 0, len(rows))
	for _, row := range rows {
		sets = append(sets, stickerSetRowToCovered(row))
	}
	return &tl.MessagesFoundStickerSets{Hash: 1, Sets: sets}, nil
}

func (r *Router) messagesGetMyStickers(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListInstalledStickerSets(ctx, uid, false)
	sets := make([]tl.StickerSetCoveredClass, 0, len(rows))
	for _, row := range rows {
		sets = append(sets, stickerSetRowToCovered(row))
	}
	return &tl.MessagesMyStickers{Count: int32(len(sets)), Sets: sets}, nil
}

// --- Views & Read Receipts ---

func (r *Router) messagesGetMessagesViews(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetMessagesViewsRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	counts, _ := r.store.IncrementMessageViews(ctx, pt, pid, in.Id, tl.IsTrue(in.Increment))
	views := make([]tl.MessageViewsClass, 0, len(in.Id))
	for _, id := range in.Id {
		v := counts[id]
		if v == 0 {
			v = 1
		}
		views = append(views, &tl.MessageViews{Views: tl.Ptr(v), Forwards: tl.Ptr(int32(0))})
	}
	return &tl.MessagesMessageViews{Views: views}, nil
}

func (r *Router) messagesGetMessageReadParticipants(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetMessageReadParticipantsRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	rows, _ := r.store.ListMessageReadParticipants(ctx, pt, pid, in.MsgId)
	out := make([]tl.ReadParticipantDateClass, 0, len(rows))
	for _, row := range rows {
		out = append(out, &tl.ReadParticipantDate{UserId: row.UserID, Date: int32(row.ReadAt.Unix())})
	}
	return &tl.VectorObject[tl.ReadParticipantDateClass]{Items: out}, nil
}

func (r *Router) messagesGetOutboxReadDate(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetOutboxReadDateRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	rows, _ := r.store.ListMessageReadParticipants(ctx, pt, pid, in.MsgId)
	dt := int32(time.Now().Unix())
	if len(rows) > 0 {
		dt = int32(rows[0].ReadAt.Unix())
	}
	return &tl.OutboxReadDate{Date: dt}, nil
}

// --- Chat Settings (TTL / NoForwards / Theme / WallPaper / SendAs / Translations) ---

func (r *Router) messagesSetHistoryTTL(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSetHistoryTTLRequest)
	if pt, pid, err := resolveInputPeer(sc, in.Peer); err == nil {
		_ = r.store.UpdateChatSetting(ctx, pt, pid, "history_ttl = $3", in.Period)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesSetDefaultHistoryTTL(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSetDefaultHistoryTTLRequest)
	_ = r.store.SetKV(ctx, uid, "settings", "default_history_ttl", in.Period)
	return tl.FromBool(true), nil
}

func (r *Router) messagesGetDefaultHistoryTTL(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	var period int32
	_, _ = r.store.GetKV(ctx, uid, "settings", "default_history_ttl", &period)
	return &tl.DefaultHistoryTTL{Period: period}, nil
}

func (r *Router) messagesToggleNoForwards(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesToggleNoForwardsRequest)
	if pt, pid, err := resolveInputPeer(sc, in.Peer); err == nil {
		_ = r.store.UpdateChatSetting(ctx, pt, pid, "noforwards = $3", tl.IsTrue(in.Enabled))
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesSetChatTheme(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSetChatThemeRequest)
	if pt, pid, err := resolveInputPeer(sc, in.Peer); err == nil {
		theme := ""
		if it, ok := in.Theme.(*tl.InputChatTheme); ok {
			theme = it.Emoticon
		}
		_ = r.store.UpdateChatSetting(ctx, pt, pid, "theme = $3", theme)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesSetChatWallPaper(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSetChatWallPaperRequest)
	if pt, pid, err := resolveInputPeer(sc, in.Peer); err == nil {
		wp := ""
		if in.Wallpaper != nil {
			wp = fmt.Sprintf("%T", in.Wallpaper)
		}
		_ = r.store.UpdateChatSetting(ctx, pt, pid, "wallpaper = $3", wp)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesSaveDefaultSendAs(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSaveDefaultSendAsRequest)
	if pt, pid, err := resolveInputPeer(sc, in.Peer); err == nil {
		spt, spid, _ := resolveInputPeer(sc, in.SendAs)
		_ = r.store.SetKV(ctx, uid, "default_send_as", fmt.Sprintf("%d:%d", pt, pid), map[string]any{"pt": spt, "pid": spid})
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesTogglePeerTranslations(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesTogglePeerTranslationsRequest)
	if pt, pid, err := resolveInputPeer(sc, in.Peer); err == nil {
		_ = r.store.SetKV(ctx, uid, "peer_translations_disabled", fmt.Sprintf("%d:%d", pt, pid), in.Disabled)
	}
	return tl.FromBool(true), nil
}

// --- Fact Check, ToDo, Quick Replies & Saved Dialogs ---

func (r *Router) messagesEditFactCheck(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesEditFactCheckRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	txt := ""
	if tw, ok := in.Text.(*tl.TextWithEntities); ok {
		txt = tw.Text
	}
	_, _ = r.store.SetFactCheck(ctx, pt, pid, in.MsgId, "US", txt)
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesDeleteFactCheck(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesDeleteFactCheckRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	_ = r.store.DeleteFactCheck(ctx, pt, pid, in.MsgId)
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesGetFactCheck(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetFactCheckRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	out := make([]tl.FactCheckClass, 0, len(in.MsgId))
	for _, mid := range in.MsgId {
		fc, _ := r.store.GetFactCheck(ctx, pt, pid, mid)
		if fc != nil {
			out = append(out, &tl.FactCheck{
				Country: tl.Ptr(fc.Country),
				Text:    &tl.TextWithEntities{Text: fc.Text},
				Hash:    fc.Hash,
			})
		} else {
			out = append(out, &tl.FactCheck{})
		}
	}
	return &tl.VectorObject[tl.FactCheckClass]{Items: out}, nil
}

func (r *Router) messagesToggleTodoCompleted(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesToggleTodoCompletedRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	_ = r.store.SetTodoCompleted(ctx, pt, pid, in.MsgId, in.Completed, in.Incompleted, uid)
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesAppendTodoList(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesAppendTodoListRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	items := map[int32]string{}
	for _, it := range in.List {
		if ti, ok := it.(*tl.TodoItem); ok {
			t := ""
			if tw, ok2 := ti.Title.(*tl.TextWithEntities); ok2 {
				t = tw.Text
			}
			items[ti.Id] = t
		}
	}
	_ = r.store.UpsertTodoItems(ctx, pt, pid, in.MsgId, items)
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesGetQuickReplies(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListQuickReplies(ctx, uid)
	out := make([]tl.QuickReplyClass, 0, len(rows))
	for _, row := range rows {
		out = append(out, &tl.QuickReply{
			ShortcutId: row.ShortcutID,
			Shortcut:   row.Shortcut,
			Count:      row.Count,
		})
	}
	return &tl.MessagesQuickReplies{QuickReplies: out}, nil
}

func (r *Router) messagesEditQuickReplyShortcut(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesEditQuickReplyShortcutRequest)
	_ = r.store.EditQuickReplyShortcut(ctx, uid, in.ShortcutId, in.Shortcut)
	return tl.FromBool(true), nil
}

func (r *Router) messagesDeleteQuickReplyShortcut(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesDeleteQuickReplyShortcutRequest)
	_ = r.store.DeleteQuickReplyShortcut(ctx, uid, in.ShortcutId)
	return tl.FromBool(true), nil
}

func (r *Router) messagesReorderQuickReplies(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesReorderQuickRepliesRequest)
	_ = r.store.ReorderQuickReplies(ctx, uid, in.Order)
	return tl.FromBool(true), nil
}

func (r *Router) messagesToggleSavedDialogPin(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesToggleSavedDialogPinRequest)
	if idp, ok := in.Peer.(*tl.InputDialogPeer); ok {
		if pt, pid, err := resolveInputPeer(sc, idp.Peer); err == nil {
			_ = r.store.ToggleSavedDialogPin(ctx, uid, pt, pid, in.Pinned)
		}
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesGetPinnedSavedDialogs(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListPinnedSavedDialogs(ctx, uid)
	dialogs := make([]tl.SavedDialogClass, 0, len(rows))
	for _, row := range rows {
		dialogs = append(dialogs, &tl.SavedDialog{
			Pinned:     row.Pinned,
			Peer:       peerToTL(row.PeerType, row.PeerID),
			TopMessage: row.TopMsgID,
		})
	}
	return &tl.MessagesSavedDialogs{Dialogs: dialogs}, nil
}

func (r *Router) messagesGetSavedHistory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetSavedHistoryRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	rows, _ := r.store.GetHistory(ctx, uid, pt, pid, in.OffsetId, in.AddOffset, in.Limit, in.MaxId, in.MinId)
	msgs := make([]tl.MessageClass, 0, len(rows))
	for _, row := range rows {
		msgs = append(msgs, r.messageRowToTL(row))
	}
	users, chats := r.collectPeersForMessages(ctx, uid, rows, nil, nil)
	return &tl.MessagesMessages{Messages: msgs, Chats: chats, Users: users}, nil
}

// --- Inline Bots, Callback Answers, Prepared Inline Messages, Widgets ---

func (r *Router) messagesSetInlineBotResults(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSetInlineBotResultsRequest)
	next := ""
	if in.NextOffset != nil {
		next = *in.NextOffset
	}
	raw, _ := json.Marshal(in.Results)
	_ = r.store.SaveBotInlineResults(ctx, in.QueryId, uid, uid, raw, next, in.CacheTime)
	return tl.FromBool(true), nil
}

func (r *Router) messagesGetInlineBotResults(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	qid := mediaRandomSeq.Add(1)
	raw, off, ct, _ := r.store.GetBotInlineResults(ctx, qid)
	_ = raw
	var next *string
	if off != "" {
		next = tl.Ptr(off)
	}
	return &tl.MessagesBotResults{QueryId: qid, NextOffset: next, CacheTime: ct}, nil
}

func (r *Router) messagesSetBotCallbackAnswer(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSetBotCallbackAnswerRequest)
	msg, url := "", ""
	if in.Message != nil {
		msg = *in.Message
	}
	if in.Url != nil {
		url = *in.Url
	}
	_ = r.store.SetBotCallbackAnswer(ctx, in.QueryId, msg, url, in.Alert, in.CacheTime)
	return tl.FromBool(true), nil
}

func (r *Router) messagesGetBotCallbackAnswer(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetBotCallbackAnswerRequest)
	qid := int64(in.MsgId)
	msg, url, alert, ct, _ := r.store.GetBotCallbackAnswer(ctx, qid)
	var msgPtr, urlPtr *string
	if msg != "" {
		msgPtr = tl.Ptr(msg)
	}
	if url != "" {
		urlPtr = tl.Ptr(url)
	}
	return &tl.MessagesBotCallbackAnswer{
		Alert:     alert,
		HasUrl:    url != "",
		Message:   msgPtr,
		Url:       urlPtr,
		CacheTime: ct,
	}, nil
}

func (r *Router) messagesSavePreparedInlineMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSavePreparedInlineMessageRequest)
	pid, _ := resolveInputUserID(sc, in.UserId)
	id := randomHex(8)
	exp := int32(time.Now().Unix()) + 3600
	title := "Prepared Inline Result"
	msgText := "Prepared inline message"
	switch res := in.Result.(type) {
	case *tl.InputBotInlineResult:
		if res.Title != nil {
			title = *res.Title
		}
		if sm, ok := res.SendMessage.(*tl.InputBotInlineMessageText); ok {
			msgText = sm.Message
		}
	}
	payload, _ := json.Marshal(map[string]string{"title": title, "message": msgText})
	_ = r.store.SavePreparedInlineMessage(ctx, id, uid, pid, payload, exp)
	return &tl.MessagesBotPreparedInlineMessage{Id: id, ExpireDate: exp}, nil
}

func (r *Router) messagesGetPreparedInlineMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetPreparedInlineMessageRequest)
	raw, _ := r.store.GetPreparedInlineMessage(ctx, in.Id)
	title := "Prepared"
	msgText := "Prepared message"
	if len(raw) > 0 {
		var saved struct {
			Title   string `json:"title"`
			Message string `json:"message"`
		}
		if json.Unmarshal(raw, &saved) == nil {
			if saved.Title != "" {
				title = saved.Title
			}
			if saved.Message != "" {
				msgText = saved.Message
			}
		}
	}
	return &tl.MessagesPreparedInlineMessage{
		QueryId: mediaRandomSeq.Add(1),
		Result: &tl.BotInlineResult{
			Id:          in.Id,
			Type:        "article",
			Title:       tl.Ptr(title),
			SendMessage: &tl.BotInlineMessageText{Message: msgText},
		},
		CacheTime: 60,
	}, nil
}

func (r *Router) messagesEditWidgetData(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesEditWidgetDataRequest)
	_, _ = r.store.UpsertWidgetData(ctx, in.WidgetId, uid, 0, 0, 0, in.PublicData, "")
	return tl.FromBool(true), nil
}

func (r *Router) messagesEditMessageWidgetData(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesEditMessageWidgetDataRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	pub, chat := "", ""
	if in.PublicData != nil {
		pub = *in.PublicData
	}
	if in.ChatData != nil {
		chat = *in.ChatData
	}
	wid := int64(pt)<<48 | (pid << 24) | int64(in.Id)
	_, _ = r.store.UpsertWidgetData(ctx, wid, uid, pt, pid, in.Id, pub, chat)
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesGetWidgetPublicData(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetWidgetPublicDataRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	data, h, found := r.store.GetWidgetPublicData(ctx, pt, pid, in.MsgId, 0)
	if !found || h == in.Hash {
		return &tl.MessagesWidgetPublicDataNotModified{Period: 60}, nil
	}
	return &tl.MessagesWidgetPublicData{Hash: h, Data: data, Period: 60}, nil
}

func (r *Router) messagesSetBotWidgetQueryAnswer(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSetBotWidgetQueryAnswerRequest)
	res := ""
	if in.Result != nil {
		res = *in.Result
	}
	_ = r.store.SetBotCallbackAnswer(ctx, in.QueryId, res, "", false, 10)
	return tl.FromBool(true), nil
}

func (r *Router) messagesGetBotWidgetQueryAnswer(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesBotWidgetQueryAnswer{}, nil
}

// --- Remaining Static/Domain Getters ---

func (r *Router) messagesGetDocumentByHash(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.DocumentEmpty{Id: 0}, nil
}

func (r *Router) messagesGetMessageEditData(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesMessageEditData{}, nil
}

func (r *Router) messagesGetMaskStickers(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesAllStickers{Hash: 1}, nil
}

func (r *Router) messagesGetAttachedStickers(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.StickerSetCoveredClass]{}, nil
}

func (r *Router) messagesGetGameHighScores(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesHighScores{}, nil
}

func (r *Router) messagesGetCommonChats(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesChats{}, nil
}

func (r *Router) messagesEmptyMedia(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessageMediaEmpty{}, nil
}

func (r *Router) messagesGetSplitRanges(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.MessageRangeClass]{}, nil
}

func (r *Router) messagesGetOnlines(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.ChatOnlines{Onlines: 1}, nil
}

func (r *Router) messagesGetEmojiKeywords(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetEmojiKeywordsRequest)
	return &tl.EmojiKeywordsDifference{LangCode: in.LangCode, FromVersion: 0, Version: 1}, nil
}

func (r *Router) messagesGetEmojiKeywordsDifference(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetEmojiKeywordsDifferenceRequest)
	return &tl.EmojiKeywordsDifference{LangCode: in.LangCode, FromVersion: in.FromVersion, Version: 1}, nil
}

func (r *Router) messagesGetEmojiKeywordsLanguages(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetEmojiKeywordsLanguagesRequest)
	out := make([]tl.EmojiLanguageClass, 0, len(in.LangCodes))
	for _, code := range in.LangCodes {
		out = append(out, &tl.EmojiLanguage{LangCode: code})
	}
	return &tl.VectorObject[tl.EmojiLanguageClass]{Items: out}, nil
}

func (r *Router) messagesGetEmojiURL(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.EmojiURL{Url: "https://t.me"}, nil
}

func (r *Router) messagesUrlAuthResult(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.UrlAuthResultDefault{}, nil
}

func (r *Router) messagesGetOldFeaturedStickers(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesFeaturedStickers{Hash: 1}, nil
}

func (r *Router) messagesGetFeaturedEmojiStickers(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesFeaturedStickers{Hash: 1}, nil
}

func (r *Router) messagesGetDiscussionMessage(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesDiscussionMessage{}, nil
}

func (r *Router) messagesCheckHistoryImport(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesHistoryImportParsed{Group: true, Title: tl.Ptr("Imported Chat")}, nil
}

func (r *Router) messagesInitHistoryImport(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesHistoryImport{Id: mediaRandomSeq.Add(1)}, nil
}

func (r *Router) messagesCheckHistoryImportPeer(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesCheckedHistoryImportPeer{ConfirmText: "Import messages into this chat?"}, nil
}

func (r *Router) messagesGetSearchResultsCalendar(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesSearchResultsCalendar{}, nil
}

func (r *Router) messagesGetSearchResultsPositions(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetSearchResultsPositionsRequest)
	return r.buildSearchResultsPositions(ctx, uid, sc, in)
}

func (r *Router) messagesGetAttachMenuBot(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetAttachMenuBotRequest)
	botID, _ := resolveInputUserID(sc, in.Bot)
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.AttachMenuBotsBot{
		Bot:   &tl.AttachMenuBot{BotId: botID, ShortName: "bot"},
		Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) messagesWebViewResult(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.WebViewResultUrl{QueryId: tl.Ptr(mediaRandomSeq.Add(1)), Url: "http://127.0.0.1:8080/webapp"}, nil
}

func (r *Router) messagesSendWebViewResultMessage(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.WebViewMessageSent{}, nil
}

func (r *Router) messagesGetCustomEmojiDocuments(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.DocumentClass]{}, nil
}

func (r *Router) messagesGetEmojiGroups(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesEmojiGroups{Hash: 1}, nil
}

func (r *Router) messagesSearchCustomEmoji(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.EmojiList{Hash: 1}, nil
}

func (r *Router) messagesGetBotApp(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesBotApp{App: &tl.BotAppNotModified{}}, nil
}

func (r *Router) messagesReportSponsoredMessage(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.ChannelsSponsoredMessageReportResultReported{}, nil
}

func (r *Router) messagesGetSponsoredMessages(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesSponsoredMessagesEmpty{}, nil
}

func (r *Router) messagesSearchStickers(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesFoundStickers{Hash: 1}, nil
}

func (r *Router) messagesGetEmojiGameInfo(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesEmojiGameUnavailable{}, nil
}

func (r *Router) messagesSetBotGuestChatResult(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.InputBotInlineMessageID{DcId: int32(r.cfg.DCID), Id: 1, AccessHash: 1}, nil
}

func (r *Router) messagesGetShareThemeBackdrops(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.ShareThemeBackdropsNotModified{}, nil
}

func (r *Router) messagesStartBot(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesStartBotRequest)
	botID, err := resolveInputUserID(sc, in.Bot)
	if err != nil || botID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "BOT_INVALID"}
	}
	pt, pid := store.PeerTypeUser, botID
	if in.Peer != nil {
		if rpt, rpid, perr := resolveInputPeer(sc, in.Peer); perr == nil && rpid != 0 {
			pt, pid = rpt, rpid
		}
	}
	cmd := "/start"
	if s := strings.TrimSpace(in.StartParam); s != "" {
		cmd = "/start " + s
	}
	rid := in.RandomId
	if rid == 0 {
		rid = time.Now().UnixNano()
	}
	return r.deliverMessage(ctx, sc, uid, pt, pid, rid, cmd, "", nil, nil, 0)
}

func (r *Router) messagesGetVoipModels(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.VoipModelClass]{}, nil
}
