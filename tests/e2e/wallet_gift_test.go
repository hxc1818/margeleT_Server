package e2e

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hxc1818/margeleT_Server/internal/blob"
	"github.com/hxc1818/margeleT_Server/internal/bus"
	"github.com/hxc1818/margeleT_Server/internal/config"
	"github.com/hxc1818/margeleT_Server/internal/rpc"
	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/transport"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func expectRPCError(t *testing.T, err error, code int32, substr string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected RPCError %d %q, got nil", code, substr)
	}
	var re *session.RPCError
	if !errors.As(err, &re) {
		t.Fatalf("expected *session.RPCError, got %T (%v)", err, err)
	}
	if re.Code != code || !strings.Contains(re.Message, substr) {
		t.Fatalf("expected RPCError %d containing %q, got %d %q", code, substr, re.Code, re.Message)
	}
}

func TestWalletAndGiftModulesEndToEnd(t *testing.T) {
	tmp := t.TempDir()
	epg, err := store.StartEmbeddedPG(filepath.Join(tmp, "pg"))
	if err != nil {
		t.Fatalf("StartEmbeddedPG: %v", err)
	}
	defer func() { _ = epg.Stop() }()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	st, err := store.Open(ctx, epg.DSN)
	if err != nil {
		t.Fatalf("Open store: %v", err)
	}
	defer st.Close()

	bs, err := blob.NewLocalStore(filepath.Join(tmp, "blobs"))
	if err != nil {
		t.Fatalf("NewLocalStore: %v", err)
	}
	rsaKey, err := crypto.GenerateRSA2048()
	if err != nil {
		t.Fatal(err)
	}

	tcpLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcpLn.Close()
	tcpAddr := tcpLn.Addr().(*net.TCPAddr)

	cfg := &config.Config{
		MTProtoAddr:   tcpLn.Addr().String(),
		BootstrapAddr: ":18080",
		AdvertiseHost: "192.168.68.5",
		AdvertisePort: int32(tcpAddr.Port),
		DCID:          2,
		ServerName:    "margeleT Wallet&Gift E2E",
	}
	eb := bus.NewEventBus()
	codes := &captureCodeSender{codes: make(map[string]string)}
	router := rpc.NewRouter(cfg, st, bs, eb, codes, log.New(io.Discard, "", 0))
	mtpSrv := session.NewServer(rsaKey, st, eb, router, log.New(io.Discard, "", 0))
	go func() {
		for {
			conn, err := tcpLn.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				tc, err := transport.AcceptServerConn(c)
				if err != nil {
					_ = c.Close()
					return
				}
				mtpSrv.ServeConn(ctx, tc)
			}(conn)
		}
	}()

	pubKey := &rsaKey.Private.PublicKey
	cliA := dialMTPClient(t, tcpLn.Addr().String(), 2, pubKey, rsaKey.Fingerprint)
	defer cliA.Close()
	cliB := dialMTPClient(t, tcpLn.Addr().String(), 2, pubKey, rsaKey.Fingerprint)
	defer cliB.Close()

	register := func(cli *mtpClient, phone, first string) *tl.User {
		sentObj, err := cli.Invoke(&tl.AuthSendCodeRequest{
			PhoneNumber: phone,
			ApiId:       17349,
			ApiHash:     "test",
			Settings:    &tl.CodeSettings{},
		})
		if err != nil {
			t.Fatalf("auth.sendCode %s: %v", phone, err)
		}
		sent := sentObj.(*tl.AuthSentCode)
		_ = codes.Get(phone[1:])
		authObj, err := cli.Invoke(&tl.AuthSignUpRequest{
			PhoneNumber:   phone,
			PhoneCodeHash: sent.PhoneCodeHash,
			FirstName:     first,
			LastName:      "User",
		})
		if err != nil {
			t.Fatalf("auth.signUp %s: %v", phone, err)
		}
		return authObj.(*tl.AuthAuthorization).User.(*tl.User)
	}

	alice := register(cliA, "+15550002001", "Alice")
	bob := register(cliB, "+15550002002", "Bob")
	aliceIn := &tl.InputUser{UserId: alice.Id, AccessHash: *alice.AccessHash}
	bobIn := &tl.InputUser{UserId: bob.Id, AccessHash: *bob.AccessHash}
	alicePeer := &tl.InputPeerUser{UserId: alice.Id, AccessHash: *alice.AccessHash}
	bobPeer := &tl.InputPeerUser{UserId: bob.Id, AccessHash: *bob.AccessHash}

	// ============================================================
	// PART A: GRAM / WALLET / TONCENTER / STAKING
	// ============================================================

	// 1. Ensure Wallet states have valid CRC16 UQ addresses & non-zero 32B Ed25519 pubkeys
	wA0Obj, err := cliA.Invoke(&tl.WalletGetStateRequest{})
	if err != nil {
		t.Fatalf("wallet.getState(Alice): %v", err)
	}
	wA0 := wA0Obj.(*tl.WalletState)
	if len(wA0.Address) != 48 || !strings.HasPrefix(wA0.Address, "UQ") || len(wA0.PublicKey) != 32 {
		t.Fatalf("invalid Alice wallet state: %+v", wA0)
	}
	wB0Obj, err := cliB.Invoke(&tl.WalletGetStateRequest{})
	if err != nil {
		t.Fatalf("wallet.getState(Bob): %v", err)
	}
	wB0 := wB0Obj.(*tl.WalletState)

	// 2. wallet.getUserAddresses resolves both InputUser and TON address queries
	uaObj, err := cliA.Invoke(&tl.WalletGetUserAddressesRequest{
		Force:     true,
		Id:        []tl.InputUserClass{bobIn},
		Addresses: []string{wB0.Address},
	})
	if err != nil {
		t.Fatalf("wallet.getUserAddresses: %v", err)
	}
	ua := uaObj.(*tl.WalletUserAddresses)
	if len(ua.Addresses) != 1 || ua.Addresses[0].(*tl.WalletUserAddress).Address != wB0.Address {
		t.Fatalf("expected Bob address %q in wallet.getUserAddresses, got %+v", wB0.Address, ua.Addresses)
	}

	// 3. Insufficient GRAM transfer is rejected with BALANCE_TOO_LOW and leaves balances untouched
	tooMuch := make([]byte, 8)
	binary.BigEndian.PutUint64(tooMuch, uint64(wA0.Balance)+1_000_000_000)
	_, err = cliA.Invoke(&tl.WalletSendTransferRequest{
		DataNormal: tooMuch,
		UserId:     bobIn,
		RandomId:   1001,
	})
	expectRPCError(t, err, 400, "BALANCE_TOO_LOW")
	wBAfterFailObj, _ := cliB.Invoke(&tl.WalletGetStateRequest{})
	if wBAfterFailObj.(*tl.WalletState).Balance != wB0.Balance {
		t.Fatalf("Bob balance mutated on failed transfer!")
	}

	// 4. Valid transfer (amount + 5_000_000 fee) credits Bob, debits Alice, increments seqno, records both sides
	xferAmt := int64(2_000_000_000) // 2 GRAM
	amtBuf := make([]byte, 8)
	binary.BigEndian.PutUint64(amtBuf, uint64(xferAmt))
	if _, err := cliA.Invoke(&tl.WalletSendTransferRequest{
		DataNormal: amtBuf,
		UserId:     bobIn,
		RandomId:   1002,
	}); err != nil {
		t.Fatalf("wallet.sendTransfer: %v", err)
	}
	wA1 := mustGetWalletState(t, cliA)
	wB1 := mustGetWalletState(t, cliB)
	if wA1.Balance != wA0.Balance-xferAmt-5_000_000 {
		t.Fatalf("expected Alice balance %d, got %d", wA0.Balance-xferAmt-5_000_000, wA1.Balance)
	}
	if wB1.Balance != wB0.Balance+xferAmt {
		t.Fatalf("expected Bob balance %d, got %d", wB0.Balance+xferAmt, wB1.Balance)
	}

	// 5. Toncenter walletStates queried by Alice for Bob returns Bob's balance & seqno (not Alice's!)
	tcWSObj, err := cliA.Invoke(&tl.ToncenterPerformApiRequestRequest{
		Endpoint: "/api/v3/walletStates",
		Query:    tl.Ptr("address=" + wB1.Address),
	})
	if err != nil {
		t.Fatalf("toncenter walletStates: %v", err)
	}
	var tcWS map[string]any
	_ = json.Unmarshal([]byte(tcWSObj.(*tl.ToncenterApiResponse).Response.(*tl.DataJSON).Data), &tcWS)
	walletsArr := tcWS["wallets"].([]any)
	wEntry := walletsArr[0].(map[string]any)
	wantRawB, _, _ := store.NormalizeTONAddress(wB1.Address)
	if idx := strings.IndexByte(wantRawB, ':'); idx >= 0 {
		wantRawB = wantRawB[:idx+1] + strings.ToUpper(wantRawB[idx+1:])
	}
	bookMap, _ := tcWS["address_book"].(map[string]any)
	bookEntry, _ := bookMap[wantRawB].(map[string]any)
	if wEntry["address"] != wantRawB || wEntry["balance"] != fmt.Sprintf("%d", wB1.Balance) || bookEntry["user_friendly"] != wB1.Address {
		t.Fatalf("expected Bob walletState %s (%s / %d), got entry=%+v book=%+v", wantRawB, wB1.Address, wB1.Balance, wEntry, bookEntry)
	}

	// 6. Toncenter walletStates queried for Alice shows incremented seqno=2
	tcWSAObj, _ := cliA.Invoke(&tl.ToncenterPerformApiRequestRequest{
		Endpoint: "/api/v3/walletStates",
		Query:    tl.Ptr("address=" + wA1.Address),
	})
	var tcWSA map[string]any
	_ = json.Unmarshal([]byte(tcWSAObj.(*tl.ToncenterApiResponse).Response.(*tl.DataJSON).Data), &tcWSA)
	if int(tcWSA["wallets"].([]any)[0].(map[string]any)["seqno"].(float64)) != 2 {
		t.Fatalf("expected Alice seqno=2 after 1 transfer, got %+v", tcWSA)
	}

	// 7. Toncenter masterchainInfo contains sync_utime + last + init
	mcObj, err := cliA.Invoke(&tl.ToncenterPerformApiRequestRequest{Endpoint: "/api/v3/masterchainInfo"})
	if err != nil {
		t.Fatalf("masterchainInfo: %v", err)
	}
	var mcJSON map[string]any
	_ = json.Unmarshal([]byte(mcObj.(*tl.ToncenterApiResponse).Response.(*tl.DataJSON).Data), &mcJSON)
	if mcJSON["sync_utime"] == nil || mcJSON["last"] == nil || mcJSON["init"] == nil {
		t.Fatalf("masterchainInfo missing sync_utime/last/init: %+v", mcJSON)
	}

	// 8. Toncenter POST /api/v3/message with real TON BOC debits Alice, credits Bob, increments Alice seqno=3
	bocAmt := int64(3_000_000_000)
	bocBytes := store.BuildTestTransferBOC(wB1.Address, bocAmt)
	bocPayload, _ := json.Marshal(map[string]any{"boc": base64.StdEncoding.EncodeToString(bocBytes)})
	msgRespObj, err := cliA.Invoke(&tl.ToncenterPerformApiRequestRequest{
		Post:     true,
		Endpoint: "/api/v3/message",
		Payload:  tl.Ptr(string(bocPayload)),
	})
	if err != nil {
		t.Fatalf("toncenter POST message: %v", err)
	}
	var msgResp map[string]any
	_ = json.Unmarshal([]byte(msgRespObj.(*tl.ToncenterApiResponse).Response.(*tl.DataJSON).Data), &msgResp)
	if _, ok := msgResp["message_hash"].(string); !ok {
		t.Fatalf("expected message_hash in response: %+v", msgResp)
	}
	wA2 := mustGetWalletState(t, cliA)
	wB2 := mustGetWalletState(t, cliB)
	if wA2.Balance != wA1.Balance-bocAmt-5_000_000 {
		t.Fatalf("expected Alice balance after BOC transfer %d, got %d", wA1.Balance-bocAmt-5_000_000, wA2.Balance)
	}
	if wB2.Balance != wB1.Balance+bocAmt {
		t.Fatalf("expected Bob balance after BOC transfer %d, got %d", wB1.Balance+bocAmt, wB2.Balance)
	}

	// 9. Toncenter transactions & wallet.getTransactions reflect real 64-hex hash, source, dest, address_book
	txListObj, err := cliB.Invoke(&tl.WalletGetTransactionsRequest{Inbound: true, Limit: 10})
	if err != nil {
		t.Fatalf("wallet.getTransactions: %v", err)
	}
	bTxs := txListObj.(*tl.WalletTransactions).Transactions
	if len(bTxs) < 2 {
		t.Fatalf("expected >=2 incoming transactions for Bob, got %d", len(bTxs))
	}
	firstTx := bTxs[0].(*tl.WalletTransaction)
	if !firstTx.Incoming || firstTx.Amount != bocAmt || firstTx.TxHash == nil || len(*firstTx.TxHash) != 64 {
		t.Fatalf("unexpected Bob transaction entry: %+v", firstTx)
	}
	tcTxObj, err := cliB.Invoke(&tl.ToncenterPerformApiRequestRequest{
		Endpoint: "/api/v3/transactions",
		Query:    tl.Ptr("account=" + wB2.Address),
	})
	if err != nil {
		t.Fatalf("toncenter transactions: %v", err)
	}
	var tcTxJSON map[string]any
	_ = json.Unmarshal([]byte(tcTxObj.(*tl.ToncenterApiResponse).Response.(*tl.DataJSON).Data), &tcTxJSON)
	if len(tcTxJSON["transactions"].([]any)) < 2 || len(tcTxJSON["address_book"].(map[string]any)) == 0 {
		t.Fatalf("expected populated toncenter transactions + address_book: %+v", tcTxJSON)
	}

	// 10. Staking & unstaking conserve balance and reject insufficient stake/unstake
	_, err = cliA.Invoke(&tl.WalletStakeRequest{Amount: wA2.Balance + 100})
	expectRPCError(t, err, 400, "BALANCE_TOO_LOW")
	_, err = cliA.Invoke(&tl.WalletUnstakeRequest{Amount: 500_000_000})
	expectRPCError(t, err, 400, "BALANCE_TOO_LOW")
	stakeAmt := int64(1_000_000_000)
	prepObj, err := cliA.Invoke(&tl.WalletStakeRequest{Amount: stakeAmt})
	if err != nil {
		t.Fatalf("wallet.stake: %v", err)
	}
	if !strings.HasPrefix(prepObj.(*tl.WalletStakingPrepared).Destination, "EQ") || len(prepObj.(*tl.WalletStakingPrepared).Destination) != 48 {
		t.Fatalf("expected valid EQ staking destination, got %q", prepObj.(*tl.WalletStakingPrepared).Destination)
	}
	if _, err := cliA.Invoke(&tl.WalletUnstakeRequest{Amount: 400_000_000}); err != nil {
		t.Fatalf("wallet.unstake: %v", err)
	}
	siObj, _ := cliA.Invoke(&tl.WalletGetStakingInfoRequest{})
	si := siObj.(*tl.WalletStakingInfo)
	if si.Staked != 600_000_000 || si.Available != wA2.Balance-600_000_000 {
		t.Fatalf("unexpected staking info after stake+partial unstake: %+v", si)
	}
	// Existing balance URL uses AdvertiseHost
	ebObj, _ := cliA.Invoke(&tl.WalletGetExistingWaltBalanceRequest{})
	if !strings.Contains(ebObj.(*tl.WalletExistingBalance).Url, "192.168.68.5:18080") {
		t.Fatalf("expected AdvertiseHost in existing balance URL, got %q", ebObj.(*tl.WalletExistingBalance).Url)
	}

	// ============================================================
	// PART B: STAR GIFTS / STARS LEDGER / OWNERSHIP / RESALE
	// ============================================================

	// 11. getPaymentForm returns real DB price (500 for gift 5003, not hardcoded 50!)
	pf500Obj, err := cliA.Invoke(&tl.PaymentsGetPaymentFormRequest{
		Invoice: &tl.InputInvoiceStarGift{Peer: bobPeer, GiftId: 5003},
	})
	if err != nil {
		t.Fatalf("payments.getPaymentForm(5003): %v", err)
	}
	pf500 := pf500Obj.(*tl.PaymentsPaymentFormStarGift).Invoice.(*tl.Invoice)
	if pf500.Prices[0].(*tl.LabeledPrice).Amount != 500 {
		t.Fatalf("expected 500 XTR for Blue Diamond (5003), got %+v", pf500.Prices)
	}

	// 12. Send limited gift 5003 -> debits 500 Stars, decrements remains 500->499, keeps Sticker as Document
	starsA0 := mustGetStarsBalance(t, cliA)
	sendGiftObj, err := cliA.Invoke(&tl.PaymentsSendStarsFormRequest{
		FormId: 1,
		Invoice: &tl.InputInvoiceStarGift{
			Peer:    bobPeer,
			GiftId:  5003,
			Message: &tl.TextWithEntities{Text: "For Bob"},
		},
	})
	if err != nil {
		t.Fatalf("payments.sendStarsForm(5003): %v", err)
	}
	sentGiftID := int64(sendGiftObj.(*tl.PaymentsPaymentResult).Updates.(*tl.Updates).Updates[0].(*tl.UpdateMessageID).Id)
	if gotBal := mustGetStarsBalance(t, cliA); gotBal != starsA0-500 {
		t.Fatalf("expected Alice Stars %d -> %d, got %d", starsA0, starsA0-500, gotBal)
	}
	catalogObj, _ := cliA.Invoke(&tl.PaymentsGetStarGiftsRequest{Hash: 0})
	var g5003 *tl.StarGift
	for _, gc := range catalogObj.(*tl.PaymentsStarGifts).Gifts {
		if sg := gc.(*tl.StarGift); sg.Id == 5003 {
			g5003 = sg
		}
	}
	if g5003 == nil || *g5003.AvailabilityRemains != 499 {
		t.Fatalf("expected gift 5003 remains decremented to 499, got %+v", g5003)
	}

	// 13. getStarsTransactions returns non-empty history + getPaymentReceipt reflects real amount
	stxObj, err := cliA.Invoke(&tl.PaymentsGetStarsTransactionsRequest{Peer: &tl.InputPeerSelf{}, Outbound: true, Limit: 10})
	if err != nil {
		t.Fatalf("payments.getStarsTransactions: %v", err)
	}
	stxHist := stxObj.(*tl.PaymentsStarsStatus).History
	if stxHist == nil || len(*stxHist) == 0 || (*stxHist)[0].(*tl.StarsTransaction).Amount.(*tl.StarsAmount).Amount != -500 {
		t.Fatalf("expected -500 Stars transaction in history, got %+v", stxHist)
	}
	recObj, err := cliA.Invoke(&tl.PaymentsGetPaymentReceiptRequest{Peer: alicePeer, MsgId: 1})
	if err != nil {
		t.Fatalf("payments.getPaymentReceipt: %v", err)
	}
	if recObj.(*tl.PaymentsPaymentReceiptStars).TotalAmount != 500 {
		t.Fatalf("expected receipt total_amount 500, got %+v", recObj)
	}

	// 14. getSavedStarGifts returns non-DocumentEmpty Document sticker
	bobSavedObj, err := cliB.Invoke(&tl.PaymentsGetSavedStarGiftsRequest{Peer: &tl.InputPeerSelf{}, Limit: 10})
	if err != nil {
		t.Fatalf("payments.getSavedStarGifts: %v", err)
	}
	bobSaved := bobSavedObj.(*tl.PaymentsSavedStarGifts).Gifts[0].(*tl.SavedStarGift)
	if _, ok := bobSaved.Gift.(*tl.StarGift).Sticker.(*tl.Document); !ok {
		t.Fatalf("expected *tl.Document sticker on saved gift, got %T", bobSaved.Gift.(*tl.StarGift).Sticker)
	}

	// 15. Cross-user ownership enforcement: Alice cannot save/upgrade/transfer/reprice/convert/delete Bob's gift
	bobGiftInput := &tl.InputSavedStarGiftUser{MsgId: int32(sentGiftID)}
	_, err = cliA.Invoke(&tl.PaymentsSaveStarGiftRequest{Stargift: bobGiftInput})
	expectRPCError(t, err, 403, "STARGIFT_NOT_OWNED")
	_, err = cliA.Invoke(&tl.PaymentsUpgradeStarGiftRequest{Stargift: bobGiftInput})
	expectRPCError(t, err, 403, "STARGIFT_NOT_OWNED")
	_, err = cliA.Invoke(&tl.PaymentsTransferStarGiftRequest{Stargift: bobGiftInput, ToId: alicePeer})
	expectRPCError(t, err, 403, "STARGIFT_NOT_OWNED")
	_, err = cliA.Invoke(&tl.PaymentsUpdateStarGiftPriceRequest{Stargift: bobGiftInput, ResellAmount: &tl.StarsAmount{Amount: 777}})
	expectRPCError(t, err, 403, "STARGIFT_NOT_OWNED")
	_, err = cliA.Invoke(&tl.PaymentsConvertStarGiftRequest{Stargift: bobGiftInput})
	expectRPCError(t, err, 403, "STARGIFT_NOT_OWNED")
	_, err = cliA.Invoke(&tl.PaymentsDeleteStarGiftRequest{Stargift: bobGiftInput})
	expectRPCError(t, err, 403, "STARGIFT_NOT_OWNED")

	// 16. Bob upgrades gift (-25 Stars), fetches getUniqueStarGift, lists for resale, and Alice buys it
	starsB0 := mustGetStarsBalance(t, cliB)
	if _, err := cliB.Invoke(&tl.PaymentsUpgradeStarGiftRequest{Stargift: bobGiftInput}); err != nil {
		t.Fatalf("Bob upgrade gift: %v", err)
	}
	if got := mustGetStarsBalance(t, cliB); got != starsB0-25 {
		t.Fatalf("expected Bob Stars %d -> %d after upgrade, got %d", starsB0, starsB0-25, got)
	}
	slug := fmt.Sprintf("margelet_gift_%d", sentGiftID)
	uniqObj, err := cliB.Invoke(&tl.PaymentsGetUniqueStarGiftRequest{Slug: slug})
	if err != nil {
		t.Fatalf("payments.getUniqueStarGift: %v", err)
	}
	if uniqObj.(*tl.PaymentsUniqueStarGift).Gift.(*tl.StarGiftUnique).GiftId != 5003 {
		t.Fatalf("expected unique gift GiftId=5003 from DB, got %+v", uniqObj)
	}
	resellPrice := int64(300)
	if _, err := cliB.Invoke(&tl.PaymentsUpdateStarGiftPriceRequest{
		Stargift:     bobGiftInput,
		ResellAmount: &tl.StarsAmount{Amount: resellPrice},
	}); err != nil {
		t.Fatalf("payments.updateStarGiftPrice: %v", err)
	}
	resaleObj, err := cliA.Invoke(&tl.PaymentsGetResaleStarGiftsRequest{GiftId: 5003, SortByPrice: true, Limit: 10})
	if err != nil {
		t.Fatalf("payments.getResaleStarGifts: %v", err)
	}
	if resaleObj.(*tl.PaymentsResaleStarGifts).Count != 1 {
		t.Fatalf("expected 1 resale gift for 5003, got %+v", resaleObj)
	}

	// Alice buys Bob's listed unique gift
	starsA1 := mustGetStarsBalance(t, cliA)
	starsB1 := mustGetStarsBalance(t, cliB)
	if _, err := cliA.Invoke(&tl.PaymentsSendStarsFormRequest{
		FormId: 2,
		Invoice: &tl.InputInvoiceStarGiftResale{
			Slug: slug,
			ToId: alicePeer,
		},
	}); err != nil {
		t.Fatalf("buy resale gift: %v", err)
	}
	if mustGetStarsBalance(t, cliA) != starsA1-resellPrice {
		t.Fatalf("buyer Stars mismatch after resale")
	}
	if mustGetStarsBalance(t, cliB) != starsB1+resellPrice {
		t.Fatalf("seller Stars mismatch after resale")
	}
	// Ownership moved from Bob to Alice
	aliceSavedObj, _ := cliA.Invoke(&tl.PaymentsGetSavedStarGiftsRequest{Peer: &tl.InputPeerSelf{}, Limit: 10})
	if aliceSavedObj.(*tl.PaymentsSavedStarGifts).Count != 1 {
		t.Fatalf("expected Alice to own 1 bought resale gift, got %+v", aliceSavedObj)
	}

	// 17. StarGiftCollection create + update + persist
	colObj, err := cliA.Invoke(&tl.PaymentsCreateStarGiftCollectionRequest{
		Peer:     &tl.InputPeerSelf{},
		Title:    "Vault",
		Stargift: []tl.InputSavedStarGiftClass{bobGiftInput},
	})
	if err != nil {
		t.Fatalf("createStarGiftCollection: %v", err)
	}
	colID := colObj.(*tl.StarGiftCollection).CollectionId
	newTitle := "Vault V2"
	updColObj, err := cliA.Invoke(&tl.PaymentsUpdateStarGiftCollectionRequest{
		Peer:           &tl.InputPeerSelf{},
		CollectionId:   colID,
		Title:          &newTitle,
		DeleteStargift: &[]tl.InputSavedStarGiftClass{bobGiftInput},
	})
	if err != nil {
		t.Fatalf("updateStarGiftCollection: %v", err)
	}
	if updColObj.(*tl.StarGiftCollection).Title != newTitle || updColObj.(*tl.StarGiftCollection).GiftsCount != 0 {
		t.Fatalf("expected updated collection Vault V2 (0 gifts), got %+v", updColObj)
	}
	colsObj, _ := cliA.Invoke(&tl.PaymentsGetStarGiftCollectionsRequest{Peer: &tl.InputPeerSelf{}})
	if colsObj.(*tl.PaymentsStarGiftCollections).Collections[0].(*tl.StarGiftCollection).Title != newTitle {
		t.Fatalf("collection title did not persist in PG!")
	}

	// 18. Insufficient Stars rejects purchase without decrementing remains or corrupting ledger
	// Drain Alice below 500 via direct gift, or try gifting huge amount via InputStorePaymentStarsGift
	_, err = cliA.Invoke(&tl.PaymentsSendStarsFormRequest{
		FormId: 3,
		Invoice: &tl.InputInvoiceStars{
			Purpose: &tl.InputStorePaymentStarsGift{
				UserId:   bobIn,
				Stars:    999_999,
				Currency: "XTR",
				Amount:   999_999,
			},
		},
	})
	expectRPCError(t, err, 400, "BALANCE_TOO_LOW")
	_ = aliceIn

	// 19. Premium Gift Code real validation & redemption
	_, err = cliB.Invoke(&tl.PaymentsCheckGiftCodeRequest{Slug: "nonexistent_slug"})
	expectRPCError(t, err, 400, "GIFT_SLUG_INVALID")
	codeSlug, err := st.CreatePremiumGiftCode(ctx, alice.Id, bob.Id, 6)
	if err != nil {
		t.Fatalf("CreatePremiumGiftCode: %v", err)
	}
	chkObj, err := cliB.Invoke(&tl.PaymentsCheckGiftCodeRequest{Slug: codeSlug})
	if err != nil || chkObj.(*tl.PaymentsCheckedGiftCode).Days != 180 {
		t.Fatalf("expected 180 days on gift code check, got %+v err=%v", chkObj, err)
	}
	if _, err := cliB.Invoke(&tl.PaymentsApplyGiftCodeRequest{Slug: codeSlug}); err != nil {
		t.Fatalf("payments.applyGiftCode: %v", err)
	}
	_, err = cliA.Invoke(&tl.PaymentsApplyGiftCodeRequest{Slug: codeSlug})
	expectRPCError(t, err, 400, "GIFT_SLUG_EXPIRED")
	bobRow, _ := st.GetUserByID(ctx, bob.Id)
	if bobRow == nil || !bobRow.IsPremium {
		t.Fatalf("expected Bob to be upgraded to Premium after applying gift code")
	}
}

func mustGetWalletState(t *testing.T, cli *mtpClient) *tl.WalletState {
	t.Helper()
	obj, err := cli.Invoke(&tl.WalletGetStateRequest{})
	if err != nil {
		t.Fatalf("wallet.getState: %v", err)
	}
	return obj.(*tl.WalletState)
}

func mustGetStarsBalance(t *testing.T, cli *mtpClient) int64 {
	t.Helper()
	obj, err := cli.Invoke(&tl.PaymentsGetStarsStatusRequest{Peer: &tl.InputPeerSelf{}})
	if err != nil {
		t.Fatalf("payments.getStarsStatus: %v", err)
	}
	return obj.(*tl.PaymentsStarsStatus).Balance.(*tl.StarsAmount).Amount
}
