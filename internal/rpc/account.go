package rpc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerAccount() {
	r.register(&tl.AccountGetPasswordRequest{}, r.accountGetPassword)
	r.register(&tl.AccountUpdatePasswordSettingsRequest{}, r.accountUpdatePasswordSettings)
	r.register(&tl.AccountUpdateStatusRequest{}, r.accountUpdateStatus)
	r.register(&tl.AccountUpdateProfileRequest{}, r.accountUpdateProfile)
	r.register(&tl.AccountUpdateUsernameRequest{}, r.accountUpdateUsername)
	r.register(&tl.AccountCheckUsernameRequest{}, r.accountCheckUsername)
	r.register(&tl.AccountGetAuthorizationsRequest{}, r.accountGetAuthorizations)
	r.register(&tl.AccountResetAuthorizationRequest{}, r.accountResetAuthorization)
	r.register(&tl.AccountGetNotifySettingsRequest{}, r.accountGetNotifySettings)
	r.register(&tl.AccountUpdateNotifySettingsRequest{}, r.accountUpdateNotifySettings)
	r.register(&tl.AccountGetPrivacyRequest{}, r.accountGetPrivacy)
	r.register(&tl.AccountSetPrivacyRequest{}, r.accountSetPrivacy)
	r.register(&tl.AccountGetContentSettingsRequest{}, r.accountGetContentSettings)
	r.register(&tl.AccountGetGlobalPrivacySettingsRequest{}, r.accountGetGlobalPrivacySettings)
	r.register(&tl.AccountGetContactSignUpNotificationRequest{}, r.accountGetContactSignUpNotification)
	r.register(&tl.AccountGetAccountTTLRequest{}, r.accountGetAccountTTL)
	r.register(&tl.AccountGetThemesRequest{}, r.accountGetThemes)
	r.register(&tl.AccountGetWallPapersRequest{}, r.accountGetWallPapers)
	r.register(&tl.AccountGetDefaultProfilePhotoEmojisRequest{}, r.accountGetDefaultEmojis)
	r.register(&tl.AccountGetDefaultGroupPhotoEmojisRequest{}, r.accountGetDefaultEmojis)
	r.register(&tl.AccountGetDefaultEmojiStatusesRequest{}, r.accountGetEmojiStatuses)
	r.register(&tl.AccountGetRecentEmojiStatusesRequest{}, r.accountGetEmojiStatuses)
	r.register(&tl.AccountGetSavedRingtonesRequest{}, r.accountGetSavedRingtones)
	r.register(&tl.AccountGetAutoDownloadSettingsRequest{}, r.accountGetAutoDownloadSettings)
	r.register(&tl.AccountGetChatThemesRequest{}, r.accountGetChatThemes)
	r.register(&tl.AccountGetReactionsNotifySettingsRequest{}, r.accountGetReactionsNotifySettings)
	r.register(&tl.AccountGetPasskeysRequest{}, r.accountGetPasskeys)
	r.register(&tl.LegacyAccountRegisterDeviceRequest{}, func(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
		return tl.FromBool(true), nil
	})
}

type srpChallenge struct {
	userID    int64
	b         *big.Int
	B         []byte
	salt1     []byte
	salt2     []byte
	g         int32
	p         []byte
	v         *big.Int
	expiresAt time.Time
}

var (
	srpMu         sync.Mutex
	srpChallenges = make(map[int64]srpChallenge)
)

func pad256(b []byte) []byte {
	const srpNumBytes = 256
	out := make([]byte, srpNumBytes)
	if len(b) >= srpNumBytes {
		copy(out, b[len(b)-srpNumBytes:])
	} else {
		copy(out[srpNumBytes-len(b):], b)
	}
	return out
}

func sha256Bytes(parts ...[]byte) []byte {
	h := sha256.New()
	for _, p := range parts {
		h.Write(p)
	}
	return h.Sum(nil)
}

func packPasswordSalts(salt1, salt2 []byte) []byte {
	out := make([]byte, 2+len(salt1)+len(salt2))
	binary.BigEndian.PutUint16(out[0:2], uint16(len(salt1)))
	copy(out[2:], salt1)
	copy(out[2+len(salt1):], salt2)
	return out
}

func unpackPasswordSalts(packed []byte) (salt1, salt2 []byte) {
	if len(packed) >= 2 {
		l := int(binary.BigEndian.Uint16(packed[0:2]))
		if l > 0 && 2+l <= len(packed) {
			return append([]byte(nil), packed[2:2+l]...), append([]byte(nil), packed[2+l:]...)
		}
	}
	return append([]byte(nil), packed...), make([]byte, 16)
}

func createSRPChallenge(u *store.UserRow) (int64, []byte, *tl.PasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow) {
	salt1, salt2 := unpackPasswordSalts(u.PasswordSalt)
	gVal := u.PasswordSRPG
	if gVal == 0 {
		gVal = crypto.TelegramDHGenerator
	}
	pBytes := append([]byte(nil), u.PasswordSRPP...)
	if len(pBytes) == 0 {
		pBytes = append([]byte(nil), crypto.TelegramGoodPrimeBytes...)
	}
	vBytes := u.PasswordSRPV
	if len(vBytes) == 0 {
		vBytes = u.PasswordHash
	}

	pInt := new(big.Int).SetBytes(pBytes)
	gInt := big.NewInt(int64(gVal))
	vInt := new(big.Int).SetBytes(vBytes)
	kInt := new(big.Int).SetBytes(sha256Bytes(pad256(pBytes), pad256(gInt.Bytes())))

	var bInt *big.Int
	var bPub []byte
	for {
		bRaw := make([]byte, 256)
		_, _ = rand.Read(bRaw)
		bInt = new(big.Int).SetBytes(bRaw)
		if bInt.Sign() <= 0 {
			continue
		}
		gb := new(big.Int).Exp(gInt, bInt, pInt)
		kv := new(big.Int).Mul(kInt, vInt)
		kv.Mod(kv, pInt)
		B := new(big.Int).Add(kv, gb)
		B.Mod(B, pInt)
		if B.Sign() > 0 && B.Cmp(pInt) < 0 {
			bPub = pad256(B.Bytes())
			break
		}
	}

	var idBuf [8]byte
	_, _ = rand.Read(idBuf[:])
	srpID := int64(binary.LittleEndian.Uint64(idBuf[:]) & 0x7fffffffffffffff)
	if srpID == 0 {
		srpID = 1
	}

	now := time.Now()
	srpMu.Lock()
	for id, ch := range srpChallenges {
		if now.After(ch.expiresAt) {
			delete(srpChallenges, id)
		}
	}
	srpChallenges[srpID] = srpChallenge{
		userID:    u.ID,
		b:         bInt,
		B:         bPub,
		salt1:     salt1,
		salt2:     salt2,
		g:         gVal,
		p:         pBytes,
		v:         vInt,
		expiresAt: now.Add(10 * time.Minute),
	}
	srpMu.Unlock()

	algo := &tl.PasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow{
		Salt1: salt1,
		Salt2: salt2,
		G:     gVal,
		P:     pBytes,
	}
	return srpID, bPub, algo
}

func verifySRPChallenge(check tl.InputCheckPasswordSRPClass, userID int64) error {
	srp, ok := check.(*tl.InputCheckPasswordSRP)
	if !ok || srp == nil || len(srp.A) == 0 || len(srp.M1) == 0 {
		return &session.RPCError{Code: 400, Message: "PASSWORD_HASH_INVALID"}
	}
	srpMu.Lock()
	ch, exists := srpChallenges[srp.SrpId]
	srpMu.Unlock()
	if !exists || ch.userID != userID || time.Now().After(ch.expiresAt) {
		return &session.RPCError{Code: 400, Message: "PASSWORD_HASH_INVALID"}
	}

	pInt := new(big.Int).SetBytes(ch.p)
	AInt := new(big.Int).SetBytes(srp.A)
	if AInt.Sign() <= 0 || AInt.Cmp(pInt) >= 0 || !crypto.CheckDHModExp(AInt) {
		return &session.RPCError{Code: 400, Message: "PASSWORD_HASH_INVALID"}
	}
	uInt := new(big.Int).SetBytes(sha256Bytes(pad256(srp.A), pad256(ch.B)))
	if uInt.Sign() == 0 {
		return &session.RPCError{Code: 400, Message: "PASSWORD_HASH_INVALID"}
	}

	vu := new(big.Int).Exp(ch.v, uInt, pInt)
	base := new(big.Int).Mul(AInt, vu)
	base.Mod(base, pInt)
	S := new(big.Int).Exp(base, ch.b, pInt)
	K := sha256Bytes(pad256(S.Bytes()))

	hp := sha256Bytes(pad256(ch.p))
	hg := sha256Bytes(pad256(big.NewInt(int64(ch.g)).Bytes()))
	var hpXorHg [32]byte
	for i := 0; i < 32; i++ {
		hpXorHg[i] = hp[i] ^ hg[i]
	}
	expectedM1 := sha256Bytes(
		hpXorHg[:],
		sha256Bytes(ch.salt1),
		sha256Bytes(ch.salt2),
		pad256(srp.A),
		pad256(ch.B),
		K,
	)
	if subtle.ConstantTimeCompare(srp.M1, expectedM1) != 1 {
		return &session.RPCError{Code: 400, Message: "PASSWORD_HASH_INVALID"}
	}

	srpMu.Lock()
	delete(srpChallenges, srp.SrpId)
	srpMu.Unlock()
	return nil
}

func (r *Router) accountGetPassword(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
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
	rnd := make([]byte, 256)
	_, _ = rand.Read(rnd)
	salt1 := make([]byte, 32)
	_, _ = rand.Read(salt1)
	salt2 := make([]byte, 16)
	_, _ = rand.Read(salt2)
	secSalt := make([]byte, 16)
	_, _ = rand.Read(secSalt)

	newAlgo := &tl.PasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow{
		Salt1: salt1,
		Salt2: salt2,
		G:     crypto.TelegramDHGenerator,
		P:     append([]byte(nil), crypto.TelegramGoodPrimeBytes...),
	}
	var hint *string
	if u.PasswordHint != "" {
		hint = &u.PasswordHint
	}
	out := &tl.AccountPassword{
		Hint:          hint,
		NewAlgo:       newAlgo,
		NewSecureAlgo: &tl.SecurePasswordKdfAlgoPBKDF2HMACSHA512iter100000{Salt: secSalt},
		SecureRandom:  rnd,
	}
	if len(u.PasswordHash) > 0 {
		srpID, srpB, curAlgo := createSRPChallenge(u)
		out.HasPassword = true
		out.CurrentAlgo = curAlgo
		out.SrpB = tl.Ptr(srpB)
		out.SrpId = tl.Ptr(srpID)
	}
	return out, nil
}

func (r *Router) accountUpdatePasswordSettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	u, err := r.store.GetUserByID(ctx, uid)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "USER_INVALID"}
	}
	in := req.(*tl.AccountUpdatePasswordSettingsRequest)
	if len(u.PasswordHash) > 0 {
		if perr := verifySRPChallenge(in.Password, uid); perr != nil {
			return nil, perr
		}
	}
	if ns, ok := in.NewSettings.(*tl.AccountPasswordInputSettings); ok {
		hint := ""
		if ns.Hint != nil {
			hint = *ns.Hint
		}
		if ns.NewPasswordHash != nil && len(*ns.NewPasswordHash) > 0 {
			hash := append([]byte(nil), (*ns.NewPasswordHash)...)
			var packedSalt, pBytes []byte
			gVal := int32(crypto.TelegramDHGenerator)
			if algo, ok := ns.NewAlgo.(*tl.PasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow); ok && algo != nil {
				packedSalt = packPasswordSalts(algo.Salt1, algo.Salt2)
				if algo.G != 0 {
					gVal = algo.G
				}
				if len(algo.P) > 0 {
					pBytes = append([]byte(nil), algo.P...)
				}
			}
			if len(pBytes) == 0 {
				pBytes = append([]byte(nil), crypto.TelegramGoodPrimeBytes...)
			}
			_ = r.store.UpdatePasswordSettings(ctx, uid, packedSalt, hash, gVal, pBytes, hash, hint)
		} else if ns.NewPasswordHash != nil && len(*ns.NewPasswordHash) == 0 {
			_ = r.store.UpdatePasswordSettings(ctx, uid, nil, nil, 0, nil, nil, "")
		}
		ps := map[string]string{}
		if ns.Email != nil && *ns.Email != "" {
			ps["email"] = *ns.Email
		}
		if ns.NewSecureSettings != nil {
			if raw, err := tl.Marshal(ns.NewSecureSettings); err == nil {
				ps["secure_tl"] = base64.StdEncoding.EncodeToString(raw)
			}
		}
		if len(ps) > 0 {
			_ = r.store.SetKV(ctx, uid, "account", "password_settings", ps)
		}
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountUpdateStatus(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUpdateStatusRequest)
	_ = r.store.UpdateUserStatus(ctx, uid, tl.IsTrue(in.Offline))
	return tl.FromBool(true), nil
}

func (r *Router) accountUpdateProfile(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUpdateProfileRequest)
	u, err := r.store.UpdateProfile(ctx, uid, in.FirstName, in.LastName, in.About)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	return r.userToTL(ctx, u, uid), nil
}

func (r *Router) accountUpdateUsername(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUpdateUsernameRequest)
	uname := strings.TrimSpace(in.Username)
	if uname != "" {
		existing, _ := r.store.GetUserByUsername(ctx, uname)
		if existing != nil && existing.ID != uid {
			return nil, &session.RPCError{Code: 400, Message: "USERNAME_OCCUPIED"}
		}
	}
	u, err := r.store.UpdateUsername(ctx, uid, uname)
	if err != nil {
		return nil, &session.RPCError{Code: 400, Message: "USERNAME_INVALID"}
	}
	return r.userToTL(ctx, u, uid), nil
}

func (r *Router) accountCheckUsername(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.AccountCheckUsernameRequest)
	uname := strings.TrimSpace(in.Username)
	if len(uname) < 4 {
		return tl.FromBool(false), nil
	}
	existing, _ := r.store.GetUserByUsername(ctx, uname)
	if existing != nil && existing.ID != sc.UserID {
		return tl.FromBool(false), nil
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountGetAuthorizations(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, err := r.store.ListAuthorizations(ctx, uid)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	out := make([]tl.AuthorizationClass, 0, len(rows))
	for _, row := range rows {
		dm := row.DeviceModel
		if dm == "" {
			dm = "Desktop"
		}
		sv := row.SystemVersion
		if sv == "" {
			sv = "Windows"
		}
		av := row.AppVersion
		if av == "" {
			av = "1.0"
		}
		out = append(out, &tl.Authorization{
			Current:       row.AuthKeyID == sc.AuthKeyID,
			OfficialApp:   true,
			Hash:          row.Hash,
			DeviceModel:   dm,
			Platform:      "Desktop",
			SystemVersion: sv,
			ApiId:         17349,
			AppName:       "margeleT",
			AppVersion:    av,
			DateCreated:   int32(row.CreatedAt.Unix()),
			DateActive:    int32(row.ActiveAt.Unix()),
			Ip:            "127.0.0.1",
			Country:       "Local",
			Region:        "Local",
		})
	}
	return &tl.AccountAuthorizations{
		AuthorizationTtlDays: 180,
		Authorizations:       out,
	}, nil
}

func (r *Router) accountResetAuthorization(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountResetAuthorizationRequest)
	_ = r.store.ResetAuthorizationByHash(ctx, uid, in.Hash)
	return tl.FromBool(true), nil
}

type savedPrivacyRule struct {
	Kind string  `json:"kind"`
	IDs  []int64 `json:"ids,omitempty"`
}

func resolveInputNotifyPeer(sc *session.SessionContext, peer tl.InputNotifyPeerClass) (string, int16, int64, tl.NotifyPeerClass) {
	switch p := peer.(type) {
	case *tl.InputNotifyUsers:
		return "users", 0, 0, &tl.NotifyUsers{}
	case *tl.InputNotifyChats:
		return "chats", 0, 0, &tl.NotifyChats{}
	case *tl.InputNotifyBroadcasts:
		return "broadcasts", 0, 0, &tl.NotifyBroadcasts{}
	case *tl.InputNotifyForumTopic:
		pt, pid, err := resolveInputPeer(sc, p.Peer)
		if err != nil {
			return "users", 0, 0, &tl.NotifyUsers{}
		}
		return fmt.Sprintf("topic:%d:%d:%d", pt, pid, p.TopMsgId), pt, pid, &tl.NotifyForumTopic{Peer: peerToTL(pt, pid), TopMsgId: p.TopMsgId}
	case *tl.InputNotifyPeer:
		pt, pid, err := resolveInputPeer(sc, p.Peer)
		if err != nil {
			return "users", 0, 0, &tl.NotifyUsers{}
		}
		prefix := "user"
		switch pt {
		case store.PeerTypeChat:
			prefix = "chat"
		case store.PeerTypeChannel:
			prefix = "channel"
		}
		return fmt.Sprintf("%s:%d", prefix, pid), pt, pid, &tl.NotifyPeer{Peer: peerToTL(pt, pid)}
	default:
		return "users", 0, 0, &tl.NotifyUsers{}
	}
}

func privacyKeyInfo(k tl.InputPrivacyKeyClass) (string, tl.PrivacyKeyClass) {
	switch k.(type) {
	case *tl.InputPrivacyKeyStatusTimestamp:
		return "status_timestamp", &tl.PrivacyKeyStatusTimestamp{}
	case *tl.InputPrivacyKeyChatInvite:
		return "chat_invite", &tl.PrivacyKeyChatInvite{}
	case *tl.InputPrivacyKeyPhoneCall:
		return "phone_call", &tl.PrivacyKeyPhoneCall{}
	case *tl.InputPrivacyKeyPhoneP2P:
		return "phone_p2p", &tl.PrivacyKeyPhoneP2P{}
	case *tl.InputPrivacyKeyForwards:
		return "forwards", &tl.PrivacyKeyForwards{}
	case *tl.InputPrivacyKeyProfilePhoto:
		return "profile_photo", &tl.PrivacyKeyProfilePhoto{}
	case *tl.InputPrivacyKeyPhoneNumber:
		return "phone_number", &tl.PrivacyKeyPhoneNumber{}
	case *tl.InputPrivacyKeyAddedByPhone:
		return "added_by_phone", &tl.PrivacyKeyAddedByPhone{}
	case *tl.InputPrivacyKeyVoiceMessages:
		return "voice_messages", &tl.PrivacyKeyVoiceMessages{}
	case *tl.InputPrivacyKeyAbout:
		return "about", &tl.PrivacyKeyAbout{}
	case *tl.InputPrivacyKeyBirthday:
		return "birthday", &tl.PrivacyKeyBirthday{}
	case *tl.InputPrivacyKeyStarGiftsAutoSave:
		return "star_gifts_auto_save", &tl.PrivacyKeyStarGiftsAutoSave{}
	case *tl.InputPrivacyKeyNoPaidMessages:
		return "no_paid_messages", &tl.PrivacyKeyNoPaidMessages{}
	case *tl.InputPrivacyKeySavedMusic:
		return "saved_music", &tl.PrivacyKeySavedMusic{}
	default:
		return "status_timestamp", &tl.PrivacyKeyStatusTimestamp{}
	}
}

func (r *Router) savedPrivacyRulesToTL(ctx context.Context, viewerID int64, saved []savedPrivacyRule) ([]tl.PrivacyRuleClass, []tl.UserClass, []tl.ChatClass) {
	if len(saved) == 0 {
		u, _ := r.store.GetUserByID(ctx, viewerID)
		var users []tl.UserClass
		if u != nil {
			users = append(users, r.userToTL(ctx, u, viewerID))
		}
		return []tl.PrivacyRuleClass{&tl.PrivacyValueAllowAll{}}, users, nil
	}
	rules := make([]tl.PrivacyRuleClass, 0, len(saved))
	uSet := map[int64]bool{viewerID: true}
	cSet := map[int64]bool{}
	for _, s := range saved {
		switch s.Kind {
		case "allow_contacts":
			rules = append(rules, &tl.PrivacyValueAllowContacts{})
		case "allow_all":
			rules = append(rules, &tl.PrivacyValueAllowAll{})
		case "allow_users":
			rules = append(rules, &tl.PrivacyValueAllowUsers{Users: s.IDs})
			for _, id := range s.IDs {
				uSet[id] = true
			}
		case "disallow_contacts":
			rules = append(rules, &tl.PrivacyValueDisallowContacts{})
		case "disallow_all":
			rules = append(rules, &tl.PrivacyValueDisallowAll{})
		case "disallow_users":
			rules = append(rules, &tl.PrivacyValueDisallowUsers{Users: s.IDs})
			for _, id := range s.IDs {
				uSet[id] = true
			}
		case "allow_chats":
			rules = append(rules, &tl.PrivacyValueAllowChatParticipants{Chats: s.IDs})
			for _, id := range s.IDs {
				cSet[id] = true
			}
		case "disallow_chats":
			rules = append(rules, &tl.PrivacyValueDisallowChatParticipants{Chats: s.IDs})
			for _, id := range s.IDs {
				cSet[id] = true
			}
		case "allow_close_friends":
			rules = append(rules, &tl.PrivacyValueAllowCloseFriends{})
		case "allow_premium":
			rules = append(rules, &tl.PrivacyValueAllowPremium{})
		case "allow_bots":
			rules = append(rules, &tl.PrivacyValueAllowBots{})
		case "disallow_bots":
			rules = append(rules, &tl.PrivacyValueDisallowBots{})
		}
	}
	if len(rules) == 0 {
		rules = append(rules, &tl.PrivacyValueAllowAll{})
	}
	var users []tl.UserClass
	for id := range uSet {
		if u, err := r.store.GetUserByID(ctx, id); err == nil && u != nil {
			users = append(users, r.userToTL(ctx, u, viewerID))
		}
	}
	var chats []tl.ChatClass
	for id := range cSet {
		if c, err := r.store.GetChat(ctx, id); err == nil && c != nil {
			chats = append(chats, r.chatToTL(c, 1, viewerID))
		} else if ch, err := r.store.GetChannel(ctx, id); err == nil && ch != nil {
			chats = append(chats, r.channelToTL(ch, 1, false))
		}
	}
	return rules, users, chats
}

func (r *Router) accountGetNotifySettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountGetNotifySettingsRequest)
	peerKey, _, _, _ := resolveInputNotifyPeer(sc, in.Peer)
	ns, err := r.store.GetNotifySettings(ctx, uid, peerKey)
	if err != nil {
		return defaultNotifySettings(), nil
	}
	return notifySettingsToTL(ns), nil
}

func (r *Router) accountUpdateNotifySettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountUpdateNotifySettingsRequest)
	peerKey, pt, pid, notifyPeer := resolveInputNotifyPeer(sc, in.Peer)
	row := store.NotifySettingsRow{
		ShowPreviews: true,
	}
	if cur, err := r.store.GetNotifySettings(ctx, uid, peerKey); err == nil && cur != nil {
		row = *cur
	}
	if s, ok := in.Settings.(*tl.InputPeerNotifySettings); ok {
		if s.ShowPreviews != nil {
			row.ShowPreviews = tl.IsTrue(s.ShowPreviews)
		}
		if s.Silent != nil {
			row.Silent = tl.IsTrue(s.Silent)
		}
		if s.MuteUntil != nil {
			row.MuteUntil = *s.MuteUntil
		}
		if s.StoriesMuted != nil {
			row.StoriesMuted = tl.IsTrue(s.StoriesMuted)
		}
	}
	_ = r.store.SetNotifySettings(ctx, uid, peerKey, row)
	if pt != 0 && pid != 0 {
		_ = r.store.SyncDialogMuteUntil(ctx, uid, pt, pid, row.MuteUntil)
	}
	if r.bus != nil {
		r.bus.PublishToUser(uid, sc.AuthKeyID, &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateNotifySettings{
					Peer:           notifyPeer,
					NotifySettings: notifySettingsToTL(&row),
				},
			},
			Date: int32(time.Now().Unix()),
		})
	}
	return tl.FromBool(true), nil
}

func (r *Router) accountGetPrivacy(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountGetPrivacyRequest)
	keyName, _ := privacyKeyInfo(in.Key)
	raw, _ := r.store.GetPrivacyRules(ctx, uid, keyName)
	var saved []savedPrivacyRule
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &saved)
	}
	rules, users, chats := r.savedPrivacyRulesToTL(ctx, uid, saved)
	return &tl.AccountPrivacyRules{
		Rules: rules,
		Chats: chats,
		Users: users,
	}, nil
}

func (r *Router) accountSetPrivacy(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.AccountSetPrivacyRequest)
	keyName, outKey := privacyKeyInfo(in.Key)
	saved := make([]savedPrivacyRule, 0, len(in.Rules))
	for _, ir := range in.Rules {
		switch v := ir.(type) {
		case *tl.InputPrivacyValueAllowContacts:
			saved = append(saved, savedPrivacyRule{Kind: "allow_contacts"})
		case *tl.InputPrivacyValueAllowAll:
			saved = append(saved, savedPrivacyRule{Kind: "allow_all"})
		case *tl.InputPrivacyValueAllowUsers:
			var ids []int64
			for _, iu := range v.Users {
				if id, err := resolveInputUserID(sc, iu); err == nil && id != 0 {
					ids = append(ids, id)
				}
			}
			saved = append(saved, savedPrivacyRule{Kind: "allow_users", IDs: ids})
		case *tl.InputPrivacyValueDisallowContacts:
			saved = append(saved, savedPrivacyRule{Kind: "disallow_contacts"})
		case *tl.InputPrivacyValueDisallowAll:
			saved = append(saved, savedPrivacyRule{Kind: "disallow_all"})
		case *tl.InputPrivacyValueDisallowUsers:
			var ids []int64
			for _, iu := range v.Users {
				if id, err := resolveInputUserID(sc, iu); err == nil && id != 0 {
					ids = append(ids, id)
				}
			}
			saved = append(saved, savedPrivacyRule{Kind: "disallow_users", IDs: ids})
		case *tl.InputPrivacyValueAllowChatParticipants:
			saved = append(saved, savedPrivacyRule{Kind: "allow_chats", IDs: v.Chats})
		case *tl.InputPrivacyValueDisallowChatParticipants:
			saved = append(saved, savedPrivacyRule{Kind: "disallow_chats", IDs: v.Chats})
		case *tl.InputPrivacyValueAllowCloseFriends:
			saved = append(saved, savedPrivacyRule{Kind: "allow_close_friends"})
		case *tl.InputPrivacyValueAllowPremium:
			saved = append(saved, savedPrivacyRule{Kind: "allow_premium"})
		case *tl.InputPrivacyValueAllowBots:
			saved = append(saved, savedPrivacyRule{Kind: "allow_bots"})
		case *tl.InputPrivacyValueDisallowBots:
			saved = append(saved, savedPrivacyRule{Kind: "disallow_bots"})
		}
	}
	b, _ := json.Marshal(saved)
	_ = r.store.SetPrivacyRules(ctx, uid, keyName, b)
	rules, users, chats := r.savedPrivacyRulesToTL(ctx, uid, saved)
	if r.bus != nil {
		r.bus.PublishToUser(uid, sc.AuthKeyID, &tl.Updates{
			Updates: []tl.UpdateClass{&tl.UpdatePrivacy{Key: outKey, Rules: rules}},
			Chats:   chats,
			Users:   users,
			Date:    int32(time.Now().Unix()),
		})
	}
	return &tl.AccountPrivacyRules{
		Rules: rules,
		Chats: chats,
		Users: users,
	}, nil
}

func (r *Router) accountGetContentSettings(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	sens := true
	if sc.UserID > 0 {
		var saved bool
		if ok, _ := r.store.GetKV(ctx, sc.UserID, "account", "sensitive_enabled", &saved); ok {
			sens = saved
		}
	}
	return &tl.AccountContentSettings{SensitiveEnabled: sens, SensitiveCanChange: true}, nil
}

func (r *Router) accountGetGlobalPrivacySettings(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	var gps tl.GlobalPrivacySettings
	if sc.UserID > 0 {
		_, _ = r.store.GetKV(ctx, sc.UserID, "account", "global_privacy", &gps)
	}
	return &gps, nil
}

func (r *Router) accountGetContactSignUpNotification(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	var silent bool
	if sc.UserID > 0 {
		_, _ = r.store.GetKV(ctx, sc.UserID, "account", "contact_signup_silent", &silent)
	}
	return tl.FromBool(silent), nil
}

func (r *Router) accountGetAccountTTL(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	days := int32(180)
	if sc.UserID > 0 {
		var saved int32
		if ok, _ := r.store.GetKV(ctx, sc.UserID, "account", "ttl_days", &saved); ok && saved > 0 {
			days = saved
		}
	}
	return &tl.AccountDaysTTL{Days: days}, nil
}

func (r *Router) accountGetThemes(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	var themes []tl.ThemeClass
	if sc.UserID > 0 {
		kvs, _ := r.store.ListKV(ctx, sc.UserID, "themes")
		for _, raw := range kvs {
			var t struct {
				ID    int64  `json:"id"`
				Slug  string `json:"slug"`
				Title string `json:"title"`
			}
			if json.Unmarshal(raw, &t) == nil && t.Slug != "" {
				themes = append(themes, &tl.Theme{Creator: true, Id: t.ID, Slug: t.Slug, Title: t.Title})
			}
		}
	}
	return &tl.AccountThemes{Hash: int64(len(themes) + 1), Themes: themes}, nil
}

func (r *Router) accountGetWallPapers(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	var wps []tl.WallPaperClass
	if sc.UserID > 0 {
		kvs, _ := r.store.ListKV(ctx, sc.UserID, "wallpapers")
		for _, raw := range kvs {
			var w struct {
				ID         int64  `json:"id"`
				AccessHash int64  `json:"access_hash"`
				Slug       string `json:"slug"`
				FileID     int64  `json:"file_id"`
			}
			if json.Unmarshal(raw, &w) == nil && w.Slug != "" {
				if w.FileID != 0 {
					if f, _ := r.store.GetFileByID(ctx, w.FileID); f != nil {
						wps = append(wps, &tl.WallPaper{Id: w.ID, Creator: true, AccessHash: w.AccessHash, Slug: w.Slug, Document: fileRowToDocument(f)})
						continue
					}
				}
				wps = append(wps, &tl.WallPaperNoFile{Id: w.ID, Settings: &tl.WallPaperSettings{}})
			}
		}
	}
	return &tl.AccountWallPapers{Hash: int64(len(wps) + 1), Wallpapers: wps}, nil
}

func (r *Router) accountGetDefaultEmojis(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	docIDs := make([]int64, 0, 20)
	for id := int64(9005001); id <= 9005020; id++ {
		docIDs = append(docIDs, id)
	}
	return &tl.EmojiList{Hash: 1, DocumentId: docIDs}, nil
}

func (r *Router) accountGetEmojiStatuses(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	statuses := make([]tl.EmojiStatusClass, 0, 20)
	if sc.UserID > 0 {
		var saved []int64
		if ok, _ := r.store.GetKV(ctx, sc.UserID, "account", "recent_emoji_statuses", &saved); ok {
			for _, id := range saved {
				statuses = append(statuses, &tl.EmojiStatus{DocumentId: id})
			}
		}
	}
	if len(statuses) == 0 {
		for id := int64(9005001); id <= 9005020; id++ {
			statuses = append(statuses, &tl.EmojiStatus{DocumentId: id})
		}
	}
	return &tl.AccountEmojiStatuses{Hash: 1, Statuses: statuses}, nil
}

func (r *Router) accountGetSavedRingtones(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	var docs []tl.DocumentClass
	if sc.UserID > 0 {
		kvs, _ := r.store.ListKV(ctx, sc.UserID, "ringtones")
		for k := range kvs {
			if id, err := strconv.ParseInt(k, 10, 64); err == nil && id != 0 {
				if f, _ := r.store.GetFileByID(ctx, id); f != nil {
					docs = append(docs, fileRowToDocument(f))
				}
			}
		}
	}
	return &tl.AccountSavedRingtones{Hash: int64(len(docs) + 1), Ringtones: docs}, nil
}

func (r *Router) accountGetAutoDownloadSettings(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	def := func() *tl.AutoDownloadSettings {
		return &tl.AutoDownloadSettings{
			PhotoSizeMax:                  10485760,
			VideoSizeMax:                  52428800,
			FileSizeMax:                   52428800,
			VideoUploadMaxbitrate:         100,
			SmallQueueActiveOperationsMax: 5,
			LargeQueueActiveOperationsMax: 2,
		}
	}
	low, med, high := def(), def(), def()
	if sc.UserID > 0 {
		var s tl.AutoDownloadSettings
		if ok, _ := r.store.GetKV(ctx, sc.UserID, "account", "autodownload_low", &s); ok {
			cp := s
			low = &cp
		}
		var sm tl.AutoDownloadSettings
		if ok, _ := r.store.GetKV(ctx, sc.UserID, "account", "autodownload_med", &sm); ok {
			cp := sm
			med = &cp
		}
		var sh tl.AutoDownloadSettings
		if ok, _ := r.store.GetKV(ctx, sc.UserID, "account", "autodownload_high", &sh); ok {
			cp := sh
			high = &cp
		}
	}
	return &tl.AccountAutoDownloadSettings{Low: low, Medium: med, High: high}, nil
}

func (r *Router) accountGetChatThemes(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	emoticons := []string{"❤️", "💎", "🔥", "🎉", "🚀", "🦄"}
	themes := make([]tl.ChatThemeClass, 0, len(emoticons))
	for _, em := range emoticons {
		themes = append(themes, &tl.ChatTheme{Emoticon: em})
	}
	return &tl.AccountChatThemes{Hash: 1, Themes: themes}, nil
}

func (r *Router) accountGetReactionsNotifySettings(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	show := true
	if sc.UserID > 0 {
		var saved bool
		if ok, _ := r.store.GetKV(ctx, sc.UserID, "account", "reactions_show_previews", &saved); ok {
			show = saved
		}
	}
	return &tl.ReactionsNotifySettings{
		Sound:        &tl.NotificationSoundDefault{},
		ShowPreviews: tl.FromBool(show),
	}, nil
}

func (r *Router) accountGetPasskeys(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	var list []tl.PasskeyClass
	if sc.UserID > 0 {
		kvs, _ := r.store.ListKV(ctx, sc.UserID, "passkeys")
		for _, raw := range kvs {
			var p tl.Passkey
			if json.Unmarshal(raw, &p) == nil && p.Id != "" {
				list = append(list, &p)
			}
		}
	}
	return &tl.AccountPasskeys{Passkeys: list}, nil
}
