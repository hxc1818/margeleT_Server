package rpc

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerPayments() {
	// Bool handlers
	r.register(&tl.PaymentsClearSavedInfoRequest{}, r.paymentsClearSavedInfo)
	for _, fn := range []tl.Function{
		&tl.PaymentsChangeStarsSubscriptionRequest{},
		&tl.PaymentsFulfillStarsSubscriptionRequest{},
		&tl.PaymentsBotCancelStarsSubscriptionRequest{},
		&tl.PaymentsToggleChatStarGiftNotificationsRequest{},
		&tl.PaymentsCanPurchaseStoreRequest{},
		&tl.PaymentsWithdrawStarGiftRequest{},
		&tl.PaymentsWithdrawStarsRevenueToWalletRequest{},
	} {
		r.register(fn, r.paymentsBoolOK)
	}
	r.register(&tl.PaymentsSaveStarGiftRequest{}, r.paymentsSaveStarGift)
	r.register(&tl.PaymentsConvertStarGiftRequest{}, r.paymentsConvertStarGift)
	r.register(&tl.PaymentsDeleteStarGiftCollectionRequest{}, r.paymentsDeleteStarGiftCollection)
	r.register(&tl.PaymentsToggleStarGiftsPinnedToTopRequest{}, r.paymentsToggleStarGiftsPinnedToTop)
	r.register(&tl.PaymentsReorderStarGiftCollectionsRequest{}, r.paymentsReorderStarGiftCollections)
	r.register(&tl.PaymentsDisplayStarGiftRequest{}, r.paymentsDisplayStarGift)
	r.register(&tl.PaymentsDeleteStarGiftRequest{}, r.paymentsDeleteStarGift)

	// Updates handlers
	r.register(&tl.PaymentsAssignAppStoreTransactionRequest{}, r.paymentsAssignStoreTransaction)
	r.register(&tl.PaymentsAssignPlayMarketTransactionRequest{}, r.paymentsAssignStoreTransaction)
	for _, fn := range []tl.Function{
		&tl.PaymentsLaunchPrepaidGiveawayRequest{},
		&tl.PaymentsRefundStarsChargeRequest{},
		&tl.PaymentsResolveStarGiftOfferRequest{},
		&tl.PaymentsSendStarGiftOfferRequest{},
		&tl.PaymentsCraftStarGiftRequest{},
		&tl.PaymentsDeclineStarGiftOnchainOfferRequest{},
	} {
		r.register(fn, r.paymentsEmptyUpdates)
	}
	r.register(&tl.PaymentsApplyGiftCodeRequest{}, r.paymentsApplyGiftCode)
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
	r.register(&tl.PaymentsGetStarsTransactionsRequest{}, r.paymentsGetStarsTransactions)
	r.register(&tl.PaymentsGetStarsTransactionsByIDRequest{}, r.paymentsGetStarsTransactionsByID)
	r.register(&tl.PaymentsGetStarsSubscriptionsRequest{}, r.paymentsGetStarsSubscriptions)
	r.register(&tl.PaymentsSendStarsFormRequest{}, r.paymentsSendStarsForm)
	r.register(&tl.PaymentsGetStarsRevenueStatsRequest{}, r.paymentsGetStarsRevenueStats)
	r.register(&tl.PaymentsGetStarsRevenueWithdrawalUrlRequest{}, r.paymentsGetStarsRevenueWithdrawalUrl)
	r.register(&tl.PaymentsGetStarsRevenueAdsAccountUrlRequest{}, r.paymentsGetStarsRevenueAdsAccountUrl)
	r.register(&tl.PaymentsGetStarsGiftOptionsRequest{}, r.paymentsGetStarsGiftOptions)
	r.register(&tl.PaymentsGetStarsGiveawayOptionsRequest{}, r.paymentsGetStarsGiveawayOptions)

	// Star Gifts & Resale & Collections & Auctions
	r.register(&tl.PaymentsGetStarGiftsRequest{}, r.paymentsGetStarGifts)
	r.register(&tl.PaymentsGetConnectedStarRefBotsRequest{}, r.paymentsGetConnectedStarRefBots)
	r.register(&tl.PaymentsGetConnectedStarRefBotRequest{}, r.paymentsGetConnectedStarRefBot)
	r.register(&tl.PaymentsConnectStarRefBotRequest{}, r.paymentsConnectStarRefBot)
	r.register(&tl.PaymentsEditConnectedStarRefBotRequest{}, r.paymentsEditConnectedStarRefBot)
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

const starGiftUpgradeCost int64 = 25

func defaultInvoiceXTR(label string, amount int64) *tl.Invoice {
	if label == "" {
		label = "Stars"
	}
	if amount <= 0 {
		amount = 50
	}
	return &tl.Invoice{
		Currency: "XTR",
		Prices:   []tl.LabeledPriceClass{&tl.LabeledPrice{Label: label, Amount: amount}},
	}
}

func (r *Router) starGiftStickerDoc(docID, giftID int64, now int32) *tl.Document {
	if docID == 0 {
		docID = giftID + 9000000
	}
	sz := int64(len(starGiftStickerBytes(docID)))
	if sz <= 0 {
		sz = 512
	}
	return &tl.Document{
		Id:            docID,
		AccessHash:    docID ^ 0x5a5a5a5a,
		FileReference: []byte{1},
		Date:          now,
		MimeType:      "image/webp",
		Size:          sz,
		DcId:          r.cfg.DCID,
		Attributes: []tl.DocumentAttributeClass{
			&tl.DocumentAttributeImageSize{W: 512, H: 512},
			&tl.DocumentAttributeSticker{Alt: starGiftEmojiAlt(giftID), Stickerset: &tl.InputStickerSetID{Id: 2000000001, AccessHash: 2000000001 ^ 0x51a7c3}},
		},
	}
}

// deliverServiceAction persists a MessageService entry for sender & recipient and pushes UpdateNewMessage.
func (r *Router) deliverServiceAction(ctx context.Context, sc *session.SessionContext, senderID, targetID, randomID int64, action tl.MessageActionClass) ([]tl.UpdateClass, []tl.UserClass) {
	if r.store == nil || action == nil || senderID == 0 {
		return nil, nil
	}
	if targetID == 0 {
		targetID = senderID
	}
	rawAction, err := tl.Marshal(action)
	if err != nil {
		return nil, nil
	}
	mediaJSON, _ := json.Marshal(map[string]string{
		"action_tl": base64.StdEncoding.EncodeToString(rawAction),
	})
	buildUpd := func(ownerID int64, msg store.MessageRow, pts int32) ([]byte, error) {
		return tl.Marshal(&tl.UpdateNewMessage{
			Message:  r.messageRowToTL(msg),
			Pts:      pts,
			PtsCount: 1,
		})
	}
	senderRes, recRes, err := r.store.SendDirectMessage(ctx, senderID, targetID, randomID, "", "service", mediaJSON, nil, 0, buildUpd)
	if err != nil {
		return nil, nil
	}
	now := int32(time.Now().Unix())
	senderRow, _ := r.store.GetUserByID(ctx, senderID)
	targetRow, _ := r.store.GetUserByID(ctx, targetID)
	senderMsg := r.messageRowToTL(senderRes.Msg)
	senderUpds := []tl.UpdateClass{
		&tl.UpdateNewMessage{Message: senderMsg, Pts: senderRes.PTS, PtsCount: 1},
	}
	var excl int64
	if sc != nil {
		excl = sc.AuthKeyID
	}
	var users []tl.UserClass
	if senderRow != nil {
		users = append(users, r.userToTL(ctx, senderRow, senderID))
	}
	if targetRow != nil && targetID != senderID {
		users = append(users, r.userToTL(ctx, targetRow, senderID))
	}
	if r.bus != nil {
		r.bus.PublishToUser(senderID, excl, &tl.Updates{
			Updates: senderUpds,
			Users:   users,
			Date:    now,
		})
		if recRes != nil {
			recMsg := r.messageRowToTL(recRes.Msg)
			var recUsers []tl.UserClass
			if senderRow != nil {
				recUsers = append(recUsers, r.userToTL(ctx, senderRow, targetID))
			}
			if targetRow != nil {
				recUsers = append(recUsers, r.userToTL(ctx, targetRow, targetID))
			}
			r.bus.PublishToUser(targetID, 0, &tl.Updates{
				Updates: []tl.UpdateClass{&tl.UpdateNewMessage{Message: recMsg, Pts: recRes.PTS, PtsCount: 1}},
				Users:   recUsers,
				Date:    now,
			})
		}
	}
	return senderUpds, users
}

func starGiftErrToRPC(err error) error {
	switch {
	case errors.Is(err, store.ErrInsufficientFunds):
		return &session.RPCError{Code: 400, Message: "BALANCE_TOO_LOW"}
	case errors.Is(err, store.ErrGiftSoldOut):
		return &session.RPCError{Code: 400, Message: "STARGIFT_USAGE_LIMITED"}
	case errors.Is(err, store.ErrGiftNotFound):
		return &session.RPCError{Code: 400, Message: "STARGIFT_INVALID"}
	case errors.Is(err, store.ErrForbidden):
		return &session.RPCError{Code: 403, Message: "STARGIFT_NOT_OWNED"}
	case errors.Is(err, store.ErrGiftAlreadyUpgraded):
		return &session.RPCError{Code: 400, Message: "STARGIFT_ALREADY_UPGRADED"}
	case errors.Is(err, store.ErrGiftAlreadyConverted):
		return &session.RPCError{Code: 400, Message: "STARGIFT_ALREADY_CONVERTED"}
	case errors.Is(err, store.ErrInvalidAmount):
		return &session.RPCError{Code: 400, Message: "AMOUNT_INVALID"}
	default:
		return &session.RPCError{Code: 500, Message: "STARGIFT_ERROR"}
	}
}

func premiumStarsForMonths(months int32) int64 {
	switch months {
	case 12:
		return 2500
	case 6:
		return 1500
	case 3:
		return 1000
	default:
		if months > 0 {
			return int64(months) * 250
		}
		return 1000
	}
}

func fiatMinorUnitsExp(currency string) int {
	switch strings.ToUpper(strings.TrimSpace(currency)) {
	case "JPY", "KRW", "VND", "CLP", "ISK", "PYG", "RWF", "UGX", "VUV", "XAF", "XOF", "XPF":
		return 0
	case "BHD", "IQD", "JOD", "KWD", "LYD", "OMR", "TND":
		return 3
	default:
		return 2
	}
}

func fiatToNanoGrams(currency string, amountMinor int64) int64 {
	if amountMinor <= 0 {
		return 0
	}
	cur := strings.ToUpper(strings.TrimSpace(currency))
	rate := fiatCurrencyRates[cur]
	if rate <= 0 {
		rate = 1.0
	}
	usd := (float64(amountMinor) / math.Pow10(fiatMinorUnitsExp(cur))) / rate
	nanos := int64(math.Round((usd / GramUSDRate) * 1e9))
	if nanos < 1_000_000 {
		nanos = 1_000_000
	}
	return nanos
}

func resolvePremiumSlug(slug string) (months int32, label string, amount int64, ok bool) {
	switch strings.ToLower(strings.TrimSpace(slug)) {
	case "premium_1m", "1m":
		return 1, "Telegram Premium (1 mo)", 499, true
	case "premium_6m", "6m":
		return 6, "Telegram Premium (6 mo)", 2199, true
	case "premium_12m", "premium", "12m":
		return 12, "Telegram Premium (12 mo)", 3599, true
	default:
		return 0, "", 0, false
	}
}

func resolveStarsSlug(slug string) (stars int64, label string, amount int64, ok bool) {
	s := strings.ToLower(strings.TrimSpace(slug))
	switch s {
	case "stars_100":
		return 100, "100 Telegram Stars", 199, true
	case "stars_250":
		return 250, "250 Telegram Stars", 499, true
	case "stars_500":
		return 500, "500 Telegram Stars", 999, true
	case "stars_1000":
		return 1000, "1000 Telegram Stars", 1999, true
	case "stars_2500":
		return 2500, "2500 Telegram Stars", 4999, true
	}
	if strings.HasPrefix(s, "stars_") {
		if n, err := strconv.ParseInt(strings.TrimPrefix(s, "stars_"), 10, 64); err == nil && n > 0 {
			return n, fmt.Sprintf("%d Telegram Stars", n), n * 2, true
		}
	}
	return 0, "", 0, false
}

type invoiceSpec struct {
	label      string
	amount     int64
	currency   string
	formKind   string
	months     int32
	stars      int64
	botID      int64
	giftUsers  []int64
	giftTarget int64
	giftMsg    tl.TextWithEntitiesClass
	isLegacy50 bool
}

func (r *Router) resolveInvoiceSpec(ctx context.Context, sc *session.SessionContext, uid int64, invoice tl.InputInvoiceClass) (*invoiceSpec, error) {
	spec := &invoiceSpec{currency: "XTR", formKind: "stars"}
	switch inv := invoice.(type) {
	case *tl.InputInvoiceStarGift:
		g, gerr := r.store.GetStarGiftByID(ctx, inv.GiftId)
		if gerr != nil {
			return nil, gerr
		}
		total := g.Stars
		if inv.IncludeUpgrade {
			total += starGiftUpgradeCost
		}
		spec.label, spec.amount, spec.formKind = g.Title, total, "gift"
		return spec, nil

	case *tl.InputInvoiceStarGiftUpgrade:
		spec.label, spec.amount, spec.formKind = "Upgrade Star Gift", starGiftUpgradeCost, "gift"
		return spec, nil

	case *tl.InputInvoiceStarGiftResale:
		ug, gerr := r.store.GetUniqueStarGiftBySlug(ctx, inv.Slug)
		if gerr != nil {
			return nil, gerr
		}
		if !ug.Listed || ug.ResellStars <= 0 {
			return nil, store.ErrGiftNotFound
		}
		spec.label, spec.amount, spec.formKind = ug.GiftTitle, ug.ResellStars, "gift"
		return spec, nil

	case *tl.InputInvoicePremiumGiftStars:
		targetID, _ := resolveInputUserID(sc, inv.UserId)
		if targetID == 0 {
			targetID = uid
		}
		spec.label = fmt.Sprintf("Telegram Premium (%d mo)", inv.Months)
		spec.amount = premiumStarsForMonths(inv.Months)
		spec.months = inv.Months
		spec.giftTarget = targetID
		spec.giftMsg = inv.Message
		return spec, nil

	case *tl.InputInvoicePremiumGiftCode:
		months := int32(3)
		cur := "USD"
		amt := int64(1199)
		if opt, ok := inv.Option.(*tl.PremiumGiftCodeOption); ok && opt != nil {
			if opt.Months > 0 {
				months = opt.Months
			}
			if opt.Currency != "" {
				cur = opt.Currency
			}
			if opt.Amount > 0 {
				amt = opt.Amount
			}
		}
		var targetIDs []int64
		var msg tl.TextWithEntitiesClass
		if p, ok := inv.Purpose.(*tl.InputStorePaymentPremiumGiftCode); ok && p != nil {
			if p.Currency != "" {
				cur = p.Currency
			}
			if p.Amount > 0 {
				amt = p.Amount
			}
			msg = p.Message
			for _, iu := range p.Users {
				if tid, _ := resolveInputUserID(sc, iu); tid != 0 {
					targetIDs = append(targetIDs, tid)
				}
			}
		}
		kind := "card"
		if strings.EqualFold(cur, "XTR") {
			cur = "XTR"
			kind = "stars"
		}
		spec.label = fmt.Sprintf("Telegram Premium (%d mo)", months)
		spec.amount, spec.currency, spec.formKind = amt, cur, kind
		spec.months, spec.giftUsers, spec.giftMsg = months, targetIDs, msg
		return spec, nil

	case *tl.InputInvoiceSlug:
		slug := strings.TrimPrefix(strings.TrimSpace(inv.Slug), "$")
		if months, lbl, amt, ok := resolvePremiumSlug(slug); ok {
			spec.label, spec.amount, spec.currency, spec.formKind, spec.months = lbl, amt, "USD", "card", months
			return spec, nil
		}
		if stars, lbl, amt, ok := resolveStarsSlug(slug); ok {
			spec.label, spec.amount, spec.currency, spec.formKind, spec.stars = lbl, amt, "USD", "card", stars
			return spec, nil
		}
		if row, rerr := r.store.GetExportedInvoice(ctx, slug); rerr == nil && row != nil && len(row.PayloadJSON) > 0 {
			var parsed struct {
				Title      string `json:"Title"`
				StartParam string `json:"StartParam"`
				Invoice    struct {
					Currency string `json:"Currency"`
					Prices   []struct {
						Amount int64 `json:"Amount"`
					} `json:"Prices"`
				} `json:"Invoice"`
			}
			if json.Unmarshal(row.PayloadJSON, &parsed) == nil && parsed.Title != "" {
				var sum int64
				for _, pr := range parsed.Invoice.Prices {
					sum += pr.Amount
				}
				cur := parsed.Invoice.Currency
				if cur == "" {
					cur = "USD"
				}
				kind := "card"
				if strings.EqualFold(cur, "XTR") {
					cur = "XTR"
					kind = "stars"
				}
				if months, _, _, ok := resolvePremiumSlug(parsed.StartParam); ok {
					spec.months = months
				}
				if stars, _, _, ok := resolveStarsSlug(parsed.StartParam); ok {
					spec.stars = stars
				}
				spec.label, spec.amount, spec.currency, spec.formKind, spec.botID = parsed.Title, sum, cur, kind, row.UserID
				return spec, nil
			}
		}
		spec.label, spec.amount, spec.currency, spec.formKind, spec.isLegacy50 = "Stars Payment", 50, "XTR", "stars", true
		return spec, nil

	case *tl.InputInvoiceMessage:
		if msgs, merr := r.store.GetMessagesByIDs(ctx, uid, []int32{inv.MsgId}); merr == nil && len(msgs) > 0 && msgs[0].MediaType == "invoice" {
			var meta storedMediaMeta
			if json.Unmarshal(msgs[0].MediaJSON, &meta) == nil && meta.InvoiceTitle != "" {
				cur := meta.InvoiceCurrency
				if cur == "" {
					cur = "USD"
				}
				kind := "card"
				if strings.EqualFold(cur, "XTR") {
					cur = "XTR"
					kind = "stars"
				}
				months := meta.InvoiceMonths
				if months == 0 {
					if m2, _, _, ok := resolvePremiumSlug(meta.InvoiceStartParam); ok {
						months = m2
					}
				}
				var stars int64
				if s2, _, _, ok := resolveStarsSlug(meta.InvoiceStartParam); ok {
					stars = s2
				}
				spec.label, spec.amount, spec.currency, spec.formKind = meta.InvoiceTitle, meta.InvoiceAmount, cur, kind
				spec.months, spec.stars, spec.botID = months, stars, msgs[0].FromID
				return spec, nil
			}
		}
		spec.label, spec.amount, spec.currency, spec.formKind, spec.isLegacy50 = "Stars Payment", 50, "XTR", "stars", true
		return spec, nil

	case *tl.InputInvoiceStars:
		switch p := inv.Purpose.(type) {
		case *tl.InputStorePaymentStarsTopup:
			if p.Currency != "" && !strings.EqualFold(p.Currency, "XTR") && p.Amount > 0 {
				spec.label = fmt.Sprintf("%d Telegram Stars", p.Stars)
				spec.amount, spec.currency, spec.formKind, spec.stars = p.Amount, p.Currency, "card", p.Stars
				return spec, nil
			}
			spec.label, spec.amount, spec.currency, spec.formKind, spec.stars = "Stars Topup", p.Stars, "XTR", "stars", p.Stars
			return spec, nil
		case *tl.InputStorePaymentStarsGift:
			targetID, _ := resolveInputUserID(sc, p.UserId)
			if targetID == 0 {
				targetID = uid
			}
			spec.label, spec.amount, spec.currency, spec.formKind, spec.stars, spec.giftTarget = "Stars Gift", p.Stars, "XTR", "stars", p.Stars, targetID
			return spec, nil
		case *tl.InputStorePaymentPremiumSubscription:
			spec.label, spec.amount, spec.currency, spec.formKind, spec.months = "Telegram Premium (12 mo)", 3599, "USD", "card", 12
			return spec, nil
		case *tl.InputStorePaymentGiftPremium:
			targetID, _ := resolveInputUserID(sc, p.UserId)
			if targetID == 0 {
				targetID = uid
			}
			cur := p.Currency
			if cur == "" {
				cur = "USD"
			}
			amt := p.Amount
			if amt <= 0 {
				amt = 3599
			}
			kind := "card"
			if strings.EqualFold(cur, "XTR") {
				cur = "XTR"
				kind = "stars"
			}
			spec.label, spec.amount, spec.currency, spec.formKind, spec.months, spec.giftTarget = "Telegram Premium Gift (12 mo)", amt, cur, kind, 12, targetID
			return spec, nil
		case *tl.InputStorePaymentPremiumGiftCode:
			cur := p.Currency
			if cur == "" {
				cur = "USD"
			}
			amt := p.Amount
			if amt <= 0 {
				amt = 1199
			}
			kind := "card"
			if strings.EqualFold(cur, "XTR") {
				cur = "XTR"
				kind = "stars"
			}
			var targetIDs []int64
			for _, iu := range p.Users {
				if tid, _ := resolveInputUserID(sc, iu); tid != 0 {
					targetIDs = append(targetIDs, tid)
				}
			}
			spec.label, spec.amount, spec.currency, spec.formKind = "Telegram Premium (3 mo)", amt, cur, kind
			spec.months, spec.giftUsers, spec.giftMsg = 3, targetIDs, p.Message
			return spec, nil
		}
		spec.label, spec.amount, spec.currency, spec.formKind, spec.isLegacy50 = "Stars Payment", 50, "XTR", "stars", true
		return spec, nil

	default:
		spec.label, spec.amount, spec.currency, spec.formKind, spec.isLegacy50 = "Stars Payment", 50, "XTR", "stars", true
		return spec, nil
	}
}

func (r *Router) paymentsGetPaymentForm(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in, _ := req.(*tl.PaymentsGetPaymentFormRequest)
	var inv tl.InputInvoiceClass
	if in != nil {
		inv = in.Invoice
	}
	spec, ierr := r.resolveInvoiceSpec(ctx, sc, uid, inv)
	if ierr != nil {
		return nil, starGiftErrToRPC(ierr)
	}
	formID := mediaRandomSeq.Add(1)
	if spec.formKind == "gift" {
		return &tl.PaymentsPaymentFormStarGift{
			FormId:  formID,
			Invoice: defaultInvoiceXTR(spec.label, spec.amount),
		}, nil
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	if spec.formKind == "card" {
		var providerUser *store.UserRow
		if spec.botID != 0 {
			providerUser, _ = r.store.GetUserByID(ctx, spec.botID)
		}
		if providerUser == nil {
			providerUser, _ = r.store.GetUserByUsername(ctx, "PremiumBot")
		}
		if providerUser == nil {
			providerUser, _ = r.store.GetUserByID(ctx, 777000)
		}
		if providerUser == nil {
			providerUser = u
		}
		providerID := uid
		if providerUser != nil {
			providerID = providerUser.ID
		}
		var users []tl.UserClass
		if providerUser != nil {
			users = append(users, r.userToTL(ctx, providerUser, uid))
		}
		if u != nil && (providerUser == nil || u.ID != providerUser.ID) {
			users = append(users, r.userToTL(ctx, u, uid))
		}
		_, _ = r.store.EnsureWallet(ctx, uid)
		nanoCost := fiatToNanoGrams(spec.currency, spec.amount)
		gramStr := fmt.Sprintf("%.2f GRAM", float64(nanoCost)/1e9)
		creds := []tl.PaymentSavedCredentialsClass{
			&tl.PaymentSavedCredentialsCard{
				Id:    "gram_wallet",
				Title: fmt.Sprintf("GRAM Wallet (%s)", gramStr),
			},
		}
		payURL := fmt.Sprintf("%s/pay?amount=%d&currency=%s&gram=%s&title=%s",
			r.httpBaseURL(), spec.amount, url.QueryEscape(spec.currency), url.QueryEscape(gramStr), url.QueryEscape(spec.label))
		return &tl.PaymentsPaymentForm{
			CanSaveCredentials: true,
			FormId:             formID,
			BotId:              providerID,
			Title:              spec.label,
			Description:        fmt.Sprintf("Equivalent %s deducted from your GRAM wallet balance", gramStr),
			Invoice: &tl.Invoice{
				Test:     false,
				Currency: spec.currency,
				Prices:   []tl.LabeledPriceClass{&tl.LabeledPrice{Label: spec.label, Amount: spec.amount}},
			},
			ProviderId:       providerID,
			Url:              payURL,
			SavedCredentials: &creds,
			Users:            users,
		}, nil
	}
	return &tl.PaymentsPaymentFormStars{
		FormId:      formID,
		BotId:       uid,
		Title:       spec.label,
		Description: "Self-hosted Stars ledger payment",
		Invoice:     defaultInvoiceXTR(spec.label, spec.amount),
		Users:       []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) paymentsGetPaymentReceipt(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	amount := int64(50)
	txID := "stx_receipt"
	title := "MargeleT Purchase"
	desc := "Self-hosted ledger payment"
	dt := int32(time.Now().Unix())
	if txs, terr := r.store.ListStarsTransactions(ctx, uid, 1); terr == nil && len(txs) > 0 {
		latest := txs[0]
		if latest.Amount < 0 {
			amount = -latest.Amount
		} else if latest.Amount > 0 {
			amount = latest.Amount
		}
		txID = latest.ID
		if latest.Title != "" {
			title = latest.Title
		}
		if latest.Description != "" {
			desc = latest.Description
		}
		dt = int32(latest.Date.Unix())
	}
	return &tl.PaymentsPaymentReceiptStars{
		Date:          dt,
		BotId:         uid,
		Title:         title,
		Description:   desc,
		Invoice:       defaultInvoiceXTR(title, amount),
		Currency:      "XTR",
		TotalAmount:   amount,
		TransactionId: txID,
		Users:         []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) paymentsValidateRequestedInfo(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsValidateRequestedInfoRequest)
	if in.Save && in.Info != nil {
		if raw, merr := tl.Marshal(in.Info); merr == nil {
			_ = r.store.SetKV(ctx, uid, "payments", "saved_info", map[string]string{
				"tl": base64.StdEncoding.EncodeToString(raw),
			})
		}
	}
	return &tl.PaymentsValidatedRequestedInfo{
		Id: tl.Ptr("info_" + randomHex(6)),
	}, nil
}

func (r *Router) starsBalanceUpdate(ctx context.Context, uid int64) tl.UpdateClass {
	bal, nanos, _ := r.store.EnsureStarsAccount(ctx, uid)
	return &tl.UpdateStarsBalance{Balance: &tl.StarsAmount{Amount: bal, Nanos: nanos}}
}

func (r *Router) settleFiatWithGram(ctx context.Context, sc *session.SessionContext, uid int64, label, currency string, amountMinor int64) ([]tl.UpdateClass, error) {
	if amountMinor <= 0 || strings.EqualFold(currency, "XTR") || currency == "" {
		return nil, nil
	}
	costNano := fiatToNanoGrams(currency, amountMinor)
	if _, err := r.store.SpendWalletFunds(ctx, uid, costNano, fmt.Sprintf("%s (%d %s)", label, amountMinor, currency)); err != nil {
		return nil, walletErrToRPC(err)
	}
	w, _ := r.store.EnsureWallet(ctx, uid)
	upd := &tl.UpdateWalletState{State: walletRowToStateTL(w)}
	if r.bus != nil {
		var excl int64
		if sc != nil {
			excl = sc.AuthKeyID
		}
		r.bus.PublishToUser(uid, excl, &tl.Updates{
			Updates: []tl.UpdateClass{upd},
			Date:    int32(time.Now().Unix()),
		})
	}
	return []tl.UpdateClass{upd}, nil
}

func (r *Router) activatePremiumForUser(ctx context.Context, sc *session.SessionContext, buyerID, targetID int64, months int32, currency string, amount int64, msg tl.TextWithEntitiesClass, randID int64) ([]tl.UpdateClass, []tl.UserClass) {
	_ = r.store.SetUserPremium(ctx, targetID, true)
	_, _ = r.store.CreatePremiumGiftCode(ctx, buyerID, targetID, months)
	var upds []tl.UpdateClass
	var users []tl.UserClass

	fromID := buyerID
	if targetID == buyerID {
		if bot, err := r.store.GetUserByUsername(ctx, "PremiumBot"); err == nil && bot != nil {
			fromID = bot.ID
		} else {
			fromID = 777000
		}
	}
	act := &tl.MessageActionGiftPremium{
		Currency: currency,
		Amount:   amount,
		Days:     months * 30,
		Message:  msg,
	}
	svcUpds, svcUsers := r.deliverServiceAction(ctx, sc, fromID, targetID, randID, act)
	upds = append(upds, svcUpds...)
	users = append(users, svcUsers...)

	userUpd := &tl.UpdateUser{UserId: targetID}
	upds = append(upds, userUpd)
	if tu, _ := r.store.GetUserByID(ctx, targetID); tu != nil {
		users = append(users, r.userToTL(ctx, tu, buyerID))
		if r.bus != nil {
			r.bus.PublishToUser(targetID, 0, &tl.Updates{
				Updates: []tl.UpdateClass{userUpd},
				Users:   []tl.UserClass{r.userToTL(ctx, tu, targetID)},
				Date:    int32(time.Now().Unix()),
			})
		}
	}
	return upds, users
}

func (r *Router) processPaymentInvoice(ctx context.Context, sc *session.SessionContext, uid int64, invoice tl.InputInvoiceClass) (*tl.Updates, error) {
	now := int32(time.Now().Unix())
	randID := time.Now().UnixNano()
	switch inv := invoice.(type) {
	case *tl.InputInvoiceStarGift:
		_, toUID, err := resolveInputPeer(sc, inv.Peer)
		if err != nil || toUID == 0 {
			toUID = uid
		}
		msg := ""
		if tw, ok := inv.Message.(*tl.TextWithEntities); ok {
			msg = tw.Text
		}
		ug, gerr := r.store.SendStarGift(ctx, uid, toUID, inv.GiftId, msg, inv.HideName)
		if gerr != nil {
			return nil, starGiftErrToRPC(gerr)
		}
		if inv.IncludeUpgrade {
			if _, uerr := r.store.UpgradeUserStarGift(ctx, toUID, ug.ID, starGiftUpgradeCost); uerr != nil && !errors.Is(uerr, store.ErrInsufficientFunds) {
				// Best effort prepaid upgrade if requested
			}
		}
		giftTL := &tl.StarGift{
			Id:           ug.GiftID,
			Sticker:      r.starGiftStickerDoc(ug.StickerDocID, ug.GiftID, now),
			Stars:        ug.GiftStars,
			ConvertStars: ug.GiftStars / 2,
			UpgradeStars: tl.Ptr(starGiftUpgradeCost),
			Title:        tl.Ptr(ug.GiftTitle),
		}
		act := &tl.MessageActionStarGift{
			NameHidden:   inv.HideName,
			CanUpgrade:   true,
			Gift:         giftTL,
			Message:      inv.Message,
			ConvertStars: tl.Ptr(ug.GiftStars / 2),
			UpgradeStars: tl.Ptr(starGiftUpgradeCost),
			FromId:       &tl.PeerUser{UserId: uid},
			SavedId:      tl.Ptr(ug.ID),
			GiftNum:      tl.Ptr(ug.Num),
		}
		svcUpds, users := r.deliverServiceAction(ctx, sc, uid, toUID, randID, act)
		upds := make([]tl.UpdateClass, 0, 2+len(svcUpds))
		upds = append(upds, &tl.UpdateMessageID{Id: int32(ug.ID)})
		upds = append(upds, svcUpds...)
		upds = append(upds, r.starsBalanceUpdate(ctx, uid))
		return &tl.Updates{
			Updates: upds,
			Users:   users,
			Date:    now,
		}, nil

	case *tl.InputInvoiceStarGiftUpgrade:
		gid := resolveSavedGiftID(inv.Stargift)
		if gid <= 0 {
			return nil, &session.RPCError{Code: 400, Message: "STARGIFT_INVALID"}
		}
		if _, err := r.store.UpgradeUserStarGift(ctx, uid, gid, starGiftUpgradeCost); err != nil {
			return nil, starGiftErrToRPC(err)
		}
		return &tl.Updates{
			Updates: []tl.UpdateClass{r.starsBalanceUpdate(ctx, uid)},
			Date:    now,
		}, nil

	case *tl.InputInvoiceStarGiftResale:
		_, toUID, err := resolveInputPeer(sc, inv.ToId)
		if err != nil || toUID == 0 {
			toUID = uid
		}
		ug, rerr := r.store.BuyResaleStarGift(ctx, uid, toUID, inv.Slug)
		if rerr != nil {
			return nil, starGiftErrToRPC(rerr)
		}
		return &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateMessageID{Id: int32(ug.ID)},
				r.starsBalanceUpdate(ctx, uid),
			},
			Date: now,
		}, nil

	case *tl.InputInvoicePremiumGiftStars:
		targetID, _ := resolveInputUserID(sc, inv.UserId)
		if targetID == 0 {
			targetID = uid
		}
		cost := premiumStarsForMonths(inv.Months)
		if _, _, err := r.store.AddStarsTransaction(ctx, uid, store.PeerTypeUser, targetID, -cost, fmt.Sprintf("Premium Gift (%d mo)", inv.Months), "Telegram Premium Gift"); err != nil {
			return nil, starGiftErrToRPC(err)
		}
		allUpds, allUsers := r.activatePremiumForUser(ctx, sc, uid, targetID, inv.Months, "XTR", cost, inv.Message, randID)
		allUpds = append(allUpds, r.starsBalanceUpdate(ctx, uid))
		return &tl.Updates{Updates: allUpds, Users: allUsers, Date: now}, nil
	}

	spec, serr := r.resolveInvoiceSpec(ctx, sc, uid, invoice)
	if serr != nil {
		return nil, starGiftErrToRPC(serr)
	}
	if spec.isLegacy50 {
		if _, _, err := r.store.AddStarsTransaction(ctx, uid, store.PeerTypeUser, uid, -50, "Stars Payment", "Paid via local Stars ledger"); err != nil {
			return nil, starGiftErrToRPC(err)
		}
		return &tl.Updates{Updates: []tl.UpdateClass{r.starsBalanceUpdate(ctx, uid)}, Date: now}, nil
	}

	var allUpds []tl.UpdateClass
	var allUsers []tl.UserClass

	if strings.EqualFold(spec.currency, "XTR") {
		if spec.giftTarget != 0 && spec.stars > 0 {
			// InputStorePaymentStarsGift
			if _, _, err := r.store.AddStarsTransaction(ctx, uid, store.PeerTypeUser, spec.giftTarget, -spec.stars, "Sent Stars Gift", "Stars Gift"); err != nil {
				return nil, starGiftErrToRPC(err)
			}
			if spec.giftTarget != uid {
				_, _, _ = r.store.AddStarsTransaction(ctx, spec.giftTarget, store.PeerTypeUser, uid, spec.stars, "Received Stars Gift", "Stars Gift")
			}
			return &tl.Updates{Updates: []tl.UpdateClass{r.starsBalanceUpdate(ctx, uid)}, Date: now}, nil
		}
		if spec.stars > 0 && spec.months == 0 && len(spec.giftUsers) == 0 && spec.giftTarget == 0 {
			// InputStorePaymentStarsTopup (XTR)
			if _, _, err := r.store.AddStarsTransaction(ctx, uid, store.PeerTypeUser, uid, spec.stars, "Stars Topup", "Topup"); err != nil {
				return nil, starGiftErrToRPC(err)
			}
			return &tl.Updates{Updates: []tl.UpdateClass{r.starsBalanceUpdate(ctx, uid)}, Date: now}, nil
		}
		if spec.amount > 0 {
			peerTarget := uid
			if len(spec.giftUsers) > 0 {
				peerTarget = spec.giftUsers[0]
			} else if spec.giftTarget != 0 {
				peerTarget = spec.giftTarget
			}
			if _, _, err := r.store.AddStarsTransaction(ctx, uid, store.PeerTypeUser, peerTarget, -spec.amount, spec.label, "Paid via Stars ledger"); err != nil {
				return nil, starGiftErrToRPC(err)
			}
			allUpds = append(allUpds, r.starsBalanceUpdate(ctx, uid))
		}
	} else {
		gramUpds, gerr := r.settleFiatWithGram(ctx, sc, uid, spec.label, spec.currency, spec.amount)
		if gerr != nil {
			return nil, gerr
		}
		allUpds = append(allUpds, gramUpds...)
	}

	if spec.stars > 0 {
		if _, _, err := r.store.AddStarsTransaction(ctx, uid, store.PeerTypeUser, uid, spec.stars, "Stars Purchase via GRAM", spec.label); err != nil {
			return nil, starGiftErrToRPC(err)
		}
		allUpds = append(allUpds, r.starsBalanceUpdate(ctx, uid))
	}

	if spec.months > 0 || len(spec.giftUsers) > 0 || spec.giftTarget != 0 {
		months := spec.months
		if months <= 0 {
			months = 12
		}
		targets := spec.giftUsers
		if len(targets) == 0 {
			t := spec.giftTarget
			if t == 0 {
				t = uid
			}
			targets = []int64{t}
		}
		for i, tid := range targets {
			u1, us1 := r.activatePremiumForUser(ctx, sc, uid, tid, months, spec.currency, spec.amount, spec.giftMsg, randID+int64(i))
			allUpds = append(allUpds, u1...)
			allUsers = append(allUsers, us1...)
		}
	}

	if len(allUpds) == 0 {
		allUpds = []tl.UpdateClass{}
	}
	return &tl.Updates{Updates: allUpds, Users: allUsers, Date: now}, nil
}

func (r *Router) paymentsAssignStoreTransaction(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	var purpose tl.InputStorePaymentPurposeClass
	switch in := req.(type) {
	case *tl.PaymentsAssignAppStoreTransactionRequest:
		purpose = in.Purpose
	case *tl.PaymentsAssignPlayMarketTransactionRequest:
		purpose = in.Purpose
	}
	if purpose == nil {
		return &tl.Updates{Date: int32(time.Now().Unix())}, nil
	}
	return r.processPaymentInvoice(ctx, sc, uid, &tl.InputInvoiceStars{Purpose: purpose})
}

func (r *Router) paymentsSendPaymentForm(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsSendPaymentFormRequest)
	upds, perr := r.processPaymentInvoice(ctx, sc, uid, in.Invoice)
	if perr != nil {
		return nil, perr
	}
	return &tl.PaymentsPaymentResult{Updates: upds}, nil
}

func (r *Router) paymentsClearSavedInfo(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsClearSavedInfoRequest)
	if in.Info || in.Credentials {
		_ = r.store.DeleteKV(ctx, uid, "payments", "saved_info")
	}
	return tl.FromBool(true), nil
}

func (r *Router) paymentsGetSavedInfo(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	var saved struct {
		TL string `json:"tl"`
	}
	out := &tl.PaymentsSavedInfo{}
	if ok, _ := r.store.GetKV(ctx, uid, "payments", "saved_info", &saved); ok && saved.TL != "" {
		if raw, derr := base64.StdEncoding.DecodeString(saved.TL); derr == nil {
			if obj, oerr := tl.DecodeObject(tl.NewBufferFromBytes(raw)); oerr == nil {
				if info, ok := obj.(tl.PaymentRequestedInfoClass); ok {
					out.HasSavedCredentials = true
					out.SavedInfo = info
				}
			}
		}
	}
	return out, nil
}

func (r *Router) paymentsGetBankCardData(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsBankCardData{Title: "Local Card"}, nil
}

func (r *Router) paymentsExportInvoice(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsExportInvoiceRequest)
	slug := "inv_" + randomHex(8)
	urlStr := "https://t.me/$" + slug
	_ = r.store.SaveExportedInvoice(ctx, slug, uid, in.InvoiceMedia, urlStr)
	return &tl.PaymentsExportedInvoice{Url: urlStr}, nil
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

func (r *Router) paymentsCheckGiftCode(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsCheckGiftCodeRequest)
	row, gerr := r.store.CheckPremiumGiftCode(ctx, in.Slug)
	if gerr != nil {
		return nil, &session.RPCError{Code: 400, Message: "GIFT_SLUG_INVALID"}
	}
	var usedDate *int32
	if row.UsedDate != nil {
		ud := int32(row.UsedDate.Unix())
		usedDate = &ud
	}
	var toID *int64
	if row.ToUserID != 0 {
		t := row.ToUserID
		toID = &t
	}
	var fromPeer tl.PeerClass
	var users []tl.UserClass
	if row.FromUserID != 0 {
		fromPeer = &tl.PeerUser{UserId: row.FromUserID}
		if u, _ := r.store.GetUserByID(ctx, row.FromUserID); u != nil {
			users = append(users, r.userToTL(ctx, u, uid))
		}
	}
	return &tl.PaymentsCheckedGiftCode{
		FromId:   fromPeer,
		ToId:     toID,
		Date:     int32(row.CreatedAt.Unix()),
		Days:     row.Months * 30,
		UsedDate: usedDate,
		Users:    users,
	}, nil
}

func (r *Router) paymentsApplyGiftCode(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsApplyGiftCodeRequest)
	if _, aerr := r.store.ApplyPremiumGiftCode(ctx, uid, in.Slug); aerr != nil {
		if errors.Is(aerr, store.ErrGiftCodeUsed) {
			return nil, &session.RPCError{Code: 400, Message: "GIFT_SLUG_EXPIRED"}
		}
		return nil, &session.RPCError{Code: 400, Message: "GIFT_SLUG_INVALID"}
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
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
			&tl.StarsTopupOption{Stars: 250, Currency: "USD", Amount: 499},
			&tl.StarsTopupOption{Stars: 500, Currency: "USD", Amount: 999},
			&tl.StarsTopupOption{Stars: 1000, Currency: "USD", Amount: 1999},
			&tl.StarsTopupOption{Stars: 2500, Currency: "USD", Amount: 4999},
		},
	}, nil
}

func (r *Router) buildStarsTransactionsList(ctx context.Context, viewerUID, accountUID int64, filterIDs map[string]bool, inbound, outbound, onlyDirectionFilter bool, limit int) ([]tl.StarsTransactionClass, []tl.UserClass) {
	rows, _ := r.store.ListStarsTransactions(ctx, accountUID, limit)
	txs := make([]tl.StarsTransactionClass, 0, len(rows))
	var users []tl.UserClass
	seenUsers := make(map[int64]bool)
	if u, _ := r.store.GetUserByID(ctx, accountUID); u != nil {
		seenUsers[accountUID] = true
		users = append(users, r.userToTL(ctx, u, viewerUID))
	}
	for _, row := range rows {
		if len(filterIDs) > 0 && !filterIDs[row.ID] {
			continue
		}
		if onlyDirectionFilter {
			isIn := row.Amount >= 0
			if isIn && !inbound {
				continue
			}
			if !isIn && !outbound {
				continue
			}
		}
		if row.PeerType == store.PeerTypeUser && row.PeerID != 0 && !seenUsers[row.PeerID] {
			seenUsers[row.PeerID] = true
			if pu, _ := r.store.GetUserByID(ctx, row.PeerID); pu != nil {
				users = append(users, r.userToTL(ctx, pu, viewerUID))
			}
		}
		var titlePtr, descPtr *string
		if row.Title != "" {
			titlePtr = tl.Ptr(row.Title)
		}
		if row.Description != "" {
			descPtr = tl.Ptr(row.Description)
		}
		isGift := strings.Contains(strings.ToLower(row.Title), "gift")
		txs = append(txs, &tl.StarsTransaction{
			Gift:        isGift,
			Id:          row.ID,
			Amount:      &tl.StarsAmount{Amount: row.Amount},
			Date:        int32(row.Date.Unix()),
			Peer:        &tl.StarsTransactionPeer{Peer: peerToTL(row.PeerType, row.PeerID)},
			Title:       titlePtr,
			Description: descPtr,
		})
	}
	return txs, users
}

func (r *Router) paymentsGetStarsStatus(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	bal, nanos, _ := r.store.EnsureStarsAccount(ctx, uid)
	txs, users := r.buildStarsTransactionsList(ctx, uid, uid, nil, true, true, false, 20)
	return &tl.PaymentsStarsStatus{
		Balance: &tl.StarsAmount{Amount: bal, Nanos: nanos},
		History: &txs,
		Users:   users,
	}, nil
}

func (r *Router) paymentsGetStarsTransactions(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsGetStarsTransactionsRequest)
	limit := int(in.Limit)
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	bal, nanos, _ := r.store.EnsureStarsAccount(ctx, uid)
	filterDir := in.Inbound || in.Outbound
	txs, users := r.buildStarsTransactionsList(ctx, uid, uid, nil, in.Inbound, in.Outbound, filterDir, limit)
	return &tl.PaymentsStarsStatus{
		Balance: &tl.StarsAmount{Amount: bal, Nanos: nanos},
		History: &txs,
		Users:   users,
	}, nil
}

func (r *Router) paymentsGetStarsTransactionsByID(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsGetStarsTransactionsByIDRequest)
	idSet := make(map[string]bool, len(in.Id))
	for _, it := range in.Id {
		if st, ok := it.(*tl.InputStarsTransaction); ok && st.Id != "" {
			idSet[st.Id] = true
		}
	}
	bal, nanos, _ := r.store.EnsureStarsAccount(ctx, uid)
	txs, users := r.buildStarsTransactionsList(ctx, uid, uid, idSet, true, true, false, 100)
	return &tl.PaymentsStarsStatus{
		Balance: &tl.StarsAmount{Amount: bal, Nanos: nanos},
		History: &txs,
		Users:   users,
	}, nil
}

func (r *Router) paymentsGetStarsSubscriptions(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	bal, nanos, _ := r.store.EnsureStarsAccount(ctx, uid)
	u, _ := r.store.GetUserByID(ctx, uid)
	subs := []tl.StarsSubscriptionClass{}
	return &tl.PaymentsStarsStatus{
		Balance:       &tl.StarsAmount{Amount: bal, Nanos: nanos},
		Subscriptions: &subs,
		Users:         []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) paymentsSendStarsForm(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsSendStarsFormRequest)
	upds, perr := r.processPaymentInvoice(ctx, sc, uid, in.Invoice)
	if perr != nil {
		return nil, perr
	}
	return &tl.PaymentsPaymentResult{Updates: upds}, nil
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
			&tl.StarsGiftOption{Stars: 250, Currency: "USD", Amount: 499},
			&tl.StarsGiftOption{Stars: 500, Currency: "USD", Amount: 999},
			&tl.StarsGiftOption{Stars: 1000, Currency: "USD", Amount: 1999},
		},
	}, nil
}

func (r *Router) paymentsGetStarsGiveawayOptions(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.StarsGiveawayOptionClass]{}, nil
}

const starGiftsCatalogHash int32 = 3

func (r *Router) paymentsGetStarGifts(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	if in, ok := req.(*tl.PaymentsGetStarGiftsRequest); ok && in.Hash == starGiftsCatalogHash {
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
		gifts = append(gifts, &tl.StarGift{
			Limited:             g.Limited,
			Id:                  g.ID,
			Sticker:             r.starGiftStickerDoc(g.StickerDocID, g.ID, now),
			Stars:               g.Stars,
			AvailabilityRemains: rem,
			AvailabilityTotal:   tot,
			ConvertStars:        g.Stars / 2,
			UpgradeStars:        tl.Ptr(starGiftUpgradeCost),
			Title:               tl.Ptr(g.Title),
		})
	}
	return &tl.PaymentsStarGifts{Hash: starGiftsCatalogHash, Gifts: gifts}, nil
}

func (r *Router) starGiftUniqueToTL(g store.UserStarGiftRow) *tl.StarGiftUnique {
	var resellPtr *[]tl.StarsAmountClass
	if g.ResellStars > 0 {
		ra := []tl.StarsAmountClass{&tl.StarsAmount{Amount: g.ResellStars}}
		resellPtr = &ra
	}
	num := g.Num
	if num <= 0 {
		num = 1
	}
	doc := r.starGiftStickerDoc(g.StickerDocID, g.GiftID, int32(time.Now().Unix()))
	attrs := []tl.StarGiftAttributeClass{
		&tl.StarGiftAttributeModel{
			Name:     "Classic",
			Document: doc,
			Rarity:   &tl.StarGiftAttributeRarity{Permille: 500},
		},
		&tl.StarGiftAttributePattern{
			Name:     "Sparkle",
			Document: doc,
			Rarity:   &tl.StarGiftAttributeRarity{Permille: 500},
		},
		&tl.StarGiftAttributeBackdrop{
			Name:         "Sapphire",
			BackdropId:   1,
			CenterColor:  0x3b82f6,
			EdgeColor:    0x1d4ed8,
			PatternColor: 0x93c5fd,
			TextColor:    0xffffff,
			Rarity:       &tl.StarGiftAttributeRarity{Permille: 500},
		},
	}
	return &tl.StarGiftUnique{
		Id:                 g.ID,
		GiftId:             g.GiftID,
		Title:              g.GiftTitle,
		Slug:               g.Slug,
		Num:                num,
		OwnerId:            &tl.PeerUser{UserId: g.ToUserID},
		OwnerAddress:       tl.Ptr(store.FormatTONAddress(g.ToUserID)),
		Attributes:         attrs,
		GiftAddress:        tl.Ptr(store.FormatTONAddressBounceable(fmt.Sprintf("margelet-gift:%d", g.ID))),
		AvailabilityIssued: num,
		AvailabilityTotal:  1000,
		ResellAmount:       resellPtr,
		ValueAmount:        tl.Ptr(g.GiftStars),
		ValueCurrency:      tl.Ptr("XTR"),
	}
}

func starRefConnToTL(c store.StarRefConnectionRow) *tl.ConnectedBotStarRef {
	var dur *int32
	if c.DurationMonths > 0 {
		v := c.DurationMonths
		dur = &v
	}
	return &tl.ConnectedBotStarRef{
		Revoked:            c.Revoked,
		Url:                c.URL,
		Date:               int32(c.CreatedAt.Unix()),
		BotId:              c.BotID,
		CommissionPermille: c.CommissionPermille,
		DurationMonths:     dur,
		Revenue:            c.Revenue,
	}
}

func (r *Router) starRefConnsResult(ctx context.Context, uid int64, rows []store.StarRefConnectionRow) *tl.PaymentsConnectedStarRefBots {
	conns := make([]tl.ConnectedBotStarRefClass, 0, len(rows))
	users := make([]tl.UserClass, 0, len(rows))
	seen := map[int64]bool{}
	for _, c := range rows {
		conns = append(conns, starRefConnToTL(c))
		if c.BotID != 0 && !seen[c.BotID] {
			seen[c.BotID] = true
			if u, err := r.store.GetUserByID(ctx, c.BotID); err == nil && u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		}
	}
	return &tl.PaymentsConnectedStarRefBots{
		Count:         int32(len(conns)),
		ConnectedBots: conns,
		Users:         users,
	}
}

func (r *Router) paymentsGetConnectedStarRefBots(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsGetConnectedStarRefBotsRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	rows, _ := r.store.ListStarRefConnections(ctx, uid, pt, pid)
	return r.starRefConnsResult(ctx, uid, rows), nil
}

func (r *Router) paymentsGetConnectedStarRefBot(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsGetConnectedStarRefBotRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	botID, _ := resolveInputUserID(sc, in.Bot)
	rows, _ := r.store.ListStarRefConnections(ctx, uid, pt, pid)
	var filtered []store.StarRefConnectionRow
	for _, c := range rows {
		if botID == 0 || c.BotID == botID {
			filtered = append(filtered, c)
		}
	}
	return r.starRefConnsResult(ctx, uid, filtered), nil
}

func (r *Router) paymentsConnectStarRefBot(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsConnectStarRefBotRequest)
	pt, pid, _ := resolveInputPeer(sc, in.Peer)
	botID, _ := resolveInputUserID(sc, in.Bot)
	urlStr := "https://t.me/bot?start=ref_" + randomHex(6)
	row, cerr := r.store.CreateStarRefConnection(ctx, uid, pt, pid, botID, 100, 12, urlStr)
	if cerr != nil || row == nil {
		return r.starRefConnsResult(ctx, uid, nil), nil
	}
	return r.starRefConnsResult(ctx, uid, []store.StarRefConnectionRow{*row}), nil
}

func (r *Router) paymentsEditConnectedStarRefBot(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsEditConnectedStarRefBotRequest)
	row, err := r.store.EditStarRefConnection(ctx, uid, in.Link, in.Revoked)
	if err != nil || row == nil {
		return r.starRefConnsResult(ctx, uid, nil), nil
	}
	return r.starRefConnsResult(ctx, uid, []store.StarRefConnectionRow{*row}), nil
}

func (r *Router) paymentsGetSuggestedStarRefBots(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	bots, _ := r.store.ListPopularBots(ctx, 20)
	programs := make([]tl.StarRefProgramClass, 0, len(bots))
	users := make([]tl.UserClass, 0, len(bots))
	for _, b := range bots {
		programs = append(programs, &tl.StarRefProgram{
			BotId:              b.UserID,
			CommissionPermille: 100,
			DurationMonths:     tl.Ptr(int32(12)),
		})
		if u, err := r.store.GetUserByID(ctx, b.UserID); err == nil && u != nil {
			users = append(users, r.userToTL(ctx, u, uid))
		}
	}
	return &tl.PaymentsSuggestedStarRefBots{
		Count:         int32(len(programs)),
		SuggestedBots: programs,
		Users:         users,
	}, nil
}

func (r *Router) paymentsGetStarGiftUpgradePreview(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftUpgradePreview{
		Prices: []tl.StarGiftUpgradePriceClass{
			&tl.StarGiftUpgradePrice{Date: int32(time.Now().Unix()), UpgradeStars: starGiftUpgradeCost},
		},
	}, nil
}

func (r *Router) paymentsGetUniqueStarGift(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsGetUniqueStarGiftRequest)
	g, gerr := r.store.GetUniqueStarGiftBySlug(ctx, in.Slug)
	if gerr != nil {
		return nil, &session.RPCError{Code: 400, Message: "STARGIFT_SLUG_INVALID"}
	}
	var users []tl.UserClass
	if u, _ := r.store.GetUserByID(ctx, g.ToUserID); u != nil {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.PaymentsUniqueStarGift{
		Gift:  r.starGiftUniqueToTL(*g),
		Users: users,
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
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsSaveStarGiftRequest)
	gid := resolveSavedGiftID(in.Stargift)
	if gid <= 0 {
		return nil, &session.RPCError{Code: 400, Message: "STARGIFT_INVALID"}
	}
	if err := r.store.SaveUserStarGift(ctx, uid, gid, !in.Unsave); err != nil {
		return nil, starGiftErrToRPC(err)
	}
	return tl.FromBool(true), nil
}

func (r *Router) paymentsDisplayStarGift(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsDisplayStarGiftRequest)
	g, gerr := r.store.GetUniqueStarGiftBySlug(ctx, in.Slug)
	if gerr != nil {
		return nil, starGiftErrToRPC(gerr)
	}
	if err := r.store.SaveUserStarGift(ctx, uid, g.ID, true); err != nil {
		return nil, starGiftErrToRPC(err)
	}
	return tl.FromBool(true), nil
}

func (r *Router) paymentsToggleStarGiftsPinnedToTop(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsToggleStarGiftsPinnedToTopRequest)
	for _, sg := range in.Stargift {
		if gid := resolveSavedGiftID(sg); gid > 0 {
			if err := r.store.ToggleStarGiftPinned(ctx, uid, gid, true); err != nil {
				return nil, starGiftErrToRPC(err)
			}
		}
	}
	return tl.FromBool(true), nil
}

func (r *Router) paymentsDeleteStarGift(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsDeleteStarGiftRequest)
	gid := resolveSavedGiftID(in.Stargift)
	if gid <= 0 {
		return nil, &session.RPCError{Code: 400, Message: "STARGIFT_INVALID"}
	}
	if err := r.store.DeleteUserStarGift(ctx, uid, gid); err != nil {
		return nil, starGiftErrToRPC(err)
	}
	return tl.FromBool(true), nil
}

func (r *Router) paymentsConvertStarGift(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsConvertStarGiftRequest)
	gid := resolveSavedGiftID(in.Stargift)
	if gid <= 0 {
		return nil, &session.RPCError{Code: 400, Message: "STARGIFT_INVALID"}
	}
	if _, err := r.store.ConvertUserStarGift(ctx, uid, gid); err != nil {
		return nil, starGiftErrToRPC(err)
	}
	return tl.FromBool(true), nil
}

func (r *Router) paymentsTransferStarGift(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsTransferStarGiftRequest)
	_, toUID, err := resolveInputPeer(sc, in.ToId)
	if err != nil || toUID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "PEER_ID_INVALID"}
	}
	gid := resolveSavedGiftID(in.Stargift)
	if gid <= 0 {
		return nil, &session.RPCError{Code: 400, Message: "STARGIFT_INVALID"}
	}
	if err := r.store.TransferUserStarGift(ctx, uid, gid, toUID); err != nil {
		return nil, starGiftErrToRPC(err)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) paymentsUpgradeStarGift(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsUpgradeStarGiftRequest)
	gid := resolveSavedGiftID(in.Stargift)
	if gid <= 0 {
		return nil, &session.RPCError{Code: 400, Message: "STARGIFT_INVALID"}
	}
	if _, err := r.store.UpgradeUserStarGift(ctx, uid, gid, starGiftUpgradeCost); err != nil {
		return nil, starGiftErrToRPC(err)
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
	gid := resolveSavedGiftID(in.Stargift)
	if gid <= 0 {
		return nil, &session.RPCError{Code: 400, Message: "STARGIFT_INVALID"}
	}
	if err := r.store.SetStarGiftResalePrice(ctx, uid, gid, price); err != nil {
		return nil, starGiftErrToRPC(err)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) paymentsGetSavedStarGifts(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	ownerID := uid
	var rows []store.UserStarGiftRow
	switch gReq := req.(type) {
	case *tl.PaymentsGetSavedStarGiftsRequest:
		if _, pid, perr := resolveInputPeer(sc, gReq.Peer); perr == nil && pid != 0 {
			ownerID = pid
		}
		rows, _ = r.store.ListUserStarGifts(ctx, ownerID)
	case *tl.PaymentsGetSavedStarGiftRequest:
		for _, sg := range gReq.Stargift {
			if gid := resolveSavedGiftID(sg); gid > 0 {
				if row, gerr := r.store.GetUserStarGiftByID(ctx, gid); gerr == nil && row != nil {
					rows = append(rows, *row)
				}
			}
		}
	default:
		rows, _ = r.store.ListUserStarGifts(ctx, ownerID)
	}
	gifts := make([]tl.SavedStarGiftClass, 0, len(rows))
	var users []tl.UserClass
	seenUsers := map[int64]bool{}
	now := int32(time.Now().Unix())
	for _, g := range rows {
		var giftObj tl.StarGiftClass
		if g.Upgraded && g.Slug != "" {
			giftObj = r.starGiftUniqueToTL(g)
		} else {
			giftObj = &tl.StarGift{
				Id:           g.GiftID,
				Sticker:      r.starGiftStickerDoc(g.StickerDocID, g.GiftID, now),
				Stars:        g.GiftStars,
				ConvertStars: g.GiftStars / 2,
				UpgradeStars: tl.Ptr(starGiftUpgradeCost),
				Title:        tl.Ptr(g.GiftTitle),
			}
		}
		var msgObj tl.TextWithEntitiesClass
		if g.Message != "" {
			msgObj = &tl.TextWithEntities{Text: g.Message}
		}
		gifts = append(gifts, &tl.SavedStarGift{
			NameHidden:   g.HideName,
			Unsaved:      !g.Saved,
			CanUpgrade:   !g.Upgraded,
			PinnedToTop:  g.PinnedToTop,
			FromId:       &tl.PeerUser{UserId: g.FromUserID},
			Date:         int32(g.Date.Unix()),
			Gift:         giftObj,
			Message:      msgObj,
			MsgId:        tl.Ptr(int32(g.ID)),
			SavedId:      tl.Ptr(g.ID),
			ConvertStars: tl.Ptr(g.GiftStars / 2),
			UpgradeStars: tl.Ptr(starGiftUpgradeCost),
			GiftNum:      tl.Ptr(g.Num),
		})
		if g.FromUserID != 0 && !seenUsers[g.FromUserID] {
			seenUsers[g.FromUserID] = true
			if u, _ := r.store.GetUserByID(ctx, g.FromUserID); u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		}
		if g.ToUserID != 0 && !seenUsers[g.ToUserID] {
			seenUsers[g.ToUserID] = true
			if u, _ := r.store.GetUserByID(ctx, g.ToUserID); u != nil {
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

func (r *Router) paymentsGetResaleStarGifts(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	var giftID int64
	var sortByPrice, sortByNum bool
	limit := 50
	if in, ok := req.(*tl.PaymentsGetResaleStarGiftsRequest); ok {
		giftID = in.GiftId
		sortByPrice = in.SortByPrice
		sortByNum = in.SortByNum
		if in.Limit > 0 {
			limit = int(in.Limit)
		}
	}
	rows, _ := r.store.ListResaleStarGifts(ctx, giftID, sortByPrice, sortByNum, limit)
	gifts := make([]tl.StarGiftClass, 0, len(rows))
	var users []tl.UserClass
	seenUsers := make(map[int64]bool)
	for _, g := range rows {
		gifts = append(gifts, r.starGiftUniqueToTL(g))
		if g.ToUserID != 0 && !seenUsers[g.ToUserID] {
			seenUsers[g.ToUserID] = true
			if u, _ := r.store.GetUserByID(ctx, g.ToUserID); u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		}
	}
	return &tl.PaymentsResaleStarGifts{
		Count: int32(len(gifts)),
		Gifts: gifts,
		Users: users,
	}, nil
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

func extractSavedGiftIDs(list *[]tl.InputSavedStarGiftClass) []int64 {
	if list == nil {
		return nil
	}
	out := make([]int64, 0, len(*list))
	for _, sg := range *list {
		if id := resolveSavedGiftID(sg); id > 0 {
			out = append(out, id)
		}
	}
	return out
}

func (r *Router) paymentsUpdateStarGiftCollection(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsUpdateStarGiftCollectionRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	if perr != nil || pid == 0 {
		pt, pid = store.PeerTypeUser, uid
	}
	addIDs := extractSavedGiftIDs(in.AddStargift)
	delIDs := extractSavedGiftIDs(in.DeleteStargift)
	orderIDs := extractSavedGiftIDs(in.Order)
	row, uerr := r.store.UpdateStarGiftCollection(ctx, pt, pid, in.CollectionId, in.Title, addIDs, delIDs, orderIDs)
	if uerr != nil {
		return nil, &session.RPCError{Code: 400, Message: "COLLECTION_NOT_FOUND"}
	}
	return &tl.StarGiftCollection{
		CollectionId: row.CollectionID,
		Title:        row.Title,
		GiftsCount:   int32(len(row.GiftIDs)),
		Hash:         int64(row.CollectionID),
	}, nil
}

func (r *Router) paymentsReorderStarGiftCollections(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PaymentsReorderStarGiftCollectionsRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	if perr != nil || pid == 0 {
		pt, pid = store.PeerTypeUser, uid
	}
	_ = r.store.ReorderStarGiftCollections(ctx, pt, pid, in.Order)
	return tl.FromBool(true), nil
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
	now := int32(time.Now().Unix())
	return &tl.PaymentsStarGiftAuctionState{
		Gift:      &tl.StarGift{Id: 5001, Sticker: r.starGiftStickerDoc(0, 5001, now), Stars: 100, ConvertStars: 50},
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
	return &tl.PaymentsStarGiftDepositPayload{
		NftAddress: store.FormatTONAddressBounceable("margelet-gift-nft"),
		Payload:    []byte{},
		Amount:     100000000,
	}, nil
}

func (r *Router) paymentsOnchainSalePayload(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftOnchainSalePayload{
		NftAddress: store.FormatTONAddressBounceable("margelet-gift-nft"),
		Amount:     1000000000,
		Payload:    []byte{},
	}, nil
}

func (r *Router) paymentsOnchainOfferTx(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PaymentsStarGiftOnchainOfferTx{
		OfferId:      mediaRandomSeq.Add(1),
		OfferAddress: store.FormatTONAddressBounceable("margelet-gift-offer"),
		ExpiresAt:    int32(time.Now().Unix()) + 86400,
		Message: &tl.PaymentsStarGiftOnchainOfferTxMessage{
			Destination: store.FormatTONAddressBounceable("margelet-gift-dest"),
			Value:       1000000000,
			Body:        []byte{},
		},
	}, nil
}

var fiatCurrencyRates = map[string]float64{
	"USD": 1.0,
	"EUR": 0.92,
	"GBP": 0.79,
	"CNY": 7.25,
	"JPY": 156.0,
	"KRW": 1440.0,
	"RUB": 92.0,
	"INR": 85.0,
	"TRY": 35.0,
	"BRL": 6.1,
	"UAH": 41.5,
	"IDR": 16100.0,
	"AED": 3.6725,
	"SAR": 3.75,
	"KZT": 510.0,
	"UZS": 12900.0,
	"BYN": 3.27,
	"CAD": 1.43,
	"AUD": 1.60,
	"CHF": 0.90,
	"HKD": 7.78,
	"TWD": 32.6,
	"SGD": 1.36,
	"THB": 34.2,
	"VND": 25400.0,
	"MYR": 4.47,
	"PHP": 58.2,
	"PLN": 4.10,
	"SEK": 11.0,
	"NOK": 11.3,
	"DKK": 7.10,
	"MXN": 20.3,
	"ARS": 1020.0,
	"ZAR": 18.6,
	"EGP": 50.8,
	"NGN": 1540.0,
}

var fiatCurrencyOrder = []string{
	"USD", "EUR", "GBP", "CNY", "JPY", "KRW", "RUB", "INR", "TRY", "BRL",
	"UAH", "IDR", "AED", "SAR", "KZT", "UZS", "BYN", "CAD", "AUD", "CHF",
	"HKD", "TWD", "SGD", "THB", "VND", "MYR", "PHP", "PLN", "SEK", "NOK",
	"DKK", "MXN", "ARS", "ZAR", "EGP", "NGN",
}

func (r *Router) paymentsGetCurrencyRates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	rates := make([]tl.CurrencyRateClass, 0, len(fiatCurrencyOrder))
	for _, code := range fiatCurrencyOrder {
		rates = append(rates, &tl.CurrencyRate{Currency: code, Rate: fiatCurrencyRates[code]})
	}
	return &tl.PaymentsCurrencyRates{Rates: rates}, nil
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
		Url:         r.httpBaseURL() + "/onramp",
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
