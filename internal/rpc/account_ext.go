package rpc

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerAccountExt() {
	r.register(&tl.AccountRegisterDeviceRequest{}, r.accountRegisterDevice)
	r.register(&tl.AccountUnregisterDeviceRequest{}, r.accountUnregisterDevice)
	r.register(&tl.AccountResetNotifySettingsRequest{}, r.accountBoolOK)
	r.register(&tl.AccountReportPeerRequest{}, r.accountBoolOK)
	r.register(&tl.AccountDeleteAccountRequest{}, r.accountDeleteAccount)
	r.register(&tl.AccountSetAccountTTLRequest{}, r.accountSetAccountTTL)
	r.register(&tl.AccountSendChangePhoneCodeRequest{}, r.accountSentCodeStub)
	r.register(&tl.AccountChangePhoneRequest{}, r.accountChangePhone)
	r.register(&tl.AccountUpdateDeviceLockedRequest{}, r.accountBoolOK)
	r.register(&tl.AccountGetPasswordSettingsRequest{}, r.accountGetPasswordSettings)
	r.register(&tl.AccountSendConfirmPhoneCodeRequest{}, r.accountSentCodeStub)
	r.register(&tl.AccountConfirmPhoneRequest{}, r.accountBoolOK)
	r.register(&tl.AccountGetTmpPasswordRequest{}, r.accountGetTmpPassword)
	r.register(&tl.AccountGetWebAuthorizationsRequest{}, r.accountGetWebAuthorizations)
	r.register(&tl.AccountResetWebAuthorizationRequest{}, r.accountBoolOK)
	r.register(&tl.AccountResetWebAuthorizationsRequest{}, r.accountBoolOK)
	r.register(&tl.AccountGetAllSecureValuesRequest{}, r.accountEmptySecureValues)
	r.register(&tl.AccountGetSecureValueRequest{}, r.accountEmptySecureValues)
	r.register(&tl.AccountSaveSecureValueRequest{}, r.accountSaveSecureValue)
	r.register(&tl.AccountDeleteSecureValueRequest{}, r.accountBoolOK)
	r.register(&tl.AccountGetAuthorizationFormRequest{}, r.accountGetAuthorizationForm)
	r.register(&tl.AccountAcceptAuthorizationRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSendVerifyPhoneCodeRequest{}, r.accountSentCodeStub)
	r.register(&tl.AccountVerifyPhoneRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSendVerifyEmailCodeRequest{}, r.accountSendVerifyEmailCode)
	r.register(&tl.AccountVerifyEmailRequest{}, r.accountVerifyEmail)
	r.register(&tl.AccountInitTakeoutSessionRequest{}, r.accountInitTakeoutSession)
	r.register(&tl.AccountFinishTakeoutSessionRequest{}, r.accountBoolOK)
	r.register(&tl.AccountConfirmPasswordEmailRequest{}, r.accountBoolOK)
	r.register(&tl.AccountResendPasswordEmailRequest{}, r.accountBoolOK)
	r.register(&tl.AccountCancelPasswordEmailRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSetContactSignUpNotificationRequest{}, r.accountSetContactSignUpNotification)
	r.register(&tl.AccountGetNotifyExceptionsRequest{}, r.accountEmptyUpdates)
	r.register(&tl.AccountUploadWallPaperRequest{}, r.accountUploadWallPaper)
	r.register(&tl.AccountSaveWallPaperRequest{}, r.accountBoolOK)
	r.register(&tl.AccountInstallWallPaperRequest{}, r.accountBoolOK)
	r.register(&tl.AccountResetWallPapersRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSaveAutoDownloadSettingsRequest{}, r.accountSaveAutoDownloadSettings)
	r.register(&tl.AccountUploadThemeRequest{}, r.accountUploadTheme)
	r.register(&tl.AccountCreateThemeRequest{}, r.accountCreateTheme)
	r.register(&tl.AccountUpdateThemeRequest{}, r.accountUpdateTheme)
	r.register(&tl.AccountSaveThemeRequest{}, r.accountBoolOK)
	r.register(&tl.AccountInstallThemeRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSetContentSettingsRequest{}, r.accountSetContentSettings)
	r.register(&tl.AccountGetMultiWallPapersRequest{}, r.accountGetMultiWallPapers)
	r.register(&tl.AccountSetGlobalPrivacySettingsRequest{}, r.accountSetGlobalPrivacySettings)
	r.register(&tl.AccountReportProfilePhotoRequest{}, r.accountBoolOK)
	r.register(&tl.AccountResetPasswordRequest{}, r.accountResetPassword)
	r.register(&tl.AccountDeclinePasswordResetRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSetAuthorizationTTLRequest{}, r.accountBoolOK)
	r.register(&tl.AccountChangeAuthorizationSettingsRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSaveRingtoneRequest{}, r.accountSaveRingtone)
	r.register(&tl.AccountUploadRingtoneRequest{}, r.accountUploadRingtone)
	r.register(&tl.AccountUpdateEmojiStatusRequest{}, r.accountUpdateEmojiStatus)
	r.register(&tl.AccountClearRecentEmojiStatusesRequest{}, r.accountBoolOK)
	r.register(&tl.AccountReorderUsernamesRequest{}, r.accountBoolOK)
	r.register(&tl.AccountToggleUsernameRequest{}, r.accountBoolOK)
	r.register(&tl.AccountGetAutoSaveSettingsRequest{}, r.accountGetAutoSaveSettings)
	r.register(&tl.AccountSaveAutoSaveSettingsRequest{}, r.accountBoolOK)
	r.register(&tl.AccountDeleteAutoSaveExceptionsRequest{}, r.accountBoolOK)
	r.register(&tl.AccountInvalidateSignInCodesRequest{}, r.accountBoolOK)
	r.register(&tl.AccountUpdateColorRequest{}, r.accountUpdateColor)
	r.register(&tl.AccountGetDefaultBackgroundEmojisRequest{}, r.accountEmptyEmojiList)
	r.register(&tl.AccountGetChannelDefaultEmojiStatusesRequest{}, r.accountEmptyEmojiStatuses)
	r.register(&tl.AccountGetChannelRestrictedStatusEmojisRequest{}, r.accountEmptyEmojiList)
	r.register(&tl.AccountUpdateBusinessWorkHoursRequest{}, r.accountKVSave("business_hours"))
	r.register(&tl.AccountUpdateBusinessLocationRequest{}, r.accountKVSave("business_location"))
	r.register(&tl.AccountUpdateBusinessGreetingMessageRequest{}, r.accountKVSave("business_greeting"))
	r.register(&tl.AccountUpdateBusinessAwayMessageRequest{}, r.accountKVSave("business_away"))
	r.register(&tl.AccountUpdateConnectedBotRequest{}, r.accountEmptyUpdates)
	r.register(&tl.AccountGetConnectedBotsRequest{}, r.accountGetConnectedBots)
	r.register(&tl.AccountGetBotBusinessConnectionRequest{}, r.accountEmptyUpdates)
	r.register(&tl.AccountUpdateBusinessIntroRequest{}, r.accountKVSave("business_intro"))
	r.register(&tl.AccountToggleConnectedBotPausedRequest{}, r.accountBoolOK)
	r.register(&tl.AccountDisablePeerConnectedBotRequest{}, r.accountBoolOK)
	r.register(&tl.AccountUpdateBirthdayRequest{}, r.accountKVSave("birthday"))
	r.register(&tl.AccountCreateBusinessChatLinkRequest{}, r.accountCreateBusinessChatLink)
	r.register(&tl.AccountEditBusinessChatLinkRequest{}, r.accountEditBusinessChatLink)
	r.register(&tl.AccountDeleteBusinessChatLinkRequest{}, r.accountBoolOK)
	r.register(&tl.AccountGetBusinessChatLinksRequest{}, r.accountGetBusinessChatLinks)
	r.register(&tl.AccountResolveBusinessChatLinkRequest{}, r.accountResolveBusinessChatLink)
	r.register(&tl.AccountUpdatePersonalChannelRequest{}, r.accountBoolOK)
	r.register(&tl.AccountToggleSponsoredMessagesRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSetReactionsNotifySettingsRequest{}, r.accountSetReactionsNotifySettings)
	r.register(&tl.AccountGetCollectibleEmojiStatusesRequest{}, r.accountEmptyEmojiStatuses)
	r.register(&tl.AccountGetPaidMessagesRevenueRequest{}, r.accountGetPaidMessagesRevenue)
	r.register(&tl.AccountToggleNoPaidMessagesExceptionRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSetMainProfileTabRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSaveMusicRequest{}, r.accountBoolOK)
	r.register(&tl.AccountGetSavedMusicIdsRequest{}, r.accountGetSavedMusicIds)
	r.register(&tl.AccountGetUniqueGiftChatThemesRequest{}, r.accountGetUniqueGiftChatThemes)
	r.register(&tl.AccountInitPasskeyRegistrationRequest{}, r.accountInitPasskeyRegistration)
	r.register(&tl.AccountRegisterPasskeyRequest{}, r.accountRegisterPasskey)
	r.register(&tl.AccountDeletePasskeyRequest{}, r.accountBoolOK)
	r.register(&tl.AccountConfirmBotConnectionRequest{}, r.accountBoolOK)
	r.register(&tl.AccountGetWebBrowserSettingsRequest{}, r.accountGetWebBrowserSettings)
	r.register(&tl.AccountUpdateWebBrowserSettingsRequest{}, r.accountGetWebBrowserSettings)
	r.register(&tl.AccountToggleWebBrowserSettingsExceptionRequest{}, r.accountEmptyUpdates)
	r.register(&tl.AccountDeleteWebBrowserSettingsExceptionsRequest{}, r.accountGetWebBrowserSettings)
	r.register(&tl.AccountRequestSimBindRequest{}, r.accountSentCodeStub)
	r.register(&tl.AccountConfirmSimBindRequest{}, r.accountEmptyUpdates)
	r.register(&tl.AccountRequestSimBindOutboundRequest{}, r.accountRequestSimBindOutbound)
	r.register(&tl.AccountConfirmSimBindOutboundRequest{}, r.accountEmptyUpdates)
	r.register(&tl.AccountGetSimBindStateRequest{}, r.accountEmptyUpdates)
	r.register(&tl.AccountReportSimStateRequest{}, r.accountEmptyUpdates)
	r.register(&tl.AccountReportSimBindDiagnosticsRequest{}, r.accountEmptyUpdates)
	r.register(&tl.AccountGetWallPaperRequest{}, r.accountGetWallPaper)
	r.register(&tl.AccountGetThemeRequest{}, r.accountGetTheme)
}

func (r *Router) accountBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountEmptyUpdates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) accountKVSave(key string) HandlerFunc {
	return func(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
		uid, err := requireAuth(sc)
		if err != nil {
			return nil, err
		}
		_ = r.store.SetKV(ctx, uid, "account", key, req)
		return tl.FromBool(true), nil
	}
}

func (r *Router) accountRegisterDevice(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountRegisterDeviceRequest)
	_ = r.store.RegisterDevice(ctx, uid, in.TokenType, in.Token, tl.IsTrue(in.AppSandbox), in.Secret, in.OtherUids)
	return tl.FromBool(true), nil
}

func (r *Router) accountUnregisterDevice(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUnregisterDeviceRequest)
	_ = r.store.UnregisterDevice(ctx, uid, in.TokenType, in.Token)
	return tl.FromBool(true), nil
}

func (r *Router) accountDeleteAccount(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	_ = r.store.UnbindAuthKey(ctx, sc.AuthKeyID)
	if sc.SetUserID != nil {
		sc.SetUserID(0)
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountSetAccountTTL(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSetAccountTTLRequest)
	if d, ok := in.Ttl.(*tl.AccountDaysTTL); ok {
		_ = r.store.SetKV(ctx, uid, "account", "ttl_days", d.Days)
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountSentCodeStub(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AuthSentCode{Type: &tl.AuthSentCodeTypeSms{Length: 5}, PhoneCodeHash: randomHex(16)}, nil
}

func (r *Router) accountChangePhone(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return r.userToTL(ctx, u, uid), nil
}

func (r *Router) accountGetPasswordSettings(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountPasswordSettings{}, nil
}

func (r *Router) accountGetTmpPassword(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountGetTmpPasswordRequest)
	tok := make([]byte, 32)
	_, _ = rand.Read(tok)
	return &tl.AccountTmpPassword{TmpPassword: tok, ValidUntil: int32(time.Now().Unix()) + in.Period}, nil
}

func (r *Router) accountGetWebAuthorizations(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountWebAuthorizations{}, nil
}

func (r *Router) accountEmptySecureValues(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.SecureValueClass]{}, nil
}

func (r *Router) accountSaveSecureValue(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.SecureValue{Type: &tl.SecureValueTypePersonalDetails{}}, nil
}

func (r *Router) accountGetAuthorizationForm(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountAuthorizationForm{}, nil
}

func (r *Router) accountSendVerifyEmailCode(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSendVerifyEmailCodeRequest)
	return &tl.AccountSentEmailCode{EmailPattern: in.Email, Length: 6}, nil
}

func (r *Router) accountVerifyEmail(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountEmailVerified{Email: "verified@local"}, nil
}

func (r *Router) accountInitTakeoutSession(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountTakeout{Id: time.Now().UnixNano()}, nil
}

func (r *Router) accountSetContactSignUpNotification(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSetContactSignUpNotificationRequest)
	_ = r.store.SetKV(ctx, uid, "account", "contact_signup_silent", tl.IsTrue(in.Silent))
	return tl.FromBool(true), nil
}

func (r *Router) accountUploadWallPaper(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUploadWallPaperRequest)
	fRow, err := r.assembleInputFile(ctx, sc.AuthKeyID, uid, in.File, "document", in.MimeType)
	if err != nil {
		return nil, err
	}
	return &tl.WallPaper{
		Id:         fRow.ID,
		Creator:    true,
		AccessHash: fRow.AccessHash,
		Slug:       randomHex(8),
		Document:   fileRowToDocument(fRow),
		Settings:   in.Settings,
	}, nil
}

func (r *Router) accountSaveAutoDownloadSettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSaveAutoDownloadSettingsRequest)
	_ = r.store.SetKV(ctx, uid, "account", "autodownload", in.Settings)
	return tl.FromBool(true), nil
}

func (r *Router) accountUploadTheme(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUploadThemeRequest)
	fRow, err := r.assembleInputFile(ctx, sc.AuthKeyID, uid, in.File, "document", in.MimeType)
	if err != nil {
		return nil, err
	}
	return fileRowToDocument(fRow), nil
}

func (r *Router) accountCreateTheme(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountCreateThemeRequest)
	return &tl.Theme{Creator: true, Id: time.Now().Unix(), Slug: in.Slug, Title: in.Title}, nil
}

func (r *Router) accountUpdateTheme(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUpdateThemeRequest)
	title := "Theme"
	if in.Title != nil {
		title = *in.Title
	}
	slug := "theme"
	if in.Slug != nil {
		slug = *in.Slug
	}
	return &tl.Theme{Creator: true, Id: 1, Slug: slug, Title: title}, nil
}

func (r *Router) accountSetContentSettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSetContentSettingsRequest)
	_ = r.store.SetKV(ctx, uid, "account", "sensitive_enabled", in.SensitiveEnabled)
	return tl.FromBool(true), nil
}

func (r *Router) accountGetMultiWallPapers(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.WallPaperClass]{}, nil
}

func (r *Router) accountSetGlobalPrivacySettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSetGlobalPrivacySettingsRequest)
	_ = r.store.SetKV(ctx, uid, "account", "global_privacy", in.Settings)
	return in.Settings, nil
}

func (r *Router) accountResetPassword(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountResetPasswordOk{}, nil
}

func (r *Router) accountSaveRingtone(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountSavedRingtone{}, nil
}

func (r *Router) accountUploadRingtone(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUploadRingtoneRequest)
	fRow, err := r.assembleInputFile(ctx, sc.AuthKeyID, uid, in.File, "document", in.MimeType)
	if err != nil {
		return nil, err
	}
	return fileRowToDocument(fRow), nil
}

func (r *Router) accountUpdateEmojiStatus(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUpdateEmojiStatusRequest)
	_ = r.store.SetKV(ctx, uid, "account", "emoji_status", in.EmojiStatus)
	return tl.FromBool(true), nil
}

func (r *Router) accountGetAutoSaveSettings(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	def := &tl.AutoSaveSettings{Photos: true, Videos: true}
	return &tl.AccountAutoSaveSettings{UsersSettings: def, ChatsSettings: def, BroadcastsSettings: def}, nil
}

func (r *Router) accountUpdateColor(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUpdateColorRequest)
	_ = r.store.SetKV(ctx, uid, "account", "color", in.Color)
	return tl.FromBool(true), nil
}

func (r *Router) accountEmptyEmojiList(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.EmojiList{Hash: 1}, nil
}

func (r *Router) accountEmptyEmojiStatuses(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountEmojiStatuses{Hash: 1}, nil
}

func (r *Router) accountGetConnectedBots(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountConnectedBots{}, nil
}

func (r *Router) accountCreateBusinessChatLink(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountCreateBusinessChatLinkRequest)
	slug := randomHex(6)
	var msg string
	var title *string
	if ib, ok := in.Link.(*tl.InputBusinessChatLink); ok {
		msg = ib.Message
		title = ib.Title
	}
	link := &tl.BusinessChatLink{Link: "https://t.me/m/" + slug, Message: msg, Title: title}
	_ = r.store.SetKV(ctx, uid, "business_links", slug, map[string]any{"message": msg, "url": link.Link})
	return link, nil
}

func (r *Router) accountEditBusinessChatLink(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountEditBusinessChatLinkRequest)
	var msg string
	var title *string
	if ib, ok := in.Link.(*tl.InputBusinessChatLink); ok {
		msg = ib.Message
		title = ib.Title
	}
	return &tl.BusinessChatLink{Link: "https://t.me/m/" + in.Slug, Message: msg, Title: title}, nil
}

func (r *Router) accountGetBusinessChatLinks(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountBusinessChatLinks{}, nil
}

func (r *Router) accountResolveBusinessChatLink(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	return &tl.AccountResolvedBusinessChatLinks{Peer: &tl.PeerUser{UserId: uid}}, nil
}

func (r *Router) accountSetReactionsNotifySettings(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSetReactionsNotifySettingsRequest)
	return in.Settings, nil
}

func (r *Router) accountGetPaidMessagesRevenue(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountPaidMessagesRevenue{StarsAmount: 0}, nil
}

func (r *Router) accountGetSavedMusicIds(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountSavedMusicIdsNotModified{}, nil
}

func (r *Router) accountGetUniqueGiftChatThemes(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountChatThemes{Hash: 1}, nil
}

func (r *Router) accountInitPasskeyRegistration(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountPasskeyRegistrationOptions{Options: &tl.DataJSON{Data: `{"challenge":"` + randomHex(16) + `"}`}}, nil
}

func (r *Router) accountRegisterPasskey(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Passkey{Id: randomHex(8), Name: "Passkey", Date: int32(time.Now().Unix())}, nil
}

func (r *Router) accountGetWebBrowserSettings(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountWebBrowserSettingsNotModified{}, nil
}

func (r *Router) accountRequestSimBindOutbound(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountSimBindChallenge{Token: randomHex(16), Expires: int32(time.Now().Unix()) + 300}, nil
}

func (r *Router) accountGetWallPaper(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountGetWallPaperRequest)
	var id int64 = 1
	if wp, ok := in.Wallpaper.(*tl.InputWallPaper); ok {
		id = wp.Id
	} else if np, ok := in.Wallpaper.(*tl.InputWallPaperNoFile); ok {
		id = np.Id
	}
	return &tl.WallPaperNoFile{
		Id:       id,
		Default:  true,
		Settings: &tl.WallPaperSettings{},
	}, nil
}

func (r *Router) accountGetTheme(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountGetThemeRequest)
	id := int64(1)
	slug := "classic"
	title := "Classic"
	switch t := in.Theme.(type) {
	case *tl.InputTheme:
		id = t.Id
	case *tl.InputThemeSlug:
		slug = t.Slug
		title = t.Slug
	}
	return &tl.Theme{
		Default: true,
		Id:      id,
		Slug:    slug,
		Title:   title,
	}, nil
}
