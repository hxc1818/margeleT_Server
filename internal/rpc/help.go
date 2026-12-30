package rpc

import (
	"context"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerHelp() {
	r.register(&tl.HelpGetConfigRequest{}, r.helpGetConfig)
	r.register(&tl.HelpGetNearestDcRequest{}, r.helpGetNearestDc)
	r.register(&tl.HelpGetAppConfigRequest{}, r.helpGetAppConfig)
	r.register(&tl.HelpGetCountriesListRequest{}, r.helpGetCountriesList)
	r.register(&tl.HelpGetCdnConfigRequest{}, r.helpGetCdnConfig)
	r.register(&tl.HelpGetTermsOfServiceUpdateRequest{}, r.helpGetTermsOfServiceUpdate)
	r.register(&tl.HelpGetPeerColorsRequest{}, r.helpGetPeerColors)
	r.register(&tl.HelpGetPeerProfileColorsRequest{}, r.helpGetPeerProfileColors)
	r.register(&tl.HelpGetTimezonesListRequest{}, r.helpGetTimezonesList)
	r.register(&tl.HelpGetPromoDataRequest{}, r.helpGetPromoData)
	r.register(&tl.HelpGetInviteTextRequest{}, r.helpGetInviteText)
	r.register(&tl.HelpGetSupportNameRequest{}, r.helpGetSupportName)
	r.register(&tl.HelpGetAppUpdateRequest{}, r.helpGetAppUpdate)
	r.register(&tl.HelpGetSupportRequest{}, r.helpGetSupport)
	r.register(&tl.HelpSetBotUpdatesStatusRequest{}, r.helpBoolOK)
	r.register(&tl.HelpGetRecentMeUrlsRequest{}, r.helpGetRecentMeUrls)
	r.register(&tl.HelpAcceptTermsOfServiceRequest{}, r.helpBoolOK)
	r.register(&tl.HelpGetDeepLinkInfoRequest{}, r.helpGetDeepLinkInfo)
	r.register(&tl.HelpSaveAppLogRequest{}, r.helpBoolOK)
	r.register(&tl.HelpGetPassportConfigRequest{}, r.helpGetPassportConfig)
	r.register(&tl.HelpGetUserInfoRequest{}, r.helpGetUserInfo)
	r.register(&tl.HelpEditUserInfoRequest{}, r.helpGetUserInfo)
	r.register(&tl.HelpHidePromoDataRequest{}, r.helpBoolOK)
	r.register(&tl.HelpDismissSuggestionRequest{}, r.helpBoolOK)
	r.register(&tl.HelpGetPremiumPromoRequest{}, r.helpGetPremiumPromo)
}

func (r *Router) helpGetConfig(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	now := int32(time.Now().Unix())
	dcOptions := make([]tl.DcOptionClass, 0, 5)
	for dc := int32(1); dc <= 5; dc++ {
		dcOptions = append(dcOptions, &tl.DcOption{
			Static:    true,
			Id:        dc,
			IpAddress: r.cfg.AdvertiseHost,
			Port:      r.cfg.AdvertisePort,
		})
	}
	return &tl.Config{
		Date:                    now,
		Expires:                 now + 3600,
		TestMode:                tl.FromBool(r.cfg.TestMode),
		ThisDc:                  r.cfg.DCID,
		DcOptions:               dcOptions,
		DcTxtDomainName:         "",
		ChatSizeMax:             200,
		MegagroupSizeMax:        200000,
		ForwardedCountMax:       100,
		OnlineUpdatePeriodMs:    210000,
		OfflineBlurTimeoutMs:    5000,
		OfflineIdleTimeoutMs:    30000,
		OnlineCloudTimeoutMs:    300000,
		NotifyCloudDelayMs:      30000,
		NotifyDefaultDelayMs:    1500,
		PushChatPeriodMs:        60000,
		PushChatLimit:           2,
		EditTimeLimit:           172800,
		RevokeTimeLimit:         2147483647,
		RevokePmTimeLimit:       2147483647,
		RatingEDecay:            2419200,
		StickersRecentLimit:     200,
		ChannelsReadMediaPeriod: 604800,
		CallReceiveTimeoutMs:    20000,
		CallRingTimeoutMs:       90000,
		CallConnectTimeoutMs:    30000,
		CallPacketTimeoutMs:     10000,
		MeUrlPrefix:             "https://t.me/",
		CaptionLengthMax:        1024,
		MessageLengthMax:        4096,
		WebfileDcId:             r.cfg.DCID,
	}, nil
}

func (r *Router) helpGetNearestDc(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.NearestDc{
		Country:   "US",
		ThisDc:    r.cfg.DCID,
		NearestDc: r.cfg.DCID,
	}, nil
}

const (
	appConfigHash int32   = 4
	GramUSDRate   float64 = 1.40
)

func (r *Router) helpGetAppConfig(_ context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	if in, ok := req.(*tl.HelpGetAppConfigRequest); ok && in.Hash == appConfigHash {
		return &tl.HelpAppConfigNotModified{}, nil
	}
	return &tl.HelpAppConfig{
		Hash: appConfigHash,
		Config: &tl.JsonObject{
			Value: []tl.JSONObjectValueClass{
				&tl.JsonObjectValue{Key: "upload_max_fileparts_default", Value: &tl.JsonNumber{Value: 4000}},
				&tl.JsonObjectValue{Key: "upload_max_fileparts_premium", Value: &tl.JsonNumber{Value: 8000}},
				&tl.JsonObjectValue{Key: "qr_login_camera", Value: &tl.JsonBool{Value: tl.FromBool(true)}},
				&tl.JsonObjectValue{Key: "premium_purchase_blocked", Value: &tl.JsonBool{Value: tl.FromBool(false)}},
				&tl.JsonObjectValue{Key: "premium_bot_username", Value: &tl.JsonString{Value: "PremiumBot"}},
				&tl.JsonObjectValue{Key: "premium_invoice_slug", Value: &tl.JsonString{Value: "premium_12m"}},
				&tl.JsonObjectValue{Key: "stargifts_blocked", Value: &tl.JsonBool{Value: tl.FromBool(false)}},
				&tl.JsonObjectValue{Key: "stars_purchase_blocked", Value: &tl.JsonBool{Value: tl.FromBool(false)}},
				&tl.JsonObjectValue{Key: "stars_gifts_enabled", Value: &tl.JsonBool{Value: tl.FromBool(true)}},
				&tl.JsonObjectValue{Key: "stars_paid_messages_available", Value: &tl.JsonBool{Value: tl.FromBool(true)}},
				&tl.JsonObjectValue{Key: "giveaway_gifts_purchase_available", Value: &tl.JsonBool{Value: tl.FromBool(true)}},
				&tl.JsonObjectValue{Key: "stargifts_fragment_resale_enabled", Value: &tl.JsonBool{Value: tl.FromBool(true)}},
				&tl.JsonObjectValue{Key: "onchain_stargift_offers_enabled", Value: &tl.JsonBool{Value: tl.FromBool(true)}},
				&tl.JsonObjectValue{Key: "stargifts_stars_resale", Value: &tl.JsonString{Value: "default"}},
				&tl.JsonObjectValue{Key: "stargifts_ton_resale", Value: &tl.JsonString{Value: "default"}},
				&tl.JsonObjectValue{Key: "stargifts_convert_period_max", Value: &tl.JsonNumber{Value: 7776000}},
				&tl.JsonObjectValue{Key: "stargifts_pinned_to_top_limit", Value: &tl.JsonNumber{Value: 6}},
				&tl.JsonObjectValue{Key: "stargifts_message_length_max", Value: &tl.JsonNumber{Value: 255}},
				&tl.JsonObjectValue{Key: "stars_usd_sell_rate_x1000", Value: &tl.JsonNumber{Value: 1410}},
				&tl.JsonObjectValue{Key: "stars_usd_withdraw_rate_x1000", Value: &tl.JsonNumber{Value: 1300}},
				&tl.JsonObjectValue{Key: "ton_usd_rate", Value: &tl.JsonNumber{Value: GramUSDRate}},
				&tl.JsonObjectValue{Key: "wallet_available", Value: &tl.JsonBool{Value: tl.FromBool(true)}},
				&tl.JsonObjectValue{Key: "wallet_transfer_min_nanos", Value: &tl.JsonNumber{Value: 1000000}},
			},
		},
	}, nil
}

func (r *Router) helpGetCountriesList(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.HelpCountriesList{
		Hash: 1,
		Countries: []tl.HelpCountryClass{
			&tl.HelpCountry{
				Iso2:        "US",
				DefaultName: "USA",
				CountryCodes: []tl.HelpCountryCodeClass{
					&tl.HelpCountryCode{CountryCode: "1", Patterns: tl.Ptr([]string{"XXX XXX XXXX"})},
				},
			},
			&tl.HelpCountry{
				Iso2:        "CN",
				DefaultName: "China",
				CountryCodes: []tl.HelpCountryCodeClass{
					&tl.HelpCountryCode{CountryCode: "86", Patterns: tl.Ptr([]string{"XXX XXXX XXXX"})},
				},
			},
		},
	}, nil
}

func (r *Router) helpGetCdnConfig(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.CdnConfig{PublicKeys: nil}, nil
}

func (r *Router) helpGetTermsOfServiceUpdate(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.HelpTermsOfServiceUpdateEmpty{Expires: int32(time.Now().Unix()) + 86400}, nil
}

func defaultPeerColors() []tl.HelpPeerColorOptionClass {
	palette := [][2]int32{
		{0xCC5049, 0xFF6B6B},
		{0xD67722, 0xFF9F43},
		{0x955CDB, 0xB88BFF},
		{0x40A920, 0x6BD94E},
		{0x309EBA, 0x5CC8E6},
		{0x368AD1, 0x5CAEF0},
		{0xC7508B, 0xF07BB4},
		{0xCC5049, 0xFF6B6B},
	}
	out := make([]tl.HelpPeerColorOptionClass, 0, len(palette))
	for i, c := range palette {
		opt := &tl.HelpPeerColorOption{
			ColorId:    int32(i),
			Colors:     &tl.HelpPeerColorSet{Colors: []int32{c[0]}},
			DarkColors: &tl.HelpPeerColorSet{Colors: []int32{c[1]}},
		}
		if i >= 7 {
			opt.ChannelMinLevel = tl.Ptr(int32(1))
			opt.GroupMinLevel = tl.Ptr(int32(1))
		}
		out = append(out, opt)
	}
	return out
}

func (r *Router) helpGetPeerColors(_ context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	if in, ok := req.(*tl.HelpGetPeerColorsRequest); ok && in.Hash == 1 {
		return &tl.HelpPeerColorsNotModified{}, nil
	}
	return &tl.HelpPeerColors{Hash: 1, Colors: defaultPeerColors()}, nil
}

func (r *Router) helpGetPeerProfileColors(_ context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	if in, ok := req.(*tl.HelpGetPeerProfileColorsRequest); ok && in.Hash == 1 {
		return &tl.HelpPeerColorsNotModified{}, nil
	}
	return &tl.HelpPeerColors{Hash: 1, Colors: defaultPeerColors()}, nil
}

func (r *Router) helpGetTimezonesList(_ context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	if in, ok := req.(*tl.HelpGetTimezonesListRequest); ok && in.Hash == 1 {
		return &tl.HelpTimezonesListNotModified{}, nil
	}
	return &tl.HelpTimezonesList{Hash: 1, Timezones: nil}, nil
}

func (r *Router) helpGetPromoData(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.HelpPromoDataEmpty{Expires: int32(time.Now().Unix()) + 3600}, nil
}

func (r *Router) helpGetInviteText(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.HelpInviteText{Message: "Join me on margeleT Server!"}, nil
}

func (r *Router) helpGetSupportName(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.HelpSupportName{Name: "margeleT Support"}, nil
}

func (r *Router) helpGetAppUpdate(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.HelpNoAppUpdate{}, nil
}

func (r *Router) helpBoolOK(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return tl.FromBool(true), nil
}

func (r *Router) helpGetSupport(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	u, _ := r.store.GetUserByID(ctx, 777000)
	return &tl.HelpSupport{
		PhoneNumber: "42777",
		User:        r.userToTL(ctx, u, sc.UserID),
	}, nil
}

func (r *Router) helpGetRecentMeUrls(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.HelpRecentMeUrls{}, nil
}

func (r *Router) helpGetDeepLinkInfo(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.HelpDeepLinkInfoEmpty{}, nil
}

func (r *Router) helpGetPassportConfig(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.HelpPassportConfigNotModified{}, nil
}

func (r *Router) helpGetUserInfo(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	return &tl.HelpUserInfoEmpty{}, nil
}

func (r *Router) helpGetPremiumPromo(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	isPremium := false
	viewerID := int64(0)
	if sc != nil && sc.UserID != 0 {
		viewerID = sc.UserID
		if u, err := r.store.GetUserByID(ctx, viewerID); err == nil && u != nil {
			isPremium = u.IsPremium
		}
	}
	var users []tl.UserClass
	if bot, err := r.store.GetUserByUsername(ctx, "PremiumBot"); err == nil && bot != nil {
		users = append(users, r.userToTL(ctx, bot, viewerID))
	}
	return &tl.HelpPremiumPromo{
		StatusText: "Subscribe to Telegram Premium with your GRAM wallet balance.",
		PeriodOptions: []tl.PremiumSubscriptionOptionClass{
			&tl.PremiumSubscriptionOption{
				Current:      isPremium,
				Months:       12,
				Currency:     "USD",
				Amount:       3599,
				BotUrl:       "https://t.me/$premium_12m",
				StoreProduct: tl.Ptr("org.telegram.telegramPremium.annual"),
			},
			&tl.PremiumSubscriptionOption{
				Months:       6,
				Currency:     "USD",
				Amount:       2199,
				BotUrl:       "https://t.me/$premium_6m",
				StoreProduct: tl.Ptr("org.telegram.telegramPremium.semiannual"),
			},
			&tl.PremiumSubscriptionOption{
				Months:       1,
				Currency:     "USD",
				Amount:       499,
				BotUrl:       "https://t.me/$premium_1m",
				StoreProduct: tl.Ptr("org.telegram.telegramPremium.monthly"),
			},
		},
		Users: users,
	}, nil
}
