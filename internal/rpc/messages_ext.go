package rpc

import (
	"context"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerMessagesExt() {
	// Bool handlers
	boolReqs := []tl.Function{
		&tl.MessagesReportSpamRequest{},
		&tl.MessagesUninstallStickerSetRequest{},
		&tl.MessagesReorderStickerSetsRequest{},
		&tl.MessagesSaveGifRequest{},
		&tl.MessagesSetInlineBotResultsRequest{},
		&tl.MessagesEditInlineBotMessageRequest{},
		&tl.MessagesSetBotCallbackAnswerRequest{},
		&tl.MessagesReadFeaturedStickersRequest{},
		&tl.MessagesSaveRecentStickerRequest{},
		&tl.MessagesClearRecentStickersRequest{},
		&tl.MessagesSetInlineGameScoreRequest{},
		&tl.MessagesSetBotShippingResultsRequest{},
		&tl.MessagesSetBotPrecheckoutResultsRequest{},
		&tl.MessagesFaveStickerRequest{},
		&tl.MessagesToggleStickerSetsRequest{},
		&tl.MessagesHidePeerSettingsBarRequest{},
		&tl.MessagesReadDiscussionRequest{},
		&tl.MessagesStartHistoryImportRequest{},
		&tl.MessagesSaveDefaultSendAsRequest{},
		&tl.MessagesToggleBotInAttachMenuRequest{},
		&tl.MessagesProlongWebViewRequest{},
		&tl.MessagesSetDefaultHistoryTTLRequest{},
		&tl.MessagesTogglePeerTranslationsRequest{},
		&tl.MessagesToggleSavedDialogPinRequest{},
		&tl.MessagesReorderPinnedSavedDialogsRequest{},
		&tl.MessagesReorderQuickRepliesRequest{},
		&tl.MessagesCheckQuickReplyShortcutRequest{},
		&tl.MessagesEditQuickReplyShortcutRequest{},
		&tl.MessagesDeleteQuickReplyShortcutRequest{},
		&tl.MessagesViewSponsoredMessageRequest{},
		&tl.MessagesClickSponsoredMessageRequest{},
		&tl.MessagesReportMessagesDeliveryRequest{},
		&tl.MessagesReadSavedHistoryRequest{},
		&tl.MessagesDeclineUrlAuthRequest{},
		&tl.MessagesCheckUrlAuthMatchCodeRequest{},
		&tl.MessagesReportReadMetricsRequest{},
		&tl.MessagesReportMusicListenRequest{},
		&tl.MessagesSetShareThemeRequest{},
		&tl.MessagesSetBotWidgetQueryAnswerRequest{},
		&tl.MessagesEditInlineBotMessageWidgetDataRequest{},
		&tl.MessagesEditWidgetDataRequest{},
		&tl.MessagesInviteUsersToBotRequest{},
		&tl.MessagesReportFeedEventsRequest{},
		&tl.MessagesReportNotSpamRequest{},
	}
	for _, fn := range boolReqs {
		r.register(fn, r.messagesBoolOK)
	}

	// Empty / passthrough Updates handlers
	updReqs := []tl.Function{
		&tl.MessagesStartBotRequest{},
		&tl.MessagesSendInlineBotResultRequest{},
		&tl.MessagesSetGameScoreRequest{},
		&tl.MessagesSendScreenshotNotificationRequest{},
		&tl.MessagesSetHistoryTTLRequest{},
		&tl.MessagesSetChatThemeRequest{},
		&tl.MessagesToggleNoForwardsRequest{},
		&tl.MessagesSendWebViewDataRequest{},
		&tl.MessagesGetExtendedMediaRequest{},
		&tl.MessagesSendBotRequestedPeerRequest{},
		&tl.MessagesSetChatWallPaperRequest{},
		&tl.MessagesSendQuickReplyMessagesRequest{},
		&tl.MessagesDeleteQuickReplyMessagesRequest{},
		&tl.MessagesEditFactCheckRequest{},
		&tl.MessagesDeleteFactCheckRequest{},
		&tl.MessagesToggleTodoCompletedRequest{},
		&tl.MessagesAppendTodoListRequest{},
		&tl.MessagesToggleSuggestedPostApprovalRequest{},
		&tl.MessagesEditMessageWidgetDataRequest{},
	}
	for _, fn := range updReqs {
		r.register(fn, r.messagesEmptyUpdates)
	}

	// Empty Messages list handlers
	msgReqs := []tl.Function{
		&tl.MessagesGetUnreadMentionsRequest{},
		&tl.MessagesGetRecentLocationsRequest{},
		&tl.MessagesGetRepliesRequest{},
		&tl.MessagesSearchSentMediaRequest{},
		&tl.MessagesGetSavedHistoryRequest{},
		&tl.MessagesGetQuickReplyMessagesRequest{},
		&tl.MessagesGetPersonalChannelHistoryRequest{},
		&tl.MessagesGetRichMessageRequest{},
	}
	for _, fn := range msgReqs {
		r.register(fn, r.messagesEmptyMessages)
	}

	// Affected* handlers
	r.register(&tl.MessagesReadMessageContentsRequest{}, r.messagesReadMessageContents)
	r.register(&tl.MessagesReadMentionsRequest{}, r.messagesEmptyAffectedHistory)
	r.register(&tl.MessagesDeleteSavedHistoryRequest{}, r.messagesEmptyAffectedHistory)
	r.register(&tl.MessagesDeletePhoneCallHistoryRequest{}, r.messagesDeletePhoneCallHistory)

	// Remaining specialized typed RPCs
	r.register(&tl.MessagesReceivedMessagesRequest{}, r.messagesReceivedMessages)
	r.register(&tl.MessagesReportRequest{}, r.messagesReport)
	r.register(&tl.MessagesGetWebPagePreviewRequest{}, r.messagesGetWebPagePreview)
	r.register(&tl.MessagesInstallStickerSetRequest{}, r.messagesInstallStickerSet)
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
	r.register(&tl.MessagesSearchStickerSetsRequest{}, r.messagesSearchStickerSets)
	r.register(&tl.MessagesSearchEmojiStickerSetsRequest{}, r.messagesSearchStickerSets)
	r.register(&tl.MessagesGetSplitRangesRequest{}, r.messagesGetSplitRanges)
	r.register(&tl.MessagesGetOnlinesRequest{}, r.messagesGetOnlines)
	r.register(&tl.MessagesGetEmojiKeywordsRequest{}, r.messagesGetEmojiKeywords)
	r.register(&tl.MessagesGetEmojiKeywordsDifferenceRequest{}, r.messagesGetEmojiKeywordsDifference)
	r.register(&tl.MessagesGetEmojiKeywordsLanguagesRequest{}, r.messagesGetEmojiKeywordsLanguages)
	r.register(&tl.MessagesGetEmojiURLRequest{}, r.messagesGetEmojiURL)
	r.register(&tl.MessagesRequestUrlAuthRequest{}, r.messagesUrlAuthResult)
	r.register(&tl.MessagesAcceptUrlAuthRequest{}, r.messagesUrlAuthResult)
	r.register(&tl.MessagesGetOldFeaturedStickersRequest{}, r.messagesGetOldFeaturedStickers)
	r.register(&tl.MessagesGetFeaturedEmojiStickersRequest{}, r.messagesGetFeaturedEmojiStickers)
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
	r.register(&tl.MessagesGetCustomEmojiDocumentsRequest{}, r.messagesGetCustomEmojiDocuments)
	r.register(&tl.MessagesGetEmojiStickersRequest{}, r.messagesGetMaskStickers)
	r.register(&tl.MessagesGetDefaultHistoryTTLRequest{}, r.messagesGetDefaultHistoryTTL)
	r.register(&tl.MessagesGetEmojiGroupsRequest{}, r.messagesGetEmojiGroups)
	r.register(&tl.MessagesGetEmojiStatusGroupsRequest{}, r.messagesGetEmojiGroups)
	r.register(&tl.MessagesGetEmojiProfilePhotoGroupsRequest{}, r.messagesGetEmojiGroups)
	r.register(&tl.MessagesGetEmojiStickerGroupsRequest{}, r.messagesGetEmojiGroups)
	r.register(&tl.MessagesSearchCustomEmojiRequest{}, r.messagesSearchCustomEmoji)
	r.register(&tl.MessagesGetBotAppRequest{}, r.messagesGetBotApp)
	r.register(&tl.MessagesGetPinnedSavedDialogsRequest{}, r.messagesGetSavedDialogsEmpty)
	r.register(&tl.MessagesGetSavedDialogsByIDRequest{}, r.messagesGetSavedDialogsEmpty)
	r.register(&tl.MessagesGetOutboxReadDateRequest{}, r.messagesGetOutboxReadDate)
	r.register(&tl.MessagesGetQuickRepliesRequest{}, r.messagesGetQuickReplies)
	r.register(&tl.MessagesGetMyStickersRequest{}, r.messagesGetMyStickers)
	r.register(&tl.MessagesGetFactCheckRequest{}, r.messagesGetFactCheck)
	r.register(&tl.MessagesReportSponsoredMessageRequest{}, r.messagesReportSponsoredMessage)
	r.register(&tl.MessagesGetSponsoredMessagesRequest{}, r.messagesGetSponsoredMessages)
	r.register(&tl.MessagesSavePreparedInlineMessageRequest{}, r.messagesSavePreparedInlineMessage)
	r.register(&tl.MessagesGetPreparedInlineMessageRequest{}, r.messagesGetPreparedInlineMessage)
	r.register(&tl.MessagesSearchStickersRequest{}, r.messagesSearchStickers)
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

func (r *Router) messagesReadMessageContents(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesReadMessageContentsRequest)
	return &tl.MessagesAffectedMessages{Pts: 1, PtsCount: int32(len(in.Id))}, nil
}

func (r *Router) messagesDeletePhoneCallHistory(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesAffectedFoundMessages{Pts: 1}, nil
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

func (r *Router) messagesGetWebPagePreview(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesWebPagePreview{Media: &tl.MessageMediaEmpty{}}, nil
}

func (r *Router) messagesInstallStickerSet(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesStickerSetInstallResultSuccess{}, nil
}

func (r *Router) messagesGetMessagesViews(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetMessagesViewsRequest)
	views := make([]tl.MessageViewsClass, 0, len(in.Id))
	for range in.Id {
		views = append(views, &tl.MessageViews{Views: tl.Ptr(int32(1)), Forwards: tl.Ptr(int32(0))})
	}
	return &tl.MessagesMessageViews{Views: views}, nil
}

func (r *Router) messagesGetDocumentByHash(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.DocumentEmpty{Id: 0}, nil
}

func (r *Router) messagesGetInlineBotResults(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesBotResults{QueryId: mediaRandomSeq.Add(1), CacheTime: 60}, nil
}

func (r *Router) messagesGetMessageEditData(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesMessageEditData{}, nil
}

func (r *Router) messagesGetBotCallbackAnswer(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesBotCallbackAnswer{CacheTime: 10}, nil
}

func (r *Router) messagesGetArchivedStickers(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesArchivedStickers{}, nil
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

func (r *Router) messagesGetWebPage(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetWebPageRequest)
	return &tl.MessagesWebPage{
		Webpage: &tl.WebPageEmpty{Id: 1, Url: tl.Ptr(in.Url)},
	}, nil
}

func (r *Router) messagesEmptyMedia(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessageMediaEmpty{}, nil
}

func (r *Router) messagesSearchStickerSets(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesFoundStickerSets{Hash: 1}, nil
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

func (r *Router) messagesGetMessageReadParticipants(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.ReadParticipantDateClass]{}, nil
}

func (r *Router) messagesGetSearchResultsCalendar(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesSearchResultsCalendar{}, nil
}

func (r *Router) messagesGetSearchResultsPositions(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesSearchResultsPositions{}, nil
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

func (r *Router) messagesGetDefaultHistoryTTL(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.DefaultHistoryTTL{Period: 0}, nil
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

func (r *Router) messagesGetSavedDialogsEmpty(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesSavedDialogs{}, nil
}

func (r *Router) messagesGetOutboxReadDate(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.OutboxReadDate{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) messagesGetQuickReplies(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesQuickReplies{}, nil
}

func (r *Router) messagesGetMyStickers(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesMyStickers{}, nil
}

func (r *Router) messagesGetFactCheck(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.FactCheckClass]{}, nil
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

func (r *Router) messagesSavePreparedInlineMessage(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesBotPreparedInlineMessage{
		Id:         randomHex(8),
		ExpireDate: int32(time.Now().Unix()) + 3600,
	}, nil
}

func (r *Router) messagesGetPreparedInlineMessage(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesPreparedInlineMessage{
		QueryId: mediaRandomSeq.Add(1),
		Result: &tl.BotInlineResult{
			Id:          "1",
			Type:        "article",
			SendMessage: &tl.BotInlineMessageText{Message: "Prepared message"},
		},
		CacheTime: 60,
	}, nil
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

func (r *Router) messagesGetBotWidgetQueryAnswer(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesBotWidgetQueryAnswer{}, nil
}

func (r *Router) messagesGetWidgetPublicData(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesWidgetPublicDataNotModified{Period: 60}, nil
}

func (r *Router) messagesGetVoipModels(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.VoipModelClass]{}, nil
}
