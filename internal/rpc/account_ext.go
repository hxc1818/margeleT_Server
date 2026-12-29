package rpc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerAccountExt() {
	r.register(&tl.AccountRegisterDeviceRequest{}, r.accountRegisterDevice)
	r.register(&tl.AccountUnregisterDeviceRequest{}, r.accountUnregisterDevice)
	r.register(&tl.AccountResetNotifySettingsRequest{}, r.accountResetNotifySettings)
	r.register(&tl.AccountReportPeerRequest{}, r.accountKVSave("last_report"))
	r.register(&tl.AccountDeleteAccountRequest{}, r.accountDeleteAccount)
	r.register(&tl.AccountSetAccountTTLRequest{}, r.accountSetAccountTTL)
	r.register(&tl.AccountSendChangePhoneCodeRequest{}, r.accountSendChangePhoneCode)
	r.register(&tl.AccountChangePhoneRequest{}, r.accountChangePhone)
	r.register(&tl.AccountUpdateDeviceLockedRequest{}, r.accountKVSave("device_locked"))
	r.register(&tl.AccountGetPasswordSettingsRequest{}, r.accountGetPasswordSettings)
	r.register(&tl.AccountSendConfirmPhoneCodeRequest{}, r.accountSendConfirmPhoneCode)
	r.register(&tl.AccountConfirmPhoneRequest{}, r.accountConfirmPhone)
	r.register(&tl.AccountGetTmpPasswordRequest{}, r.accountGetTmpPassword)
	r.register(&tl.AccountGetWebAuthorizationsRequest{}, r.accountGetWebAuthorizations)
	r.register(&tl.AccountResetWebAuthorizationRequest{}, r.accountResetWebAuthorization)
	r.register(&tl.AccountResetWebAuthorizationsRequest{}, r.accountResetWebAuthorizations)
	r.register(&tl.AccountGetAllSecureValuesRequest{}, r.accountGetAllSecureValues)
	r.register(&tl.AccountGetSecureValueRequest{}, r.accountGetSecureValue)
	r.register(&tl.AccountSaveSecureValueRequest{}, r.accountSaveSecureValue)
	r.register(&tl.AccountDeleteSecureValueRequest{}, r.accountDeleteSecureValue)
	r.register(&tl.AccountGetAuthorizationFormRequest{}, r.accountGetAuthorizationForm)
	r.register(&tl.AccountAcceptAuthorizationRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSendVerifyPhoneCodeRequest{}, r.accountSendVerifyPhoneCode)
	r.register(&tl.AccountVerifyPhoneRequest{}, r.accountVerifyPhone)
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
	r.register(&tl.AccountSaveWallPaperRequest{}, r.accountSaveWallPaper)
	r.register(&tl.AccountInstallWallPaperRequest{}, r.accountKVSave("installed_wallpaper"))
	r.register(&tl.AccountResetWallPapersRequest{}, r.accountResetWallPapers)
	r.register(&tl.AccountSaveAutoDownloadSettingsRequest{}, r.accountSaveAutoDownloadSettings)
	r.register(&tl.AccountUploadThemeRequest{}, r.accountUploadTheme)
	r.register(&tl.AccountCreateThemeRequest{}, r.accountCreateTheme)
	r.register(&tl.AccountUpdateThemeRequest{}, r.accountUpdateTheme)
	r.register(&tl.AccountSaveThemeRequest{}, r.accountSaveTheme)
	r.register(&tl.AccountInstallThemeRequest{}, r.accountKVSave("installed_theme"))
	r.register(&tl.AccountSetContentSettingsRequest{}, r.accountSetContentSettings)
	r.register(&tl.AccountGetMultiWallPapersRequest{}, r.accountGetMultiWallPapers)
	r.register(&tl.AccountSetGlobalPrivacySettingsRequest{}, r.accountSetGlobalPrivacySettings)
	r.register(&tl.AccountReportProfilePhotoRequest{}, r.accountBoolOK)
	r.register(&tl.AccountResetPasswordRequest{}, r.accountResetPassword)
	r.register(&tl.AccountDeclinePasswordResetRequest{}, r.accountBoolOK)
	r.register(&tl.AccountSetAuthorizationTTLRequest{}, r.accountKVSave("auth_ttl"))
	r.register(&tl.AccountChangeAuthorizationSettingsRequest{}, r.accountKVSave("auth_settings"))
	r.register(&tl.AccountSaveRingtoneRequest{}, r.accountSaveRingtone)
	r.register(&tl.AccountUploadRingtoneRequest{}, r.accountUploadRingtone)
	r.register(&tl.AccountUpdateEmojiStatusRequest{}, r.accountUpdateEmojiStatus)
	r.register(&tl.AccountClearRecentEmojiStatusesRequest{}, r.accountClearRecentEmojiStatuses)
	r.register(&tl.AccountReorderUsernamesRequest{}, r.accountReorderUsernames)
	r.register(&tl.AccountToggleUsernameRequest{}, r.accountToggleUsername)
	r.register(&tl.AccountGetAutoSaveSettingsRequest{}, r.accountGetAutoSaveSettings)
	r.register(&tl.AccountSaveAutoSaveSettingsRequest{}, r.accountSaveAutoSaveSettings)
	r.register(&tl.AccountDeleteAutoSaveExceptionsRequest{}, r.accountBoolOK)
	r.register(&tl.AccountInvalidateSignInCodesRequest{}, r.accountBoolOK)
	r.register(&tl.AccountUpdateColorRequest{}, r.accountUpdateColor)
	r.register(&tl.AccountGetDefaultBackgroundEmojisRequest{}, r.accountGetDefaultEmojis)
	r.register(&tl.AccountGetChannelDefaultEmojiStatusesRequest{}, r.accountGetEmojiStatuses)
	r.register(&tl.AccountGetChannelRestrictedStatusEmojisRequest{}, r.accountGetDefaultEmojis)
	r.register(&tl.AccountUpdateBusinessWorkHoursRequest{}, r.accountKVSave("business_hours"))
	r.register(&tl.AccountUpdateBusinessLocationRequest{}, r.accountKVSave("business_location"))
	r.register(&tl.AccountUpdateBusinessGreetingMessageRequest{}, r.accountKVSave("business_greeting"))
	r.register(&tl.AccountUpdateBusinessAwayMessageRequest{}, r.accountKVSave("business_away"))
	r.register(&tl.AccountUpdateConnectedBotRequest{}, r.accountEmptyUpdates)
	r.register(&tl.AccountGetConnectedBotsRequest{}, r.accountGetConnectedBots)
	r.register(&tl.AccountGetBotBusinessConnectionRequest{}, r.accountEmptyUpdates)
	r.register(&tl.AccountUpdateBusinessIntroRequest{}, r.accountKVSave("business_intro"))
	r.register(&tl.AccountToggleConnectedBotPausedRequest{}, r.accountKVSave("connected_bot_paused"))
	r.register(&tl.AccountDisablePeerConnectedBotRequest{}, r.accountKVSave("connected_bot_disabled"))
	r.register(&tl.AccountUpdateBirthdayRequest{}, r.accountUpdateBirthday)
	r.register(&tl.AccountCreateBusinessChatLinkRequest{}, r.accountCreateBusinessChatLink)
	r.register(&tl.AccountEditBusinessChatLinkRequest{}, r.accountEditBusinessChatLink)
	r.register(&tl.AccountDeleteBusinessChatLinkRequest{}, r.accountDeleteBusinessChatLink)
	r.register(&tl.AccountGetBusinessChatLinksRequest{}, r.accountGetBusinessChatLinks)
	r.register(&tl.AccountResolveBusinessChatLinkRequest{}, r.accountResolveBusinessChatLink)
	r.register(&tl.AccountUpdatePersonalChannelRequest{}, r.accountUpdatePersonalChannel)
	r.register(&tl.AccountToggleSponsoredMessagesRequest{}, r.accountKVSave("sponsored_enabled"))
	r.register(&tl.AccountSetReactionsNotifySettingsRequest{}, r.accountSetReactionsNotifySettings)
	r.register(&tl.AccountGetCollectibleEmojiStatusesRequest{}, r.accountGetEmojiStatuses)
	r.register(&tl.AccountGetPaidMessagesRevenueRequest{}, r.accountGetPaidMessagesRevenue)
	r.register(&tl.AccountToggleNoPaidMessagesExceptionRequest{}, r.accountKVSave("no_paid_messages_exception"))
	r.register(&tl.AccountSetMainProfileTabRequest{}, r.accountKVSave("main_profile_tab"))
	r.register(&tl.AccountSaveMusicRequest{}, r.accountSaveMusic)
	r.register(&tl.AccountGetSavedMusicIdsRequest{}, r.accountGetSavedMusicIds)
	r.register(&tl.AccountGetUniqueGiftChatThemesRequest{}, r.accountGetUniqueGiftChatThemes)
	r.register(&tl.AccountInitPasskeyRegistrationRequest{}, r.accountInitPasskeyRegistration)
	r.register(&tl.AccountRegisterPasskeyRequest{}, r.accountRegisterPasskey)
	r.register(&tl.AccountDeletePasskeyRequest{}, r.accountDeletePasskey)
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

func secureValueTypeName(t tl.SecureValueTypeClass) string {
	switch t.(type) {
	case *tl.SecureValueTypePersonalDetails:
		return "personal_details"
	case *tl.SecureValueTypePassport:
		return "passport"
	case *tl.SecureValueTypeDriverLicense:
		return "driver_license"
	case *tl.SecureValueTypeIdentityCard:
		return "identity_card"
	case *tl.SecureValueTypeInternalPassport:
		return "internal_passport"
	case *tl.SecureValueTypeAddress:
		return "address"
	case *tl.SecureValueTypeUtilityBill:
		return "utility_bill"
	case *tl.SecureValueTypeBankStatement:
		return "bank_statement"
	case *tl.SecureValueTypeRentalAgreement:
		return "rental_agreement"
	case *tl.SecureValueTypePassportRegistration:
		return "passport_registration"
	case *tl.SecureValueTypeTemporaryRegistration:
		return "temporary_registration"
	case *tl.SecureValueTypePhone:
		return "phone"
	case *tl.SecureValueTypeEmail:
		return "email"
	default:
		return "personal_details"
	}
}

func (r *Router) accountResetNotifySettings(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	_ = r.store.ResetNotifySettings(ctx, uid)
	return tl.FromBool(true), nil
}

func (r *Router) sendAccountPhoneCode(ctx context.Context, sc *session.SessionContext, phoneStr string) (tl.Object, error) {
	phone := normalizePhone(phoneStr)
	if phone == "" {
		phone = phoneStr
	}
	code := randomDigits(5)
	hash := randomHex(16)
	exp := time.Now().UTC().Add(15 * time.Minute)
	if err := r.store.SavePhoneCode(ctx, hash, phone, code, sc.AuthKeyID, exp); err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	if r.codeSender != nil {
		_ = r.codeSender.SendCode(ctx, phone, code, hash)
	}
	return &tl.AuthSentCode{
		Type:          &tl.AuthSentCodeTypeSms{Length: 5},
		PhoneCodeHash: hash,
		Timeout:       tl.Ptr(int32(120)),
	}, nil
}

func (r *Router) accountSentCodeStub(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AuthSentCode{Type: &tl.AuthSentCodeTypeSms{Length: 5}, PhoneCodeHash: randomHex(16)}, nil
}

func (r *Router) accountSendChangePhoneCode(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSendChangePhoneCodeRequest)
	return r.sendAccountPhoneCode(ctx, sc, in.PhoneNumber)
}

func (r *Router) accountSendVerifyPhoneCode(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSendVerifyPhoneCodeRequest)
	return r.sendAccountPhoneCode(ctx, sc, in.PhoneNumber)
}

func (r *Router) accountSendConfirmPhoneCode(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	phone := ""
	if u != nil && u.Phone != nil {
		phone = *u.Phone
	}
	if phone == "" {
		phone = req.(*tl.AccountSendConfirmPhoneCodeRequest).Hash
	}
	return r.sendAccountPhoneCode(ctx, sc, phone)
}

func (r *Router) accountChangePhone(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountChangePhoneRequest)
	newPhone := normalizePhone(in.PhoneNumber)
	if newPhone == "" {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_NUMBER_INVALID"}
	}
	rec, err := r.store.GetPhoneCode(ctx, in.PhoneCodeHash)
	if err != nil || rec == nil {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_CODE_INVALID"}
	}
	if rec.Consumed || time.Now().UTC().After(rec.ExpiresAt) {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_CODE_EXPIRED"}
	}
	if rec.Code != in.PhoneCode {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_CODE_INVALID"}
	}
	if rec.Phone != "" && normalizePhone(rec.Phone) != newPhone {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_NUMBER_INVALID"}
	}
	_ = r.store.ConsumePhoneCode(ctx, in.PhoneCodeHash)
	if err := r.store.ChangeUserPhone(ctx, uid, newPhone); err != nil {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_NUMBER_OCCUPIED"}
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return r.userToTL(ctx, u, uid), nil
}

func (r *Router) accountConfirmPhone(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountConfirmPhoneRequest)
	rec, err := r.store.GetPhoneCode(ctx, in.PhoneCodeHash)
	if err != nil || rec == nil || rec.Consumed || time.Now().UTC().After(rec.ExpiresAt) || rec.Code != in.PhoneCode {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_CODE_INVALID"}
	}
	_ = r.store.ConsumePhoneCode(ctx, in.PhoneCodeHash)
	return tl.FromBool(true), nil
}

func (r *Router) accountVerifyPhone(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.AccountVerifyPhoneRequest)
	rec, err := r.store.GetPhoneCode(ctx, in.PhoneCodeHash)
	if err != nil || rec == nil || rec.Consumed || time.Now().UTC().After(rec.ExpiresAt) || rec.Code != in.PhoneCode {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_CODE_INVALID"}
	}
	_ = r.store.ConsumePhoneCode(ctx, in.PhoneCodeHash)
	return tl.FromBool(true), nil
}

func (r *Router) accountGetPasswordSettings(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	var ps struct {
		Email    string `json:"email"`
		SecureTL string `json:"secure_tl"`
	}
	out := &tl.AccountPasswordSettings{}
	if ok, _ := r.store.GetKV(ctx, uid, "account", "password_settings", &ps); ok {
		if ps.Email != "" {
			e := ps.Email
			out.Email = &e
		}
		if ps.SecureTL != "" {
			if raw, err := base64.StdEncoding.DecodeString(ps.SecureTL); err == nil {
				if obj, err := tl.DecodeObject(tl.NewBufferFromBytes(raw)); err == nil {
					if ss, ok := obj.(tl.SecureSecretSettingsClass); ok {
						out.SecureSettings = ss
					}
				}
			}
		}
	}
	return out, nil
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

func (r *Router) accountGetWebAuthorizations(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListWebAuthorizations(ctx, uid)
	auths := make([]tl.WebAuthorizationClass, 0, len(rows))
	users := make([]tl.UserClass, 0, len(rows))
	seen := map[int64]bool{}
	for _, w := range rows {
		auths = append(auths, &tl.WebAuthorization{
			Hash:        w.Hash,
			BotId:       w.BotID,
			Domain:      w.Domain,
			Browser:     w.Browser,
			Platform:    w.Platform,
			DateCreated: int32(w.DateCreated.Unix()),
			DateActive:  int32(w.DateActive.Unix()),
			Ip:          w.IP,
			Region:      w.Region,
		})
		if w.BotID != 0 && !seen[w.BotID] {
			seen[w.BotID] = true
			if u, err := r.store.GetUserByID(ctx, w.BotID); err == nil && u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		}
	}
	return &tl.AccountWebAuthorizations{
		Authorizations: auths,
		Users:          users,
	}, nil
}

func (r *Router) accountResetWebAuthorization(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountResetWebAuthorizationRequest)
	_ = r.store.DeleteWebAuthorization(ctx, uid, in.Hash)
	return tl.FromBool(true), nil
}

func (r *Router) accountResetWebAuthorizations(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListWebAuthorizations(ctx, uid)
	for _, w := range rows {
		_ = r.store.DeleteWebAuthorization(ctx, uid, w.Hash)
	}
	return tl.FromBool(true), nil
}

func (r *Router) decodeSecureValuesMap(vals map[string]json.RawMessage) []tl.SecureValueClass {
	out := make([]tl.SecureValueClass, 0, len(vals))
	for _, raw := range vals {
		var saved struct {
			TL string `json:"tl"`
		}
		if json.Unmarshal(raw, &saved) != nil || saved.TL == "" {
			continue
		}
		b, err := base64.StdEncoding.DecodeString(saved.TL)
		if err != nil {
			continue
		}
		if obj, err := tl.DecodeObject(tl.NewBufferFromBytes(b)); err == nil {
			if sv, ok := obj.(tl.SecureValueClass); ok {
				out = append(out, sv)
			}
		}
	}
	return out
}

func (r *Router) accountGetAllSecureValues(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	m, _ := r.store.ListSecureValues(ctx, uid, nil)
	return &tl.VectorObject[tl.SecureValueClass]{Items: r.decodeSecureValuesMap(m)}, nil
}

func (r *Router) accountGetSecureValue(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountGetSecureValueRequest)
	types := make([]string, 0, len(in.Types))
	for _, t := range in.Types {
		types = append(types, secureValueTypeName(t))
	}
	m, _ := r.store.ListSecureValues(ctx, uid, types)
	return &tl.VectorObject[tl.SecureValueClass]{Items: r.decodeSecureValuesMap(m)}, nil
}

func (r *Router) accountSaveSecureValue(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSaveSecureValueRequest)
	isv, ok := in.Value.(*tl.InputSecureValue)
	if !ok {
		return nil, &session.RPCError{Code: 400, Message: "SECURE_VALUE_INVALID"}
	}
	typeName := secureValueTypeName(isv.Type)
	val := &tl.SecureValue{
		Type:      isv.Type,
		Data:      isv.Data,
		PlainData: isv.PlainData,
	}
	rawPre, _ := tl.Marshal(val)
	sum := sha256.Sum256(rawPre)
	val.Hash = sum[:]
	raw, _ := tl.Marshal(val)
	payload, _ := json.Marshal(map[string]string{"tl": base64.StdEncoding.EncodeToString(raw)})
	_ = r.store.SaveSecureValue(ctx, uid, typeName, payload)
	return val, nil
}

func (r *Router) accountDeleteSecureValue(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountDeleteSecureValueRequest)
	types := make([]string, 0, len(in.Types))
	for _, t := range in.Types {
		types = append(types, secureValueTypeName(t))
	}
	_ = r.store.DeleteSecureValue(ctx, uid, types)
	return tl.FromBool(true), nil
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
	slug := randomHex(8)
	_ = r.store.SetKV(ctx, uid, "wallpapers", fmt.Sprintf("%d", fRow.ID), map[string]any{
		"id":          fRow.ID,
		"access_hash": fRow.AccessHash,
		"slug":        slug,
		"file_id":     fRow.ID,
	})
	return &tl.WallPaper{
		Id:         fRow.ID,
		Creator:    true,
		AccessHash: fRow.AccessHash,
		Slug:       slug,
		Document:   fileRowToDocument(fRow),
		Settings:   in.Settings,
	}, nil
}

func (r *Router) accountSaveWallPaper(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSaveWallPaperRequest)
	var id int64 = 1
	var ah int64
	slug := "wp"
	switch w := in.Wallpaper.(type) {
	case *tl.InputWallPaper:
		id, ah = w.Id, w.AccessHash
		slug = fmt.Sprintf("wp_%d", id)
	case *tl.InputWallPaperSlug:
		slug = w.Slug
	case *tl.InputWallPaperNoFile:
		id = w.Id
		slug = fmt.Sprintf("wp_%d", id)
	}
	if tl.IsTrue(in.Unsave) {
		_ = r.store.DeleteKV(ctx, uid, "wallpapers", fmt.Sprintf("%d", id))
	} else {
		_ = r.store.SetKV(ctx, uid, "wallpapers", fmt.Sprintf("%d", id), map[string]any{
			"id":          id,
			"access_hash": ah,
			"slug":        slug,
			"file_id":     id,
		})
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountResetWallPapers(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	kvs, _ := r.store.ListKV(ctx, uid, "wallpapers")
	for k := range kvs {
		_ = r.store.DeleteKV(ctx, uid, "wallpapers", k)
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountSaveAutoDownloadSettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSaveAutoDownloadSettingsRequest)
	key := "autodownload_med"
	if in.Low {
		key = "autodownload_low"
	} else if in.High {
		key = "autodownload_high"
	}
	_ = r.store.SetKV(ctx, uid, "account", key, in.Settings)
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

func (r *Router) accountCreateTheme(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountCreateThemeRequest)
	id := time.Now().UnixNano() & 0x7fffffffffffffff
	_ = r.store.SetKV(ctx, uid, "themes", in.Slug, map[string]any{"id": id, "slug": in.Slug, "title": in.Title})
	return &tl.Theme{Creator: true, Id: id, Slug: in.Slug, Title: in.Title}, nil
}

func (r *Router) accountUpdateTheme(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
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
	var id int64 = 1
	if it, ok := in.Theme.(*tl.InputTheme); ok {
		id = it.Id
	} else if its, ok := in.Theme.(*tl.InputThemeSlug); ok && in.Slug == nil {
		slug = its.Slug
	}
	_ = r.store.SetKV(ctx, uid, "themes", slug, map[string]any{"id": id, "slug": slug, "title": title})
	return &tl.Theme{Creator: true, Id: id, Slug: slug, Title: title}, nil
}

func (r *Router) accountSaveTheme(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSaveThemeRequest)
	var id int64 = 1
	slug := "theme"
	switch t := in.Theme.(type) {
	case *tl.InputTheme:
		id = t.Id
		slug = fmt.Sprintf("theme_%d", id)
	case *tl.InputThemeSlug:
		slug = t.Slug
	}
	if tl.IsTrue(in.Unsave) {
		_ = r.store.DeleteKV(ctx, uid, "themes", slug)
	} else {
		_ = r.store.SetKV(ctx, uid, "themes", slug, map[string]any{"id": id, "slug": slug, "title": slug})
	}
	return tl.FromBool(true), nil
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

func (r *Router) accountGetMultiWallPapers(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	obj, err := r.accountGetWallPapers(ctx, sc, req)
	if err != nil {
		return nil, err
	}
	if wp, ok := obj.(*tl.AccountWallPapers); ok {
		return &tl.VectorObject[tl.WallPaperClass]{Items: wp.Wallpapers}, nil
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

func (r *Router) accountSaveRingtone(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSaveRingtoneRequest)
	if idoc, ok := in.Id.(*tl.InputDocument); ok && idoc.Id != 0 {
		key := fmt.Sprintf("%d", idoc.Id)
		if tl.IsTrue(in.Unsave) {
			_ = r.store.DeleteKV(ctx, uid, "ringtones", key)
		} else {
			_ = r.store.SetKV(ctx, uid, "ringtones", key, idoc.Id)
			if f, _ := r.store.GetFileByID(ctx, idoc.Id); f != nil {
				return &tl.AccountSavedRingtoneConverted{Document: fileRowToDocument(f)}, nil
			}
		}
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
	if es, ok := in.EmojiStatus.(*tl.EmojiStatus); ok && es.DocumentId != 0 {
		var saved []int64
		_, _ = r.store.GetKV(ctx, uid, "account", "recent_emoji_statuses", &saved)
		next := []int64{es.DocumentId}
		for _, id := range saved {
			if id != es.DocumentId && len(next) < 20 {
				next = append(next, id)
			}
		}
		_ = r.store.SetKV(ctx, uid, "account", "recent_emoji_statuses", next)
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountClearRecentEmojiStatuses(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	_ = r.store.DeleteKV(ctx, uid, "account", "recent_emoji_statuses")
	return tl.FromBool(true), nil
}

func (r *Router) accountReorderUsernames(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountReorderUsernamesRequest)
	_ = r.store.ReorderPeerUsernames(ctx, store.PeerTypeUser, uid, in.Order)
	return tl.FromBool(true), nil
}

func (r *Router) accountToggleUsername(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountToggleUsernameRequest)
	_ = r.store.TogglePeerUsername(ctx, store.PeerTypeUser, uid, in.Username, tl.IsTrue(in.Active))
	return tl.FromBool(true), nil
}

func (r *Router) accountUpdateBirthday(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUpdateBirthdayRequest)
	if in.Birthday == nil {
		_ = r.store.DeleteKV(ctx, uid, "account", "birthday")
	} else {
		_ = r.store.SetKV(ctx, uid, "account", "birthday", in.Birthday)
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountSaveAutoSaveSettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSaveAutoSaveSettingsRequest)
	if in.Users {
		_ = r.store.SetKV(ctx, uid, "account", "autosave_users", in.Settings)
	}
	if in.Chats {
		_ = r.store.SetKV(ctx, uid, "account", "autosave_chats", in.Settings)
	}
	if in.Broadcasts {
		_ = r.store.SetKV(ctx, uid, "account", "autosave_broadcasts", in.Settings)
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountGetAutoSaveSettings(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	load := func(key string) *tl.AutoSaveSettings {
		def := &tl.AutoSaveSettings{Photos: true, Videos: true}
		if sc.UserID > 0 {
			var s tl.AutoSaveSettings
			if ok, _ := r.store.GetKV(ctx, sc.UserID, "account", key, &s); ok {
				return &s
			}
		}
		return def
	}
	return &tl.AccountAutoSaveSettings{
		UsersSettings:      load("autosave_users"),
		ChatsSettings:      load("autosave_chats"),
		BroadcastsSettings: load("autosave_broadcasts"),
	}, nil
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
	urlStr := "https://t.me/m/" + slug
	_ = r.store.SetKV(ctx, uid, "business_links", slug, map[string]any{"slug": slug, "message": msg, "title": title, "url": urlStr})
	return &tl.BusinessChatLink{Link: urlStr, Message: msg, Title: title}, nil
}

func (r *Router) accountEditBusinessChatLink(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountEditBusinessChatLinkRequest)
	var msg string
	var title *string
	if ib, ok := in.Link.(*tl.InputBusinessChatLink); ok {
		msg = ib.Message
		title = ib.Title
	}
	urlStr := "https://t.me/m/" + in.Slug
	_ = r.store.SetKV(ctx, uid, "business_links", in.Slug, map[string]any{"slug": in.Slug, "message": msg, "title": title, "url": urlStr})
	return &tl.BusinessChatLink{Link: urlStr, Message: msg, Title: title}, nil
}

func (r *Router) accountDeleteBusinessChatLink(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountDeleteBusinessChatLinkRequest)
	_ = r.store.DeleteKV(ctx, uid, "business_links", in.Slug)
	return tl.FromBool(true), nil
}

func (r *Router) accountGetBusinessChatLinks(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	kvs, _ := r.store.ListKV(ctx, uid, "business_links")
	links := make([]tl.BusinessChatLinkClass, 0, len(kvs))
	for _, raw := range kvs {
		var saved struct {
			URL     string  `json:"url"`
			Message string  `json:"message"`
			Title   *string `json:"title"`
		}
		if json.Unmarshal(raw, &saved) == nil && saved.URL != "" {
			links = append(links, &tl.BusinessChatLink{Link: saved.URL, Message: saved.Message, Title: saved.Title})
		}
	}
	return &tl.AccountBusinessChatLinks{Links: links}, nil
}

func (r *Router) accountResolveBusinessChatLink(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountResolveBusinessChatLinkRequest)
	var saved struct {
		Message string `json:"message"`
	}
	_, _ = r.store.GetKV(ctx, uid, "business_links", in.Slug, &saved)
	return &tl.AccountResolvedBusinessChatLinks{
		Peer:    &tl.PeerUser{UserId: uid},
		Message: saved.Message,
	}, nil
}

func (r *Router) accountUpdatePersonalChannel(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUpdatePersonalChannelRequest)
	var cid int64
	if ic, ok := in.Channel.(*tl.InputChannel); ok {
		cid = ic.ChannelId
	}
	_ = r.store.SetKV(ctx, uid, "account", "personal_channel", cid)
	return tl.FromBool(true), nil
}

func (r *Router) accountSetReactionsNotifySettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSetReactionsNotifySettingsRequest)
	if s, ok := in.Settings.(*tl.ReactionsNotifySettings); ok {
		_ = r.store.SetKV(ctx, uid, "account", "reactions_show_previews", tl.IsTrue(s.ShowPreviews))
	}
	return in.Settings, nil
}

func (r *Router) accountGetPaidMessagesRevenue(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountPaidMessagesRevenue{StarsAmount: 0}, nil
}

func (r *Router) accountSaveMusic(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSaveMusicRequest)
	if idoc, ok := in.Id.(*tl.InputDocument); ok && idoc.Id != 0 {
		key := fmt.Sprintf("%d", idoc.Id)
		if in.Unsave {
			_ = r.store.DeleteKV(ctx, uid, "saved_music", key)
		} else {
			_ = r.store.SetKV(ctx, uid, "saved_music", key, idoc.Id)
		}
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountGetSavedMusicIds(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	kvs, _ := r.store.ListKV(ctx, uid, "saved_music")
	if len(kvs) == 0 {
		return &tl.AccountSavedMusicIdsNotModified{}, nil
	}
	ids := make([]int64, 0, len(kvs))
	for k := range kvs {
		if id, err := strconv.ParseInt(k, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return &tl.AccountSavedMusicIds{Ids: ids}, nil
}

func (r *Router) accountGetUniqueGiftChatThemes(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	emoticons := []string{"❤️", "💎", "🔥", "🎉", "🚀", "🦄"}
	themes := make([]tl.ChatThemeClass, 0, len(emoticons))
	for _, em := range emoticons {
		themes = append(themes, &tl.ChatTheme{Emoticon: em})
	}
	return &tl.AccountChatThemes{Hash: 1, Themes: themes}, nil
}

func (r *Router) accountInitPasskeyRegistration(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AccountPasskeyRegistrationOptions{Options: &tl.DataJSON{Data: `{"challenge":"` + randomHex(16) + `"}`}}, nil
}

func (r *Router) accountRegisterPasskey(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	pk := &tl.Passkey{Id: randomHex(8), Name: "Passkey", Date: int32(time.Now().Unix())}
	_ = r.store.SetKV(ctx, uid, "passkeys", pk.Id, pk)
	return pk, nil
}

func (r *Router) accountDeletePasskey(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountDeletePasskeyRequest)
	_ = r.store.DeleteKV(ctx, uid, "passkeys", in.Id)
	return tl.FromBool(true), nil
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
