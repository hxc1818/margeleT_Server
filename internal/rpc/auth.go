package rpc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerAuth() {
	r.register(&tl.AuthSendCodeRequest{}, r.authSendCode)
	r.register(&tl.AuthResendCodeRequest{}, r.authResendCode)
	r.register(&tl.AuthCancelCodeRequest{}, r.authCancelCode)
	r.register(&tl.AuthSignUpRequest{}, r.authSignUp)
	r.register(&tl.AuthSignInRequest{}, r.authSignIn)
	r.register(&tl.AuthLogOutRequest{}, r.authLogOut)
	r.register(&tl.AuthResetAuthorizationsRequest{}, r.authResetAuthorizations)
	r.register(&tl.AuthExportLoginTokenRequest{}, r.authExportLoginToken)
	r.register(&tl.AuthImportLoginTokenRequest{}, r.authImportLoginToken)
	r.register(&tl.AuthAcceptLoginTokenRequest{}, r.authAcceptLoginToken)
	r.register(&tl.AuthCheckPasswordRequest{}, r.authCheckPassword)
	r.register(&tl.AuthBindTempAuthKeyRequest{}, r.authBindTempAuthKey)
	r.register(&tl.AuthExportAuthorizationRequest{}, r.authExportAuthorization)
	r.register(&tl.AuthImportAuthorizationRequest{}, r.authImportAuthorization)
	r.register(&tl.AuthImportBotAuthorizationRequest{}, r.authImportBotAuthorization)
	r.register(&tl.AuthRequestPasswordRecoveryRequest{}, r.authRequestPasswordRecovery)
	r.register(&tl.AuthRecoverPasswordRequest{}, r.authRecoverPassword)
	r.register(&tl.AuthDropTempAuthKeysRequest{}, r.authBoolOK)
	r.register(&tl.AuthCheckRecoveryPasswordRequest{}, r.authBoolOK)
	r.register(&tl.AuthImportWebTokenAuthorizationRequest{}, r.authUnsupported)
	r.register(&tl.AuthRequestFirebaseSmsRequest{}, r.authBoolOK)
	r.register(&tl.AuthResetLoginEmailRequest{}, r.authResetLoginEmail)
	r.register(&tl.AuthReportMissingCodeRequest{}, r.authBoolOK)
	r.register(&tl.AuthCheckPaidAuthRequest{}, r.authCheckPaidAuth)
	r.register(&tl.AuthInitPasskeyLoginRequest{}, r.authInitPasskeyLogin)
	r.register(&tl.AuthFinishPasskeyLoginRequest{}, r.authUnsupported)
	r.register(&tl.AuthCancelWebTokenAuthorizationRequest{}, r.authBoolOK)
	r.register(&tl.AuthInitFirebasePnvLoginRequest{}, r.authInitFirebasePnvLogin)
	r.register(&tl.AuthFinishFirebasePnvLoginRequest{}, r.authUnsupported)
	r.register(&tl.AuthFirebasePnvSignUpRequest{}, r.authUnsupported)
}

func normalizePhone(p string) string {
	var b strings.Builder
	for _, ch := range p {
		if ch >= '0' && ch <= '9' {
			b.WriteRune(ch)
		}
	}
	return b.String()
}

func randomDigits(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		v, _ := rand.Int(rand.Reader, big.NewInt(10))
		b.WriteByte(byte('0' + v.Int64()))
	}
	return b.String()
}

func (r *Router) authSendCode(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AuthSendCodeRequest)
	phone := normalizePhone(in.PhoneNumber)
	if phone == "" {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_NUMBER_INVALID"}
	}

	code := randomDigits(5)
	hash := randomHex(16)
	exp := time.Now().UTC().Add(15 * time.Minute)
	if err := r.store.SavePhoneCode(ctx, hash, phone, code, sc.AuthKeyID, exp); err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}

	if err := r.codeSender.SendCode(ctx, phone, code, hash); err != nil {
		r.logger.Printf("codeSender error: %v", err)
	}

	existing, _ := r.store.GetUserByPhone(ctx, phone)
	var sentType tl.AuthSentCodeTypeClass = &tl.AuthSentCodeTypeSms{Length: 5}

	// If the user already exists and has an active session, deliver via 777000 in-app notification too.
	if existing != nil && r.bus != nil && r.bus.HasOnlineSession(existing.ID) {
		msgText := fmt.Sprintf("Login code: %s. Do not give this code to anyone, even if they say they are from Telegram!", code)
		_, recRes, err := r.store.SendDirectMessage(ctx, 777000, existing.ID, time.Now().UnixNano(), msgText, "", nil, nil, 0,
			func(ownerID int64, msg store.MessageRow, pts int32) ([]byte, error) {
				if ownerID != existing.ID {
					return nil, nil
				}
				return tl.Marshal(&tl.UpdateNewMessage{
					Message:  r.messageRowToTL(msg),
					Pts:      pts,
					PtsCount: 1,
				})
			})
		if err == nil && recRes != nil {
			sysUser, _ := r.store.GetUserByID(ctx, 777000)
			r.bus.PublishToUser(existing.ID, 0, &tl.Updates{
				Updates: []tl.UpdateClass{
					&tl.UpdateNewMessage{
						Message:  r.messageRowToTL(recRes.Msg),
						Pts:      recRes.PTS,
						PtsCount: 1,
					},
				},
				Users: []tl.UserClass{r.userToTL(ctx, sysUser, existing.ID)},
				Date:  int32(time.Now().Unix()),
			})
			sentType = &tl.AuthSentCodeTypeApp{Length: 5}
		}
	}

	return &tl.AuthSentCode{
		Type:          sentType,
		PhoneCodeHash: hash,
		NextType:      &tl.AuthCodeTypeSms{},
		Timeout:       tl.Ptr(int32(60)),
	}, nil
}

func (r *Router) authResendCode(ctx context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AuthResendCodeRequest)
	row, err := r.store.GetPhoneCode(ctx, in.PhoneCodeHash)
	if err != nil || row == nil || row.Consumed {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_CODE_EXPIRED"}
	}
	_ = r.codeSender.SendCode(ctx, row.Phone, row.Code, row.Hash)
	return &tl.AuthSentCode{
		Type:          &tl.AuthSentCodeTypeSms{Length: int32(len(row.Code))},
		PhoneCodeHash: row.Hash,
		Timeout:       tl.Ptr(int32(60)),
	}, nil
}

func (r *Router) authCancelCode(ctx context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AuthCancelCodeRequest)
	_ = r.store.ConsumePhoneCode(ctx, in.PhoneCodeHash)
	return tl.FromBool(true), nil
}

func (r *Router) authSignUp(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AuthSignUpRequest)
	phone := normalizePhone(in.PhoneNumber)
	if phone == "" {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_NUMBER_INVALID"}
	}
	codeRow, err := r.store.GetPhoneCode(ctx, in.PhoneCodeHash)
	if err != nil || codeRow == nil || codeRow.Consumed || codeRow.Phone != phone {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_CODE_INVALID"}
	}
	if time.Now().After(codeRow.ExpiresAt) {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_CODE_EXPIRED"}
	}
	existing, err := r.store.GetUserByPhone(ctx, phone)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	if existing != nil {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_NUMBER_OCCUPIED"}
	}
	firstName := strings.TrimSpace(in.FirstName)
	if firstName == "" {
		firstName = "User"
	}
	u, err := r.store.CreateUser(ctx, phone, firstName, strings.TrimSpace(in.LastName))
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "USER_CREATE_FAILED"}
	}
	_ = r.store.ConsumePhoneCode(ctx, in.PhoneCodeHash)
	if err := r.store.BindAuthKeyUser(ctx, sc.AuthKeyID, u.ID); err != nil {
		return nil, &session.RPCError{Code: 500, Message: "BIND_AUTH_FAILED"}
	}
	if sc.SetUserID != nil {
		sc.SetUserID(u.ID)
	}
	return &tl.AuthAuthorization{
		User: r.userToTL(ctx, u, u.ID),
	}, nil
}

func (r *Router) authSignIn(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AuthSignInRequest)
	phone := normalizePhone(in.PhoneNumber)
	if phone == "" {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_NUMBER_INVALID"}
	}
	codeRow, err := r.store.GetPhoneCode(ctx, in.PhoneCodeHash)
	if err != nil || codeRow == nil || codeRow.Consumed || codeRow.Phone != phone {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_CODE_INVALID"}
	}
	if time.Now().After(codeRow.ExpiresAt) {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_CODE_EXPIRED"}
	}
	if in.PhoneCode == nil || subtle.ConstantTimeCompare([]byte(strings.TrimSpace(*in.PhoneCode)), []byte(codeRow.Code)) != 1 {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_CODE_INVALID"}
	}

	u, err := r.store.GetUserByPhone(ctx, phone)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	if u == nil {
		// Per MTProto Layer 237 spec, return auth.authorizationSignUpRequired and keep phone_code_hash unconsumed for auth.signUp.
		return &tl.AuthAuthorizationSignUpRequired{}, nil
	}
	_ = r.store.ConsumePhoneCode(ctx, in.PhoneCodeHash)
	if len(u.PasswordHash) > 0 {
		setPending2FA(sc.AuthKeyID, u.ID)
		return nil, &session.RPCError{Code: 401, Message: "SESSION_PASSWORD_NEEDED"}
	}

	setPending2FA(sc.AuthKeyID, 0)
	if err := r.store.BindAuthKeyUser(ctx, sc.AuthKeyID, u.ID); err != nil {
		return nil, &session.RPCError{Code: 500, Message: "BIND_AUTH_FAILED"}
	}
	if sc.SetUserID != nil {
		sc.SetUserID(u.ID)
	}
	return &tl.AuthAuthorization{
		User: r.userToTL(ctx, u, u.ID),
	}, nil
}

func (r *Router) authLogOut(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if sc.AuthKeyID != 0 {
		_ = r.store.UnbindAuthKey(ctx, sc.AuthKeyID)
	}
	if sc.SetUserID != nil {
		sc.SetUserID(0)
	}
	return &tl.AuthLoggedOut{}, nil
}

func (r *Router) authResetAuthorizations(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	_, _ = r.store.ResetOtherAuthorizations(ctx, uid, sc.AuthKeyID)
	return tl.FromBool(true), nil
}

var (
	pending2FAMu    sync.Mutex
	pending2FAUsers = make(map[int64]int64) // authKeyID -> userID awaiting 2FA SRP
)

func setPending2FA(authKeyID, userID int64) {
	if authKeyID == 0 {
		return
	}
	pending2FAMu.Lock()
	if userID == 0 {
		delete(pending2FAUsers, authKeyID)
	} else {
		pending2FAUsers[authKeyID] = userID
	}
	pending2FAMu.Unlock()
}

func getPending2FA(authKeyID int64) int64 {
	if authKeyID == 0 {
		return 0
	}
	pending2FAMu.Lock()
	uid := pending2FAUsers[authKeyID]
	pending2FAMu.Unlock()
	return uid
}

func (r *Router) finishQRAuthorization(ctx context.Context, sc *session.SessionContext, u *store.UserRow) (tl.Object, error) {
	if u == nil {
		return nil, &session.RPCError{Code: 400, Message: "USER_INVALID"}
	}
	_ = r.store.ConsumeLoginTokensForAuthKey(ctx, sc.AuthKeyID)
	if len(u.PasswordHash) > 0 {
		setPending2FA(sc.AuthKeyID, u.ID)
		return nil, &session.RPCError{Code: 401, Message: "SESSION_PASSWORD_NEEDED"}
	}
	setPending2FA(sc.AuthKeyID, 0)
	_ = r.store.BindAuthKeyUser(ctx, sc.AuthKeyID, u.ID)
	if sc.SetUserID != nil {
		sc.SetUserID(u.ID)
	}
	return &tl.AuthLoginTokenSuccess{
		Authorization: &tl.AuthAuthorization{
			User: r.userToTL(ctx, u, u.ID),
		},
	}, nil
}

func (r *Router) authExportLoginToken(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if uid, ok, err := r.store.GetAcceptedLoginTokenForAuthKey(ctx, sc.AuthKeyID); err == nil && ok && uid > 0 {
		u, gerr := r.store.GetUserByID(ctx, uid)
		if gerr != nil || u == nil {
			return nil, &session.RPCError{Code: 400, Message: "USER_INVALID"}
		}
		return r.finishQRAuthorization(ctx, sc, u)
	}
	tok := make([]byte, 32)
	_, _ = rand.Read(tok)
	exp := time.Now().UTC().Add(2 * time.Minute)
	if err := r.store.SaveLoginToken(ctx, tok, sc.AuthKeyID, exp); err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	return &tl.AuthLoginToken{
		Expires: int32(exp.Unix()),
		Token:   tok,
	}, nil
}

func (r *Router) authAcceptLoginToken(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AuthAcceptLoginTokenRequest)
	targetAuthKeyID, err := r.store.AcceptLoginToken(ctx, in.Token, uid)
	if err != nil || targetAuthKeyID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "AUTH_TOKEN_INVALID"}
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	pwPending := u != nil && len(u.PasswordHash) > 0
	if pwPending {
		setPending2FA(targetAuthKeyID, uid)
	} else {
		_ = r.store.BindAuthKeyUser(ctx, targetAuthKeyID, uid)
	}

	now := int32(time.Now().Unix())
	devModel := "QR Login"
	sysVer := "Unknown"
	appVer := "1.0"
	dateCreated := now
	dateActive := now
	if ak, aerr := r.store.GetAuthKey(ctx, targetAuthKeyID); aerr == nil && ak != nil {
		if strings.TrimSpace(ak.DeviceModel) != "" {
			devModel = ak.DeviceModel
		}
		if strings.TrimSpace(ak.SystemVersion) != "" {
			sysVer = ak.SystemVersion
		}
		if strings.TrimSpace(ak.AppVersion) != "" {
			appVer = ak.AppVersion
		}
	}

	if r.bus != nil {
		r.bus.PublishToAuthKey(targetAuthKeyID, &tl.Updates{
			Updates: []tl.UpdateClass{&tl.UpdateLoginToken{}},
			Date:    now,
		})
	}
	return &tl.Authorization{
		Current:         false,
		OfficialApp:     true,
		PasswordPending: pwPending,
		Hash:            targetAuthKeyID,
		DeviceModel:     devModel,
		Platform:        sysVer,
		SystemVersion:   sysVer,
		ApiId:           2040,
		AppName:         "margeleT",
		AppVersion:      appVer,
		DateCreated:     dateCreated,
		DateActive:      dateActive,
		Ip:              "127.0.0.1",
		Country:         "Local",
		Region:          "Local",
	}, nil
}

func (r *Router) authImportLoginToken(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AuthImportLoginTokenRequest)
	accepted, uid, exp, err := r.store.CheckLoginToken(ctx, in.Token)
	if err != nil || uid == 0 || !accepted || time.Now().After(exp) {
		return nil, &session.RPCError{Code: 400, Message: "AUTH_TOKEN_INVALID"}
	}
	u, err := r.store.GetUserByID(ctx, uid)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "USER_INVALID"}
	}
	return r.finishQRAuthorization(ctx, sc, u)
}

func (r *Router) authCheckPassword(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	var uid int64
	if sc != nil {
		uid = sc.UserID
		if uid == 0 {
			uid = getPending2FA(sc.AuthKeyID)
		}
	}
	if uid == 0 {
		return nil, &session.RPCError{Code: 401, Message: "AUTH_KEY_UNREGISTERED"}
	}
	u, err := r.store.GetUserByID(ctx, uid)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "USER_INVALID"}
	}
	in := req.(*tl.AuthCheckPasswordRequest)
	if len(u.PasswordHash) > 0 {
		if perr := verifySRPChallenge(in.Password, uid); perr != nil {
			return nil, perr
		}
	}
	setPending2FA(sc.AuthKeyID, 0)
	_ = r.store.BindAuthKeyUser(ctx, sc.AuthKeyID, u.ID)
	if sc.SetUserID != nil {
		sc.SetUserID(u.ID)
	}
	return &tl.AuthAuthorization{
		User: r.userToTL(ctx, u, u.ID),
	}, nil
}

func (r *Router) authBindTempAuthKey(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AuthBindTempAuthKeyRequest)
	uid, err := r.store.BindTempAuthKey(ctx, sc.AuthKeyID, in.PermAuthKeyId)
	if err != nil {
		return nil, &session.RPCError{Code: 400, Message: "AUTH_KEY_INVALID"}
	}
	if uid != 0 && sc.SetUserID != nil {
		sc.SetUserID(uid)
	}
	return tl.FromBool(true), nil
}

func (r *Router) authExportAuthorization(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%d", uid, sc.AuthKeyID)))
	return &tl.AuthExportedAuthorization{
		Id:    uid,
		Bytes: sum[:],
	}, nil
}

func (r *Router) authImportAuthorization(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AuthImportAuthorizationRequest)
	u, err := r.store.GetUserByID(ctx, in.Id)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "AUTH_BYTES_INVALID"}
	}
	_ = r.store.BindAuthKeyUser(ctx, sc.AuthKeyID, u.ID)
	if sc.SetUserID != nil {
		sc.SetUserID(u.ID)
	}
	return &tl.AuthAuthorization{
		User: r.userToTL(ctx, u, u.ID),
	}, nil
}

func (r *Router) authBoolOK(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return tl.FromBool(true), nil
}

func (r *Router) authUnsupported(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return nil, &session.RPCError{Code: 400, Message: "AUTH_TOKEN_INVALID"}
}

func (r *Router) authImportBotAuthorization(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AuthImportBotAuthorizationRequest)
	var botUserID int64
	if err := r.store.QueryBotByToken(ctx, in.BotAuthToken, &botUserID); err != nil || botUserID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "ACCESS_TOKEN_INVALID"}
	}
	u, err := r.store.GetUserByID(ctx, botUserID)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "ACCESS_TOKEN_INVALID"}
	}
	_ = r.store.BindAuthKeyUser(ctx, sc.AuthKeyID, u.ID)
	if sc.SetUserID != nil {
		sc.SetUserID(u.ID)
	}
	return &tl.AuthAuthorization{User: r.userToTL(ctx, u, u.ID)}, nil
}

func (r *Router) authRequestPasswordRecovery(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.AuthPasswordRecovery{EmailPattern: "n***@local"}, nil
}

func (r *Router) authRecoverPassword(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.AuthAuthorization{User: r.userToTL(ctx, u, uid)}, nil
}

func (r *Router) authResetLoginEmail(_ context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AuthResetLoginEmailRequest)
	return &tl.AuthSentCode{Type: &tl.AuthSentCodeTypeSms{Length: 5}, PhoneCodeHash: in.PhoneCodeHash}, nil
}

func (r *Router) authCheckPaidAuth(_ context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AuthCheckPaidAuthRequest)
	return &tl.AuthSentCode{Type: &tl.AuthSentCodeTypeSms{Length: 5}, PhoneCodeHash: in.PhoneCodeHash}, nil
}

func (r *Router) authInitPasskeyLogin(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.AuthPasskeyLoginOptions{Options: &tl.DataJSON{Data: `{"challenge":"` + randomHex(16) + `"}`}}, nil
}

func (r *Router) authInitFirebasePnvLogin(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.AuthFirebasePnvIntent{Nonce: randomHex(16), DigitalCredentialPayload: "{}"}, nil
}
