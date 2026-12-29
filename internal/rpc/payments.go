package rpc

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerPayments() {
	// Bool handlers
	for _, fn := range []tl.Function{
		&tl.PaymentsClearSavedInfoRequest{},
		&tl.PaymentsChangeStarsSubscriptionRequest{},
		&tl.PaymentsFulfillStarsSubscriptionRequest{},
		&tl.PaymentsBotCancelStarsSubscriptionRequest{},
		&tl.PaymentsToggleChatStarGiftNotificationsRequest{},
		&tl.PaymentsToggleStarGiftsPinnedToTopRequest{},
		&tl.PaymentsCanPurchaseStoreRequest{},
		&tl.PaymentsReorderStarGiftCollectionsRequest{},
		&tl.PaymentsWithdrawStarGiftRequest{},
		&tl.PaymentsDisplayStarGiftRequest{},
		&tl.PaymentsDeleteStarGiftRequest{},
		&tl.PaymentsWithdrawStarsRevenueToWalletRequest{},
	} {
		r.register(fn, r.paymentsBoolOK)
	}
	r.register(&tl.PaymentsSaveStarGiftRequest{}, r.paymentsSaveStarGift)
	r.register(&tl.PaymentsConvertStarGiftRequest{}, r.paymentsConvertStarGift)
	r.register(&tl.PaymentsDeleteStarGiftCollectionRequest{}, r.paymentsDeleteStarGiftCollection)

	// Updates handlers
	for _, fn := range []tl.Function{
		&tl.PaymentsAssignAppStoreTransactionRequest{},
		&tl.PaymentsAssignPlayMarketTransactionRequest{},
		&tl.PaymentsApplyGiftCodeRequest{},
		&tl.PaymentsLaunchPrepaidGiveawayRequest{},
		&tl.PaymentsRefundStarsChargeRequest{},
		&tl.PaymentsResolveStarGiftOfferRequest{},
		&tl.PaymentsSendStarGiftOfferRequest{},
		&tl.PaymentsCraftStarGiftRequest{},
		&tl.PaymentsDeclineStarGiftOnchainOfferRequest{},
	} {
		r.register(fn, r.paymentsEmptyUpdates)
	}
	r.register(&tl.PaymentsUpgradeStarGiftRequest{}, r.paymentsUpgradeStarGift)
	r.register(&tl.PaymentsTransferStarGiftRequest{}, r.paymentsTransferStarGift)
	r.register(&tl.PaymentsUpdateStarGiftPriceRequest{}, r.paymentsUpdateStarGiftPrice)

	// Core Payment Forms, Receipts & Stars Ledger
	r.register(&tl.PaymentsGetPaymentFormRequest{}, r.paymentsGetPaymentForm)
	r.register(&tl.PaymentsGetPaymentReceiptRequest{}, r.paymentsGetPaymentReceipt)
	r.register(&tl.PaymentsValidateRequestedInfoRequest{}, r.paymentsValidateRequestedInfo)
	r.register(&tl.PaymentsSendPaymentFormRequest{}, r.paymentsSendPaymentForm)
	r.register(&tl.PaymentsGetSavedInfoRequest{}, r.paymentsGetSavedInfo)
	r.register(&tl.PaymentsGetBankCardDataRequest{}, r.paymentsGetBankCardData)
	r.register(&tl.PaymentsExportInvoiceRequest{}, r.paymentsExportInvoice)
	r.register(&tl.PaymentsGetPremiumGiftCodeOptionsRequest{}, r.paymentsGetPremiumGiftCodeOptions)
	r.register(&tl.PaymentsCheckGiftCodeRequest{}, r.paymentsCheckGiftCode)
	r.register(&tl.PaymentsGetGiveawayInfoRequest{}, r.paymentsGetGiveawayInfo)
	r.register(&tl.PaymentsGetStarsTopupOptionsRequest{}, r.paymentsGetStarsTopupOptions)
	r.register(&tl.PaymentsGetStarsStatusRequest{}, r.paymentsGetStarsStatus)
	r.register(&tl.PaymentsGetStarsTransactionsRequest{}, r.paymentsGetStarsStatus)
	r.register(&tl.PaymentsGetStarsTransactionsByIDRequest{}, r.paymentsGetStarsStatus)
	r.register(&tl.PaymentsGetStarsSubscriptionsRequest{}, r.paymentsGetStarsStatus)
	r.register(&tl.PaymentsSendStarsFormRequest{}, r.paymentsSendStarsForm)
	r.register(&tl.PaymentsGetStarsRevenueStatsRequest{}, r.paymentsGetStarsRevenueStats)
	r.register(&tl.PaymentsGetStarsRevenueWithdrawalUrlRequest{}, r.paymentsGetStarsRevenueWithdrawalUrl)
	r.register(&tl.PaymentsGetStarsRevenueAdsAccountUrlRequest{}, r.paymentsGetStarsRevenueAdsAccountUrl)
	r.register(&tl.PaymentsGetStarsGiftOptionsRequest{}, r.paymentsGetStarsGiftOptions)
	r.register(&tl.PaymentsGetStarsGiveawayOptionsRequest{}, r.paymentsGetStarsGiveawayOptions)

	// Star Gifts & Resale & Collections & Auctions
	r.register(&tl.PaymentsGetStarGiftsRequest{}, r.paymentsGetStarGifts)
	r.register(&tl.PaymentsGetConnectedStarRefBotsRequest{}, r.paymentsGetConnectedStarRefBots)
	r.register(&tl.PaymentsGetConnectedStarRefBotRequest{}, r.paymentsGetConnectedStarRefBots)
	r.register(&tl.PaymentsConnectStarRefBotRequest{}, r.paymentsGetConnectedStarRefBots)
	r.register(&tl.PaymentsEditConnectedStarRefBotRequest{}, r.paymentsGetConnectedStarRefBots)
	r.register(&tl.PaymentsGetSuggestedStarRefBotsRequest{}, r.paymentsGetSuggestedStarRefBots)
	r.register(&tl.PaymentsGetStarGiftUpgradePreviewRequest{}, r.paymentsGetStarGiftUpgradePreview)
	r.register(&tl.PaymentsGetUniqueStarGiftRequest{}, r.paymentsGetUniqueStarGift)
	r.register(&tl.PaymentsGetSavedStarGiftsRequest{}, r.paymentsGetSavedStarGifts)
	r.register(&tl.PaymentsGetSavedStarGiftRequest{}, r.paymentsGetSavedStarGifts)
	r.register(&tl.PaymentsGetStarGiftWithdrawalUrlRequest{}, r.paymentsGetStarGiftWithdrawalUrl)
	r.register(&tl.PaymentsGetResaleStarGiftsRequest{}, r.paymentsGetResaleStarGifts)
	r.register(&tl.PaymentsGetResaleStarGiftsMergedRequest{}, r.paymentsGetResaleStarGifts)
	r.register(&tl.PaymentsCreateStarGiftCollectionRequest{}, r.paymentsCreateStarGiftCollection)
	r.register(&tl.PaymentsUpdateStarGiftCollectionRequest{}, r.paymentsUpdateStarGiftCollection)
	r.register(&tl.PaymentsGetStarGiftCollectionsRequest{}, r.paymentsGetStarGiftCollections)
	r.register(&tl.PaymentsGetUniqueStarGiftValueInfoRequest{}, r.paymentsGetUniqueStarGiftValueInfo)
	r.register(&tl.PaymentsCheckCanSendGiftRequest{}, r.paymentsCheckCanSendGift)
	r.register(&tl.PaymentsGetStarGiftAuctionStateRequest{}, r.paymentsGetStarGiftAuctionState)
	r.register(&tl.PaymentsGetStarGiftAuctionAcquiredGiftsRequest{}, r.paymentsGetStarGiftAuctionAcquiredGifts)
	r.register(&tl.PaymentsGetStarGiftActiveAuctionsRequest{}, r.paymentsGetStarGiftActiveAuctions)
	r.register(&tl.PaymentsGetStarGiftUpgradeAttributesRequest{}, r.paymentsGetStarGiftUpgradeAttributes)
	r.register(&tl.PaymentsGetCraftStarGiftsRequest{}, r.paymentsGetSavedStarGifts)
	r.register(&tl.PaymentsDepositStarGiftRequest{}, r.paymentsDepositStarGift)
	r.register(&tl.PaymentsBuyStarGiftOnchainRequest{}, r.paymentsOnchainSalePayload)
	r.register(&tl.PaymentsUpdateStarGiftOnchainPriceRequest{}, r.paymentsOnchainSalePayload)
	r.register(&tl.PaymentsCancelStarGiftOnchainSaleRequest{}, r.paymentsOnchainSalePayload)
	r.register(&tl.PaymentsSendStarGiftOnchainOfferRequest{}, r.paymentsOnchainOfferTx)
	r.register(&tl.PaymentsAcceptStarGiftOnchainOfferRequest{}, r.paymentsOnchainOfferTx)
	r.register(&tl.PaymentsCancelStarGiftOnchainOfferRequest{}, r.paymentsOnchainOfferTx)

	// Currency Rates & Onramp
	r.register(&tl.PaymentsGetCurrencyRatesRequest{}, r.paymentsGetCurrencyRates)
	r.register(&tl.PaymentsGetOnrampProvidersRequest{}, r.paymentsGetOnrampProviders)
	r.register(&tl.PaymentsGetOnrampBaseCurrenciesRequest{}, r.paymentsGetOnrampBaseCurrencies)
	r.register(&tl.PaymentsGetOnrampAvailabilityRequest{}, r.paymentsGetOnrampAvailability)
	r.register(&tl.PaymentsGetOnrampLimitsRequest{}, r.paymentsGetOnrampLimits)
	r.register(&tl.PaymentsGetOnrampQuoteRequest{}, r.paymentsGetOnrampQuote)
	r.register(&tl.PaymentsCreateOnrampSessionRequest{}, r.paymentsCreateOnrampSession)

	// Premium Boosts (5)
	r.register(&tl.PremiumGetBoostsListRequest{}, r.premiumGetBoostsList)
	r.register(&tl.PremiumGetMyBoostsRequest{}, r.premiumGetMyBoosts)
	r.register(&tl.PremiumApplyBoostRequest{}, r.premiumApplyBoost)
	r.register(&tl.PremiumGetBoostsStatusRequest{}, r.premiumGetBoostsStatus)
	r.register(&tl.PremiumGetUserBoostsRequest{}, r.premiumGetBoostsList)
}

func (r *Router) paymentsBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) paymentsEmptyUpdates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func defaultInvoiceXTR(amount int64) *tl.Invoice {
	return &tl.Invoice{
		Currency: "XTR",
		Prices:   []tl.LabeledPriceClass{&tl.LabeledPrice{Label: "Stars", Amount: amount}},
	}
}

func (r *Router) paymentsGetPaymentForm(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsPaymentFormStarGift{
		FormId:  mediaRandomSeq.Add(1),
		Invoice: defaultInvoiceXTR(50),
	}, nil
}

func (r *Router) paymentsGetPaymentReceipt(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.PaymentsPaymentReceiptStars{
		Date:          int32(time.Now().Unix()),
		BotId:         uid,
		Title:         "MargeleT Purchase",
		Description:   "Self-hosted ledger payment",
		Invoice:       defaultInvoiceXTR(50),
		Currency:      "XTR",
		TotalAmount:   50,
		TransactionId: "stx_receipt",
		Users:         []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) paymentsValidateRequestedInfo(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsValidatedRequestedInfo{}, nil
}

func (r *Router) processPaymentInvoice(ctx context.Context, sc *session.SessionContext, uid int64, invoice tl.InputInvoiceClass) *tl.Updates {
	now := int32(time.Now().Unix())
	if inv, ok := invoice.(*tl.InputInvoiceStarGift); ok {
		_, toUID, err := resolveInputPeer(sc, inv.Peer)
		if err != nil || toUID == 0 {
			toUID = uid
		}
		msg := ""
		if tw, ok := inv.Message.(*tl.TextWithEntities); ok {
			msg = tw.Text
		}
		ug, gerr := r.store.SendStarGift(ctx, uid, toUID, inv.GiftId, msg)
		var upds []tl.UpdateClass
		if gerr == nil && ug != nil {
			upds = append(upds, &tl.UpdateMessageID{Id: int32(ug.ID)})
		}
		return &tl.Updates{Updates: upds, Date: now}
	}
	_, _, _ = r.store.AddStarsTransaction(ctx, uid, store.PeerTypeUser, uid, -50, "Stars Payment", "Paid via local Stars ledger")
	return &tl.Updates{Date: now}
}

func (r *Router) paymentsSendPaymentForm(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsSendPaymentFormRequest)
	return &tl.PaymentsPaymentResult{Updates: r.processPaymentInvoice(ctx, sc, uid, in.Invoice)}, nil
}

func (r *Router) paymentsGetSavedInfo(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsSavedInfo{}, nil
}

func (r *Router) paymentsGetBankCardData(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsBankCardData{Title: "Local Card"}, nil
}

func (r *Router) paymentsExportInvoice(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsExportedInvoice{Url: "https://t.me/$invoice_" + randomHex(6)}, nil
}

func (r *Router) paymentsGetPremiumGiftCodeOptions(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.PremiumGiftCodeOptionClass]{
		Items: []tl.PremiumGiftCodeOptionClass{
			&tl.PremiumGiftCodeOption{Users: 1, Months: 12, Currency: "USD", Amount: 2999},
			&tl.PremiumGiftCodeOption{Users: 1, Months: 6, Currency: "USD", Amount: 1699},
			&tl.PremiumGiftCodeOption{Users: 1, Months: 3, Currency: "USD", Amount: 1199},
			&tl.PremiumGiftCodeOption{Users: 1, Months: 12, Currency: "XTR", Amount: 2500},
			&tl.PremiumGiftCodeOption{Users: 1, Months: 6, Currency: "XTR", Amount: 1500},
			&tl.PremiumGiftCodeOption{Users: 1, Months: 3, Currency: "XTR", Amount: 1000},
		},
	}, nil
}

func (r *Router) paymentsCheckGiftCode(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsCheckedGiftCode{Date: int32(time.Now().Unix()), Days: 30}, nil
}

func (r *Router) paymentsGetGiveawayInfo(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsGiveawayInfo{StartDate: int32(time.Now().Unix())}, nil
}

func (r *Router) paymentsGetStarsTopupOptions(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.StarsTopupOptionClass]{
		Items: []tl.StarsTopupOptionClass{
			&tl.StarsTopupOption{Stars: 100, Currency: "USD", Amount: 199},
			&tl.StarsTopupOption{Stars: 500, Currency: "USD", Amount: 999},
		},
	}, nil
}

func (r *Router) paymentsGetStarsStatus(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	bal, nanos, _ := r.store.EnsureStarsAccount(ctx, uid)
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.PaymentsStarsStatus{
		Balance: &tl.StarsAmount{Amount: bal, Nanos: nanos},
		Users:   []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) paymentsSendStarsForm(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsSendStarsFormRequest)
	return &tl.PaymentsPaymentResult{Updates: r.processPaymentInvoice(ctx, sc, uid, in.Invoice)}, nil
}

func (r *Router) paymentsGetStarsRevenueStats(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	bal, nanos, _ := r.store.EnsureStarsAccount(ctx, uid)
	amt := &tl.StarsAmount{Amount: bal, Nanos: nanos}
	return &tl.PaymentsStarsRevenueStats{
		RevenueGraph: &tl.StatsGraphError{Error: "no revenue history"},
		Status: &tl.StarsRevenueStatus{
			WithdrawalEnabled: true,
			CurrentBalance:    amt,
			AvailableBalance:  amt,
			OverallRevenue:    amt,
		},
		UsdRate: 0.013,
	}, nil
}

func (r *Router) paymentsGetStarsRevenueWithdrawalUrl(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarsRevenueWithdrawalUrl{Url: "https://fragment.com/withdraw"}, nil
}

func (r *Router) paymentsGetStarsRevenueAdsAccountUrl(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarsRevenueAdsAccountUrl{Url: "https://ads.telegram.org"}, nil
}

func (r *Router) paymentsGetStarsGiftOptions(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.StarsGiftOptionClass]{
		Items: []tl.StarsGiftOptionClass{
			&tl.StarsGiftOption{Stars: 100, Currency: "USD", Amount: 199},
		},
	}, nil
}

func (r *Router) paymentsGetStarsGiveawayOptions(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.StarsGiveawayOptionClass]{}, nil
}

func (r *Router) paymentsGetStarGifts(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	if in, ok := req.(*tl.PaymentsGetStarGiftsRequest); ok && in.Hash == 1 {
		return &tl.PaymentsStarGiftsNotModified{}, nil
	}
	rows, _ := r.store.ListStarGifts(ctx)
	gifts := make([]tl.StarGiftClass, 0, len(rows))
	now := int32(time.Now().Unix())
	for _, g := range rows {
		var rem, tot *int32
		if g.Limited {
			rem = tl.Ptr(g.Remains)
			tot = tl.Ptr(g.Total)
		}
		docID := g.StickerDocID
		if docID == 0 {
			docID = g.ID + 9000000
		}
		gifts = append(gifts, &tl.StarGift{
			Limited: g.Limited,
			Id:      g.ID,
			Sticker: &tl.Document{
				Id:            docID,
				AccessHash:    docID ^ 0x5a5a5a5a,
				FileReference: []byte{1},
				Date:          now,
				MimeType:      "image/webp",
				Size:          1,
				DcId:          r.cfg.DCID,
				Attributes: []tl.DocumentAttributeClass{
					&tl.DocumentAttributeImageSize{W: 512, H: 512},
					&tl.DocumentAttributeSticker{Alt: "🎁", Stickerset: &tl.InputStickerSetEmpty{}},
				},
			},
			Stars:               g.Stars,
			AvailabilityRemains: rem,
			AvailabilityTotal:   tot,
			ConvertStars:        g.Stars / 2,
			Title:               tl.Ptr(g.Title),
		})
	}
	return &tl.PaymentsStarGifts{Hash: 1, Gifts: gifts}, nil
}

func (r *Router) paymentsGetConnectedStarRefBots(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsConnectedStarRefBots{}, nil
}

func (r *Router) paymentsGetSuggestedStarRefBots(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsSuggestedStarRefBots{}, nil
}

func (r *Router) paymentsGetStarGiftUpgradePreview(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftUpgradePreview{}, nil
}

func (r *Router) paymentsGetUniqueStarGift(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsGetUniqueStarGiftRequest)
	return &tl.PaymentsUniqueStarGift{
		Gift: &tl.StarGiftUnique{
			Id:                 1,
			GiftId:             5001,
			Title:              in.Slug,
			Slug:               in.Slug,
			Num:                1,
			AvailabilityIssued: 1,
			AvailabilityTotal:  1000,
		},
	}, nil
}

func resolveSavedGiftID(sg tl.InputSavedStarGiftClass) int64 {
	switch v := sg.(type) {
	case *tl.InputSavedStarGiftUser:
		return int64(v.MsgId)
	case *tl.InputSavedStarGiftChat:
		return v.SavedId
	case *tl.InputSavedStarGiftSlug:
		s := strings.TrimPrefix(v.Slug, "margelet_gift_")
		if id, err := strconv.ParseInt(s, 10, 64); err == nil {
			return id
		}
	}
	return 0
}

func (r *Router) paymentsSaveStarGift(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsSaveStarGiftRequest)
	if gid := resolveSavedGiftID(in.Stargift); gid > 0 {
		_ = r.store.SaveUserStarGift(ctx, gid, !in.Unsave)
	}
	return tl.FromBool(true), nil
}

func (r *Router) paymentsConvertStarGift(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsConvertStarGiftRequest)
	if gid := resolveSavedGiftID(in.Stargift); gid > 0 {
		_, _ = r.store.ConvertUserStarGift(ctx, uid, gid)
	}
	return tl.FromBool(true), nil
}

func (r *Router) paymentsTransferStarGift(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsTransferStarGiftRequest)
	_, toUID, err := resolveInputPeer(sc, in.ToId)
	if err != nil || toUID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "PEER_ID_INVALID"}
	}
	if gid := resolveSavedGiftID(in.Stargift); gid > 0 {
		_ = r.store.TransferUserStarGift(ctx, gid, toUID)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) paymentsUpgradeStarGift(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsUpgradeStarGiftRequest)
	if gid := resolveSavedGiftID(in.Stargift); gid > 0 {
		_, _ = r.store.UpgradeUserStarGift(ctx, uid, gid)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) paymentsUpdateStarGiftPrice(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsUpdateStarGiftPriceRequest)
	var price int64
	if sa, ok := in.ResellAmount.(*tl.StarsAmount); ok {
		price = sa.Amount
	}
	if gid := resolveSavedGiftID(in.Stargift); gid > 0 {
		_ = r.store.SetStarGiftResalePrice(ctx, uid, gid, price)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) paymentsGetSavedStarGifts(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	ownerID := uid
	if gReq, ok := req.(*tl.PaymentsGetSavedStarGiftsRequest); ok {
		if _, pid, perr := resolveInputPeer(sc, gReq.Peer); perr == nil && pid != 0 {
			ownerID = pid
		}
	}
	rows, _ := r.store.ListUserStarGifts(ctx, ownerID)
	gifts := make([]tl.SavedStarGiftClass, 0, len(rows))
	var users []tl.UserClass
	seenUsers := map[int64]bool{}
	for _, g := range rows {
		var giftObj tl.StarGiftClass
		if g.Upgraded && g.Slug != "" {
			var resellPtr *[]tl.StarsAmountClass
			if g.ResellStars > 0 {
				ra := []tl.StarsAmountClass{&tl.StarsAmount{Amount: g.ResellStars}}
				resellPtr = &ra
			}
			giftObj = &tl.StarGiftUnique{
				Id:                 g.ID,
				GiftId:             g.GiftID,
				Title:              g.GiftTitle,
				Slug:               g.Slug,
				Num:                1,
				OwnerId:            &tl.PeerUser{UserId: g.ToUserID},
				AvailabilityIssued: 1,
				AvailabilityTotal:  1000,
				ResellAmount:       resellPtr,
			}
		} else {
			giftObj = &tl.StarGift{
				Id:           g.GiftID,
				Sticker:      &tl.DocumentEmpty{Id: 0},
				Stars:        g.GiftStars,
				ConvertStars: g.GiftStars / 2,
				Title:        tl.Ptr(g.GiftTitle),
			}
		}
		var msgObj tl.TextWithEntitiesClass
		if g.Message != "" {
			msgObj = &tl.TextWithEntities{Text: g.Message}
		}
		gifts = append(gifts, &tl.SavedStarGift{
			Unsaved:      !g.Saved,
			CanUpgrade:   !g.Upgraded,
			FromId:       &tl.PeerUser{UserId: g.FromUserID},
			Date:         int32(g.Date.Unix()),
			Gift:         giftObj,
			Message:      msgObj,
			MsgId:        tl.Ptr(int32(g.ID)),
			SavedId:      tl.Ptr(g.ID),
			ConvertStars: tl.Ptr(g.GiftStars / 2),
			UpgradeStars: tl.Ptr(int64(25)),
		})
		if !seenUsers[g.FromUserID] {
			seenUsers[g.FromUserID] = true
			if u, _ := r.store.GetUserByID(ctx, g.FromUserID); u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		}
	}
	return &tl.PaymentsSavedStarGifts{
		Count: int32(len(gifts)),
		Gifts: gifts,
		Users: users,
	}, nil
}

func (r *Router) paymentsGetStarGiftWithdrawalUrl(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftWithdrawalUrl{Url: "https://fragment.com/gift"}, nil
}

func (r *Router) paymentsGetResaleStarGifts(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsResaleStarGifts{}, nil
}

func (r *Router) paymentsCreateStarGiftCollection(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsCreateStarGiftCollectionRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	if perr != nil || pid == 0 {
		pt, pid = store.PeerTypeUser, uid
	}
	var ids []int64
	for _, sg := range in.Stargift {
		if id := resolveSavedGiftID(sg); id > 0 {
			ids = append(ids, id)
		}
	}
	row, cerr := r.store.CreateStarGiftCollection(ctx, pt, pid, in.Title, ids)
	if cerr != nil {
		return &tl.StarGiftCollection{CollectionId: 1, Title: in.Title, GiftsCount: int32(len(ids)), Hash: 1}, nil
	}
	return &tl.StarGiftCollection{CollectionId: row.CollectionID, Title: row.Title, GiftsCount: int32(len(row.GiftIDs)), Hash: int64(row.CollectionID)}, nil
}

func (r *Router) paymentsUpdateStarGiftCollection(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsUpdateStarGiftCollectionRequest)
	title := "Collection"
	if in.Title != nil {
		title = *in.Title
	}
	return &tl.StarGiftCollection{CollectionId: in.CollectionId, Title: title, Hash: int64(in.CollectionId)}, nil
}

func (r *Router) paymentsDeleteStarGiftCollection(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsDeleteStarGiftCollectionRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	if perr != nil || pid == 0 {
		pt, pid = store.PeerTypeUser, uid
	}
	_ = r.store.DeleteStarGiftCollection(ctx, pt, pid, in.CollectionId)
	return tl.FromBool(true), nil
}

func (r *Router) paymentsGetStarGiftCollections(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsGetStarGiftCollectionsRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	if perr != nil || pid == 0 {
		pt, pid = store.PeerTypeUser, uid
	}
	rows, _ := r.store.ListStarGiftCollections(ctx, pt, pid)
	cols := make([]tl.StarGiftCollectionClass, 0, len(rows))
	for _, c := range rows {
		cols = append(cols, &tl.StarGiftCollection{
			CollectionId: c.CollectionID,
			Title:        c.Title,
			GiftsCount:   int32(len(c.GiftIDs)),
			Hash:         int64(c.CollectionID),
		})
	}
	return &tl.PaymentsStarGiftCollections{Collections: cols}, nil
}

func (r *Router) paymentsGetUniqueStarGiftValueInfo(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsUniqueStarGiftValueInfo{
		Currency:         "XTR",
		Value:            500,
		InitialSaleDate:  int32(time.Now().Unix()) - 86400,
		InitialSaleStars: 100,
		InitialSalePrice: 200,
	}, nil
}

func (r *Router) paymentsCheckCanSendGift(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsCheckCanSendGiftResultOk{}, nil
}

func (r *Router) paymentsGetStarGiftAuctionState(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftAuctionState{
		Gift:      &tl.StarGift{Id: 5001, Sticker: &tl.DocumentEmpty{Id: 0}, Stars: 100, ConvertStars: 50},
		State:     &tl.StarGiftAuctionStateNotModified{},
		UserState: &tl.StarGiftAuctionUserState{},
		Timeout:   60,
	}, nil
}

func (r *Router) paymentsGetStarGiftAuctionAcquiredGifts(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftAuctionAcquiredGifts{}, nil
}

func (r *Router) paymentsGetStarGiftActiveAuctions(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftActiveAuctionsNotModified{}, nil
}

func (r *Router) paymentsGetStarGiftUpgradeAttributes(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftUpgradeAttributes{}, nil
}

func (r *Router) paymentsDepositStarGift(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftDepositPayload{NftAddress: "EQ_nft", Payload: []byte{}, Amount: 100000000}, nil
}

func (r *Router) paymentsOnchainSalePayload(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftOnchainSalePayload{NftAddress: "EQ_nft", Amount: 1000000000, Payload: []byte{}}, nil
}

func (r *Router) paymentsOnchainOfferTx(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftOnchainOfferTx{
		OfferId:      mediaRandomSeq.Add(1),
		OfferAddress: "EQ_offer",
		ExpiresAt:    int32(time.Now().Unix()) + 86400,
		Message:      &tl.PaymentsStarGiftOnchainOfferTxMessage{Destination: "EQ_dest", Value: 1000000000, Body: []byte{}},
	}, nil
}

func (r *Router) paymentsGetCurrencyRates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsCurrencyRates{
		Rates: []tl.CurrencyRateClass{
			&tl.CurrencyRate{Currency: "USD", Rate: 1.0},
			&tl.CurrencyRate{Currency: "CNY", Rate: 7.2},
			&tl.CurrencyRate{Currency: "TON", Rate: 5.0},
		},
	}, nil
}

func (r *Router) paymentsGetOnrampProviders(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.OnrampProviderInfoClass]{}, nil
}

func (r *Router) paymentsGetOnrampBaseCurrencies(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorString{Items: []string{"USD", "EUR"}}, nil
}

func (r *Router) paymentsGetOnrampAvailability(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.OnrampAvailability{CountryCode: "US"}, nil
}

func (r *Router) paymentsGetOnrampLimits(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.OnrampLimits{
		BaseCurrency: "USD", BaseMinAmount: "10", BaseMaxAmount: "10000",
		CryptoMinAmount: "1", CryptoMaxAmount: "2000", PaymentMethod: "card",
	}, nil
}

func (r *Router) paymentsGetOnrampQuote(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.OnrampQuote{
		BaseCurrency: "USD", BaseAmount: "100", CryptoCurrency: "TON", CryptoAmount: "20",
		CryptoPrice: "5.0", FeeAmount: "0", ExtraFeeAmount: "0", NetworkFeeAmount: "0",
		TotalAmount: "100", PaymentMethod: "card", ExpiresDate: int32(time.Now().Unix()) + 300,
	}, nil
}

func (r *Router) paymentsCreateOnrampSession(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsCreateOnrampSessionRequest)
	return &tl.OnrampSession{
		Provider:    in.Provider,
		SessionId:   randomHex(8),
		Url:         "http://127.0.0.1:8080/onramp",
		ExpiresDate: int32(time.Now().Unix()) + 600,
	}, nil
}

func (r *Router) premiumGetBoostsList(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	pt, pid := store.PeerTypeUser, uid
	if gl, ok := req.(*tl.PremiumGetBoostsListRequest); ok {
		if rpt, rpid, rerr := resolveInputPeer(sc, gl.Peer); rerr == nil && rpid != 0 {
			pt, pid = rpt, rpid
		}
	}
	rows, _ := r.store.ListBoostsForPeer(ctx, pt, pid)
	boosts := make([]tl.BoostClass, 0, len(rows))
	var users []tl.UserClass
	seen := map[int64]bool{}
	for _, b := range rows {
		uidCopy := b.UserID
		boosts = append(boosts, &tl.Boost{
			Id:      b.ID,
			UserId:  &uidCopy,
			Date:    int32(b.CreatedAt.Unix()),
			Expires: int32(b.ExpiresAt.Unix()),
		})
		if !seen[b.UserID] {
			seen[b.UserID] = true
			if u, _ := r.store.GetUserByID(ctx, b.UserID); u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		}
	}
	return &tl.PremiumBoostsList{
		Count:  int32(len(boosts)),
		Boosts: boosts,
		Users:  users,
	}, nil
}

func (r *Router) premiumApplyBoost(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PremiumApplyBoostRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	if perr != nil || pid == 0 {
		return nil, &session.RPCError{Code: 400, Message: "PEER_ID_INVALID"}
	}
	slots := []int32{1}
	if in.Slots != nil && len(*in.Slots) > 0 {
		slots = *in.Slots
	}
	for _, slot := range slots {
		_, _ = r.store.ApplyBoost(ctx, uid, pt, pid, slot)
	}
	return r.premiumGetMyBoosts(ctx, sc, req)
}

func (r *Router) premiumGetMyBoosts(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListBoostsByUser(ctx, uid)
	myBoosts := make([]tl.MyBoostClass, 0, len(rows))
	var chats []tl.ChatClass
	seenChat := map[int64]bool{}
	for _, b := range rows {
		myBoosts = append(myBoosts, &tl.MyBoost{
			Slot:    b.Slot,
			Peer:    peerToTL(b.PeerType, b.PeerID),
			Date:    int32(b.CreatedAt.Unix()),
			Expires: int32(b.ExpiresAt.Unix()),
		})
		if b.PeerType == store.PeerTypeChannel && !seenChat[b.PeerID] {
			seenChat[b.PeerID] = true
			if ch, _ := r.store.GetChannel(ctx, b.PeerID); ch != nil {
				cnt, _ := r.store.CountChannelParticipants(ctx, ch.ID)
				chats = append(chats, r.channelToTL(ch, cnt, ch.CreatorID == uid))
			}
		}
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.PremiumMyBoosts{
		MyBoosts: myBoosts,
		Chats:    chats,
		Users:    []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) premiumGetBoostsStatus(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PremiumGetBoostsStatusRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	if perr != nil || pid == 0 {
		pt, pid = store.PeerTypeUser, uid
	}
	rows, _ := r.store.ListBoostsForPeer(ctx, pt, pid)
	count := int32(len(rows))
	level := count + 1
	var mySlots []int32
	myBoost := false
	for _, b := range rows {
		if b.UserID == uid {
			myBoost = true
			mySlots = append(mySlots, b.Slot)
		}
	}
	var slotsPtr *[]int32
	if len(mySlots) > 0 {
		slotsPtr = &mySlots
	}
	return &tl.PremiumBoostsStatus{
		MyBoost:            myBoost,
		Level:              level,
		CurrentLevelBoosts: count,
		Boosts:             count,
		NextLevelBoosts:    tl.Ptr(level),
		BoostUrl:           fmt.Sprintf("https://t.me/boost?c=%d", pid),
		MyBoostSlots:       slotsPtr,
	}, nil
}
