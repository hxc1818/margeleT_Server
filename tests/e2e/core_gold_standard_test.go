package e2e

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/pbkdf2"

	"github.com/hxc1818/margeleT_Server/internal/blob"
	"github.com/hxc1818/margeleT_Server/internal/bootstrap"
	"github.com/hxc1818/margeleT_Server/internal/bus"
	"github.com/hxc1818/margeleT_Server/internal/config"
	"github.com/hxc1818/margeleT_Server/internal/rpc"
	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/calls"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/transport"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func pad256Bytes(b []byte) []byte {
	out := make([]byte, 256)
	if len(b) >= 256 {
		copy(out, b[len(b)-256:])
	} else {
		copy(out[256-len(b):], b)
	}
	return out
}

func sha256Join(parts ...[]byte) []byte {
	h := sha256.New()
	for _, p := range parts {
		h.Write(p)
	}
	return h.Sum(nil)
}

func srpX(password string, salt1, salt2 []byte) *big.Int {
	h1 := sha256Join(salt1, []byte(password), salt1)
	dk := pbkdf2.Key(h1, salt1, 100000, 64, sha512.New)
	h2 := sha256Join(salt2, dk, salt2)
	return new(big.Int).SetBytes(h2)
}

func computeSRPVerifier(password string, algo *tl.PasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow) []byte {
	x := srpX(password, algo.Salt1, algo.Salt2)
	p := new(big.Int).SetBytes(algo.P)
	g := big.NewInt(int64(algo.G))
	v := new(big.Int).Exp(g, x, p)
	return pad256Bytes(v.Bytes())
}

func computeSRPInputCheck(t *testing.T, password string, pwResp *tl.AccountPassword) *tl.InputCheckPasswordSRP {
	t.Helper()
	algo, ok := pwResp.CurrentAlgo.(*tl.PasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow)
	if !ok || algo == nil {
		t.Fatalf("expected SRP CurrentAlgo, got %T", pwResp.CurrentAlgo)
	}
	if pwResp.SrpId == nil || pwResp.SrpB == nil {
		t.Fatalf("expected non-nil SrpId and SrpB on AccountPassword")
	}
	pInt := new(big.Int).SetBytes(algo.P)
	gInt := big.NewInt(int64(algo.G))
	bInt := new(big.Int).SetBytes(*pwResp.SrpB)
	x := srpX(password, algo.Salt1, algo.Salt2)
	v := new(big.Int).Exp(gInt, x, pInt)

	var aInt *big.Int
	var aBytes []byte
	for {
		aRaw := make([]byte, 256)
		_, _ = rand.Read(aRaw)
		aInt = new(big.Int).SetBytes(aRaw)
		if aInt.Sign() <= 0 {
			continue
		}
		A := new(big.Int).Exp(gInt, aInt, pInt)
		if crypto.CheckDHModExp(A) {
			aBytes = pad256Bytes(A.Bytes())
			break
		}
	}

	bPad := pad256Bytes(*pwResp.SrpB)
	uInt := new(big.Int).SetBytes(sha256Join(aBytes, bPad))
	kInt := new(big.Int).SetBytes(sha256Join(pad256Bytes(algo.P), pad256Bytes(gInt.Bytes())))
	kv := new(big.Int).Mul(kInt, v)
	kv.Mod(kv, pInt)
	bSub := new(big.Int).Sub(bInt, kv)
	bSub.Mod(bSub, pInt)
	if bSub.Sign() < 0 {
		bSub.Add(bSub, pInt)
	}
	exp := new(big.Int).Mul(uInt, x)
	exp.Add(exp, aInt)
	S := new(big.Int).Exp(bSub, exp, pInt)
	K := sha256Join(pad256Bytes(S.Bytes()))

	hp := sha256Join(pad256Bytes(algo.P))
	hg := sha256Join(pad256Bytes(gInt.Bytes()))
	var hpXorHg [32]byte
	for i := 0; i < 32; i++ {
		hpXorHg[i] = hp[i] ^ hg[i]
	}
	m1 := sha256Join(
		hpXorHg[:],
		sha256Join(algo.Salt1),
		sha256Join(algo.Salt2),
		aBytes,
		bPad,
		K,
	)
	return &tl.InputCheckPasswordSRP{
		SrpId: *pwResp.SrpId,
		A:     aBytes,
		M1:    m1,
	}
}

func waitForPushUpdate[T tl.UpdateClass](t *testing.T, cli *mtpClient, timeout time.Duration, match func(T) bool) T {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case obj := <-cli.pushCh:
			switch u := obj.(type) {
			case *tl.Updates:
				for _, item := range u.Updates {
					if typed, ok := item.(T); ok && (match == nil || match(typed)) {
						return typed
					}
				}
			case *tl.UpdateShort:
				if typed, ok := u.Update.(T); ok && (match == nil || match(typed)) {
					return typed
				}
			case T:
				if match == nil || match(u) {
					return u
				}
			}
		case <-deadline:
			var zero T
			t.Fatalf("timed out waiting for push update %T", zero)
			return zero
		}
	}
}

func TestCoreGoldStandardFlows(t *testing.T) {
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
		AdvertiseHost: "127.0.0.1",
		AdvertisePort: int32(tcpAddr.Port),
		DCID:          2,
		ServerName:    "margeleT Gold E2E",
	}

	eb := bus.NewEventBus()
	codes := &captureCodeSender{codes: make(map[string]string)}
	router := rpc.NewRouter(cfg, st, bs, eb, codes, log.New(io.Discard, "", 0))
	ref, err := calls.StartReflector("127.0.0.1:0")
	if err != nil {
		t.Fatalf("StartReflector: %v", err)
	}
	defer ref.Close()
	router.SetReflector(ref)

	stun, err := calls.StartSTUNTURN("127.0.0.1:0", "127.0.0.1")
	if err != nil {
		t.Fatalf("StartSTUNTURN: %v", err)
	}
	defer stun.Close()
	router.SetSTUNTURN(stun)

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

	_, edPriv, _ := ed25519.GenerateKey(rand.Reader)
	httpMux := http.NewServeMux()
	bootstrap.Mount(httpMux, []bootstrap.ServerEntry{
		{
			ID:             "gold-dc2",
			Name:           cfg.ServerName,
			DCID:           cfg.DCID,
			Host:           cfg.AdvertiseHost,
			Port:           int(cfg.AdvertisePort),
			RSAPublicKey:   rsaKey.PublicPEM,
			RSAFingerprint: rsaKey.Fingerprint,
		},
	}, edPriv)
	httpSrv := httptest.NewServer(httpMux)
	defer httpSrv.Close()

	block, _ := pem.Decode([]byte(rsaKey.PublicPEM))
	pubKey, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	addr := tcpLn.Addr().String()

	cliA := dialMTPClient(t, addr, cfg.DCID, pubKey, rsaKey.Fingerprint)
	defer cliA.Close()
	cliB := dialMTPClient(t, addr, cfg.DCID, pubKey, rsaKey.Fingerprint)
	defer cliB.Close()

	reg := func(cli *mtpClient, phone, first, uname string) *tl.User {
		sentObj, err := cli.Invoke(&tl.AuthSendCodeRequest{
			PhoneNumber: phone,
			ApiId:       2040,
			ApiHash:     "test",
			Settings:    &tl.CodeSettings{},
		})
		if err != nil {
			t.Fatalf("sendCode %s: %v", phone, err)
		}
		sent := sentObj.(*tl.AuthSentCode)
		upObj, err := cli.Invoke(&tl.AuthSignUpRequest{
			PhoneNumber:   phone,
			PhoneCodeHash: sent.PhoneCodeHash,
			FirstName:     first,
		})
		if err != nil {
			t.Fatalf("signUp %s: %v", phone, err)
		}
		u := upObj.(*tl.AuthAuthorization).User.(*tl.User)
		if uname != "" {
			if _, err := cli.Invoke(&tl.AccountUpdateUsernameRequest{Username: uname}); err != nil {
				t.Fatalf("updateUsername %s: %v", uname, err)
			}
		}
		return u
	}

	alice := reg(cliA, "+15551110001", "Alice", "alice_gold")
	bob := reg(cliB, "+15551110002", "Bob", "bob_gold")

	// 1. GRAM Rates, Wallet 3-DC Export & Toncenter Code/Data/Trace
	appCfgObj, err := cliA.Invoke(&tl.HelpGetAppConfigRequest{Hash: 0})
	if err != nil {
		t.Fatalf("help.getAppConfig: %v", err)
	}
	cfgMap := map[string]tl.JSONValueClass{}
	for _, kv := range appCfgObj.(*tl.HelpAppConfig).Config.(*tl.JsonObject).Value {
		if entry, ok := kv.(*tl.JsonObjectValue); ok {
			cfgMap[entry.Key] = entry.Value
		}
	}
	if num, ok := cfgMap["ton_usd_rate"].(*tl.JsonNumber); !ok || num.Value != 1.40 {
		t.Fatalf("expected ton_usd_rate=1.40, got %#v", cfgMap["ton_usd_rate"])
	}
	if str, ok := cfgMap["premium_bot_username"].(*tl.JsonString); !ok || str.Value != "PremiumBot" {
		t.Fatalf("expected premium_bot_username=PremiumBot, got %#v", cfgMap["premium_bot_username"])
	}

	ratesObj, err := cliA.Invoke(&tl.PaymentsGetCurrencyRatesRequest{})
	if err != nil {
		t.Fatalf("payments.getCurrencyRates: %v", err)
	}
	rateMap := map[string]float64{}
	for _, rc := range ratesObj.(*tl.PaymentsCurrencyRates).Rates {
		r := rc.(*tl.CurrencyRate)
		rateMap[r.Currency] = r.Rate
	}
	if rateMap["USD"] != 1.0 || rateMap["EUR"] <= 0 || rateMap["CNY"] <= 0 {
		t.Fatalf("unexpected fiat currency rates: %+v", rateMap)
	}
	if _, hasTON := rateMap["TON"]; hasTON {
		t.Fatalf("fiat currencyRates should not contain fake TON entry")
	}

	wAObj, err := cliA.Invoke(&tl.WalletGetStateRequest{})
	if err != nil {
		t.Fatalf("wallet.getState(A): %v", err)
	}
	wA := wAObj.(*tl.WalletState)
	wBObj, err := cliB.Invoke(&tl.WalletGetStateRequest{})
	if err != nil {
		t.Fatalf("wallet.getState(B): %v", err)
	}
	wB := wBObj.(*tl.WalletState)
	bobRaw, _, _ := store.NormalizeTONAddress(wB.Address)

	callTC := func(post bool, ep, query, body string) map[string]any {
		req := &tl.ToncenterPerformApiRequestRequest{Post: post, Endpoint: ep}
		if query != "" {
			req.Query = tl.Ptr(query)
		}
		if body != "" {
			req.Payload = tl.Ptr(body)
		}
		res, err := cliA.Invoke(req)
		if err != nil {
			t.Fatalf("toncenter(%s): %v", ep, err)
		}
		var out map[string]any
		if err := json.Unmarshal([]byte(res.(*tl.ToncenterApiResponse).Response.(*tl.DataJSON).Data), &out); err != nil {
			t.Fatalf("toncenter(%s) decode: %v", ep, err)
		}
		return out
	}

	ws := callTC(false, "/api/v3/walletStates", "address="+wA.Address, "")
	w0 := ws["wallets"].([]any)[0].(map[string]any)
	if w0["code_hash"] == "" || w0["data_hash"] == "" {
		t.Fatalf("walletStates missing code_hash/data_hash: %+v", w0)
	}

	info := callTC(false, "/api/v2/getAddressInformation", "address="+wA.Address, "")
	infoRes := info["result"].(map[string]any)
	if infoRes["code"] == "" || infoRes["data"] == "" {
		t.Fatalf("getAddressInformation missing code/data BOC: %+v", infoRes)
	}

	rgm := callTC(true, "/api/v3/runGetMethod", "", fmt.Sprintf(`{"address":%q,"method":"get_wallet_data"}`, wA.Address))
	stack := rgm["stack"].([]any)
	if len(stack) < 3 {
		t.Fatalf("runGetMethod get_wallet_data expected 3+ items, got %+v", rgm)
	}

	emuBOC := base64.StdEncoding.EncodeToString(store.BuildTestTransferBOC(wB.Address, 5_000_000_000))
	emu := callTC(true, "/api/emulate/v1/emulateTrace", "", fmt.Sprintf(`{"boc":%q}`, emuBOC))
	order := emu["transactions_order"].([]any)
	if len(order) != 1 {
		t.Fatalf("expected 1 transaction in transactions_order, got %+v", emu)
	}
	txRoot := emu["transactions"].(map[string]any)[order[0].(string)].(map[string]any)
	outMsgs := txRoot["out_msgs"].([]any)
	if len(outMsgs) != 1 || outMsgs[0].(map[string]any)["destination"] != strings.ToUpper(bobRaw) {
		t.Fatalf("expected emulateTrace out_msgs to bob (%s), got %+v", strings.ToUpper(bobRaw), outMsgs)
	}

	// 2. GRAM-as-Fiat: Self-Buy Premium, @PremiumBot, Store Topup, /pay Checkout
	payResp, err := http.Get(httpSrv.URL + "/pay?amount=3599&currency=USD&gram=25.71%20GRAM&title=Telegram%20Premium")
	if err != nil {
		t.Fatalf("GET /pay: %v", err)
	}
	payBody, _ := io.ReadAll(payResp.Body)
	payResp.Body.Close()
	if payResp.StatusCode != 200 || !strings.Contains(string(payBody), "GRAM Wallet Checkout") {
		t.Fatalf("unexpected /pay response (%d): %s", payResp.StatusCode, string(payBody))
	}

	promoObj, err := cliA.Invoke(&tl.HelpGetPremiumPromoRequest{})
	if err != nil {
		t.Fatalf("help.getPremiumPromo: %v", err)
	}
	promo := promoObj.(*tl.HelpPremiumPromo)
	if len(promo.PeriodOptions) != 3 || len(promo.Users) == 0 {
		t.Fatalf("unexpected help.getPremiumPromo: opts=%d users=%d", len(promo.PeriodOptions), len(promo.Users))
	}

	premSlugInv := &tl.InputInvoiceSlug{Slug: "premium_12m"}
	pfObj, err := cliA.Invoke(&tl.PaymentsGetPaymentFormRequest{Invoice: premSlugInv})
	if err != nil {
		t.Fatalf("payments.getPaymentForm(premium_12m): %v", err)
	}
	pf := pfObj.(*tl.PaymentsPaymentForm)
	if !pf.CanSaveCredentials || pf.SavedCredentials == nil || len(*pf.SavedCredentials) == 0 || !strings.Contains(pf.Url, "/pay?") {
		t.Fatalf("unexpected GRAM payment form: %+v", pf)
	}

	balBeforePrem := wA.Balance
	payResObj, err := cliA.Invoke(&tl.PaymentsSendPaymentFormRequest{
		FormId:      pf.FormId,
		Invoice:     premSlugInv,
		Credentials: &tl.InputPaymentCredentialsSaved{Id: "gram_wallet", TmpPassword: []byte{}},
	})
	if err != nil {
		t.Fatalf("payments.sendPaymentForm(premium_12m): %v", err)
	}
	_ = payResObj.(*tl.PaymentsPaymentResult)

	uSelfObj, err := cliA.Invoke(&tl.UsersGetUsersRequest{Id: []tl.InputUserClass{&tl.InputUserSelf{}}})
	if err != nil {
		t.Fatal(err)
	}
	uSelf := uSelfObj.(*tl.VectorObject[tl.Object]).Items[0].(*tl.User)
	if !uSelf.Premium {
		t.Fatalf("expected Alice Premium=true after buying premium_12m with GRAM")
	}
	wAfterPrem := func() int64 {
		o, err := cliA.Invoke(&tl.WalletGetStateRequest{})
		if err != nil {
			t.Fatal(err)
		}
		return o.(*tl.WalletState).Balance
	}()
	wantPremCost := int64(math.Round((35.99 / 1.40) * 1e9))
	if balBeforePrem-wAfterPrem != wantPremCost {
		t.Fatalf("expected GRAM debit %d, got %d (%d -> %d)", wantPremCost, balBeforePrem-wAfterPrem, balBeforePrem, wAfterPrem)
	}

	// Message @PremiumBot (/6m) -> receive MessageMediaInvoice -> pay InputInvoiceMessage
	pbResObj, err := cliA.Invoke(&tl.ContactsResolveUsernameRequest{Username: "PremiumBot"})
	if err != nil {
		t.Fatalf("resolve @PremiumBot: %v", err)
	}
	pbUser := pbResObj.(*tl.ContactsResolvedPeer).Users[0].(*tl.User)
	pbPeer := &tl.InputPeerUser{UserId: pbUser.Id, AccessHash: *pbUser.AccessHash}
	if _, err := cliA.Invoke(&tl.MessagesSendMessageRequest{
		Peer:     pbPeer,
		Message:  "/6m",
		RandomId: time.Now().UnixNano(),
	}); err != nil {
		t.Fatalf("send /6m to @PremiumBot: %v", err)
	}
	histPB, err := cliA.Invoke(&tl.MessagesGetHistoryRequest{Peer: pbPeer, Limit: 5})
	if err != nil {
		t.Fatalf("getHistory @PremiumBot: %v", err)
	}
	var invMsgID int32
	for _, mc := range histPB.(*tl.MessagesMessages).Messages {
		if m, ok := mc.(*tl.Message); ok {
			if inv, ok := m.Media.(*tl.MessageMediaInvoice); ok && inv.StartParam == "premium_6m" {
				invMsgID = m.Id
				break
			}
		}
	}
	if invMsgID == 0 {
		t.Fatalf("expected MessageMediaInvoice (premium_6m) from @PremiumBot")
	}
	msgInv := &tl.InputInvoiceMessage{Peer: pbPeer, MsgId: invMsgID}
	msgFormObj, err := cliA.Invoke(&tl.PaymentsGetPaymentFormRequest{Invoice: msgInv})
	if err != nil {
		t.Fatalf("getPaymentForm(@PremiumBot invoice): %v", err)
	}
	msgForm := msgFormObj.(*tl.PaymentsPaymentForm)
	if _, err := cliA.Invoke(&tl.PaymentsSendPaymentFormRequest{
		FormId:      msgForm.FormId,
		Invoice:     msgInv,
		Credentials: &tl.InputPaymentCredentialsSaved{Id: "gram_wallet"},
	}); err != nil {
		t.Fatalf("sendPaymentForm(@PremiumBot invoice): %v", err)
	}

	// Stars topup via Play Market purpose -> debits GRAM & credits Stars
	starsBefore := func() int64 {
		o, err := cliA.Invoke(&tl.PaymentsGetStarsStatusRequest{Peer: &tl.InputPeerSelf{}})
		if err != nil {
			t.Fatal(err)
		}
		return o.(*tl.PaymentsStarsStatus).Balance.(*tl.StarsAmount).Amount
	}()
	if _, err := cliA.Invoke(&tl.PaymentsAssignPlayMarketTransactionRequest{
		Receipt: &tl.DataJSON{Data: `{"purchaseToken":"tok_gram"}`},
		Purpose: &tl.InputStorePaymentStarsTopup{Stars: 500, Currency: "USD", Amount: 999},
	}); err != nil {
		t.Fatalf("assignPlayMarketTransaction(stars topup): %v", err)
	}
	starsAfterObj, _ := cliA.Invoke(&tl.PaymentsGetStarsStatusRequest{Peer: &tl.InputPeerSelf{}})
	if starsAfterObj.(*tl.PaymentsStarsStatus).Balance.(*tl.StarsAmount).Amount != starsBefore+500 {
		t.Fatalf("expected +500 Stars after fiat topup via GRAM")
	}

	// 3. QR Login Live Push on Unauthenticated Session (UserID == 0)
	cliQR := dialMTPClient(t, addr, cfg.DCID, pubKey, rsaKey.Fingerprint)
	defer cliQR.Close()
	qrTokObj, err := cliQR.Invoke(&tl.AuthExportLoginTokenRequest{ApiId: 2040, ApiHash: "test"})
	if err != nil {
		t.Fatalf("auth.exportLoginToken: %v", err)
	}
	qrTok := qrTokObj.(*tl.AuthLoginToken).Token

	authInfoObj, err := cliA.Invoke(&tl.AuthAcceptLoginTokenRequest{Token: qrTok})
	if err != nil {
		t.Fatalf("auth.acceptLoginToken: %v", err)
	}
	authInfo := authInfoObj.(*tl.Authorization)
	if authInfo.AppName != "margeleT" || !authInfo.OfficialApp || authInfo.DateCreated == 0 {
		t.Fatalf("unexpected Authorization metadata: %+v", authInfo)
	}

	// Verify cliQR receives UpdateLoginToken live over push stream!
	_ = waitForPushUpdate[*tl.UpdateLoginToken](t, cliQR, 4*time.Second, nil)

	qrDoneObj, err := cliQR.Invoke(&tl.AuthExportLoginTokenRequest{ApiId: 2040, ApiHash: "test"})
	if err != nil {
		t.Fatalf("second auth.exportLoginToken after accept: %v", err)
	}
	qrSuccess, ok := qrDoneObj.(*tl.AuthLoginTokenSuccess)
	if !ok || qrSuccess.Authorization.(*tl.AuthAuthorization).User.(*tl.User).Id != alice.Id {
		t.Fatalf("expected AuthLoginTokenSuccess for Alice (%d), got %+v", alice.Id, qrDoneObj)
	}

	// 4. Secret Chats: g_a vs g_b Symmetry, Persistent QTS getDifference, receivedQueue, Encrypted File Upload/Download
	bobStateObj, err := cliB.Invoke(&tl.UpdatesGetStateRequest{})
	if err != nil {
		t.Fatal(err)
	}
	bobState := bobStateObj.(*tl.UpdatesState)

	scGA := make([]byte, 256)
	scGB := make([]byte, 256)
	_, _ = rand.Read(scGA)
	_, _ = rand.Read(scGB)

	reqEncObj, err := cliA.Invoke(&tl.MessagesRequestEncryptionRequest{
		UserId:   &tl.InputUser{UserId: bob.Id, AccessHash: *bob.AccessHash},
		RandomId: 10101,
		GA:       scGA,
	})
	if err != nil {
		t.Fatalf("messages.requestEncryption: %v", err)
	}
	ecWaiting := reqEncObj.(*tl.EncryptedChatWaiting)

	updReqEnc := waitForPushUpdate[*tl.UpdateEncryption](t, cliB, 3*time.Second, nil)
	ecReq := updReqEnc.Chat.(*tl.EncryptedChatRequested)
	if !bytes.Equal(ecReq.GA, scGA) {
		t.Fatalf("participant did not receive caller g_a")
	}

	accEncObj, err := cliB.Invoke(&tl.MessagesAcceptEncryptionRequest{
		Peer:           &tl.InputEncryptedChat{ChatId: ecReq.Id, AccessHash: ecReq.AccessHash},
		GB:             scGB,
		KeyFingerprint: 0x0102030405060708,
	})
	if err != nil {
		t.Fatalf("messages.acceptEncryption: %v", err)
	}
	ecParticipant := accEncObj.(*tl.EncryptedChat)
	if !bytes.Equal(ecParticipant.GAOrB, scGA) {
		t.Fatalf("acceptEncryption response must return Alice's g_a to Bob")
	}

	updAccAdmin := waitForPushUpdate[*tl.UpdateEncryption](t, cliA, 3*time.Second, func(u *tl.UpdateEncryption) bool {
		_, isReady := u.Chat.(*tl.EncryptedChat)
		return isReady
	})
	if !bytes.Equal(updAccAdmin.Chat.(*tl.EncryptedChat).GAOrB, scGB) {
		t.Fatalf("initiator UpdateEncryption must deliver Bob's g_b")
	}

	inChat := &tl.InputEncryptedChat{ChatId: ecWaiting.Id, AccessHash: ecWaiting.AccessHash}
	const rand1 int64 = 777001
	const rand2 int64 = 777002
	if _, err := cliA.Invoke(&tl.MessagesSendEncryptedRequest{
		Peer:     inChat,
		RandomId: rand1,
		Data:     []byte("encrypted-msg-payload"),
	}); err != nil {
		t.Fatalf("messages.sendEncrypted: %v", err)
	}

	encBlob := make([]byte, 1024)
	_, _ = rand.Read(encBlob)
	const clientEncFileID int64 = 99887766
	if _, err := cliA.Invoke(&tl.UploadSaveFilePartRequest{
		FileId:   clientEncFileID,
		FilePart: 0,
		Bytes:    encBlob,
	}); err != nil {
		t.Fatalf("upload.saveFilePart: %v", err)
	}
	sentFileObj, err := cliA.Invoke(&tl.MessagesSendEncryptedFileRequest{
		Peer:     inChat,
		RandomId: rand2,
		Data:     []byte("encrypted-file-msg"),
		File: &tl.InputEncryptedFileUploaded{
			Id:             clientEncFileID,
			Parts:          1,
			Md5Checksum:    "",
			KeyFingerprint: 42,
		},
	})
	if err != nil {
		t.Fatalf("messages.sendEncryptedFile: %v", err)
	}
	_ = sentFileObj.(*tl.MessagesSentEncryptedFile)

	// Fetch persistent secret chat queue via updates.getDifference + acknowledge via receivedQueue
	diffObj, err := cliB.Invoke(&tl.UpdatesGetDifferenceRequest{
		Pts:  bobState.Pts,
		Date: bobState.Date,
		Qts:  bobState.Qts,
	})
	if err != nil {
		t.Fatalf("updates.getDifference(qts): %v", err)
	}
	diff, ok := diffObj.(*tl.UpdatesDifference)
	if !ok || len(diff.NewEncryptedMessages) != 2 {
		t.Fatalf("expected 2 NewEncryptedMessages in getDifference, got %#v", diffObj)
	}
	em2 := diff.NewEncryptedMessages[1].(*tl.EncryptedMessage)
	ef2 := em2.File.(*tl.EncryptedFile)
	dlObj, err := cliB.Invoke(&tl.UploadGetFileRequest{
		Location: &tl.InputEncryptedFileLocation{Id: ef2.Id, AccessHash: ef2.AccessHash},
		Offset:   0,
		Limit:    4096,
	})
	if err != nil {
		t.Fatalf("upload.getFile(InputEncryptedFileLocation): %v", err)
	}
	if !bytes.Equal(dlObj.(*tl.UploadFile).Bytes, encBlob) {
		t.Fatalf("downloaded encrypted file bytes mismatch")
	}

	diffState := diff.State.(*tl.UpdatesState)
	ackObj, err := cliB.Invoke(&tl.MessagesReceivedQueueRequest{MaxQts: diffState.Qts})
	if err != nil {
		t.Fatalf("messages.receivedQueue: %v", err)
	}
	ackIDs := ackObj.(*tl.VectorInt64).Items
	if len(ackIDs) != 2 || ackIDs[0] != rand1 || ackIDs[1] != rand2 {
		t.Fatalf("unexpected receivedQueue random IDs: %v (want [%d, %d])", ackIDs, rand1, rand2)
	}
	diffAfterObj, err := cliB.Invoke(&tl.UpdatesGetDifferenceRequest{
		Pts:  diffState.Pts,
		Date: diffState.Date,
		Qts:  diffState.Qts,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, isEmpty := diffAfterObj.(*tl.UpdatesDifferenceEmpty); !isEmpty {
		t.Fatalf("expected UpdatesDifferenceEmpty after receivedQueue, got %T", diffAfterObj)
	}

	// 5. 1:1 VoIP Call: Ringing Notify, Protocol Negotiation, STUN/TURN WebRTC Connection, GA/GB Symmetry, History Log
	callGA := make([]byte, 256)
	callGB := make([]byte, 256)
	_, _ = rand.Read(callGA)
	_, _ = rand.Read(callGB)
	callGAHash := sha256Join(callGA)

	reqCallObj, err := cliA.Invoke(&tl.PhoneRequestCallRequest{
		Video:    true,
		UserId:   &tl.InputUser{UserId: bob.Id, AccessHash: *bob.AccessHash},
		RandomId: 555,
		GAHash:   callGAHash,
		Protocol: &tl.PhoneCallProtocol{
			UdpP2p:          true,
			UdpReflector:    true,
			MinLayer:        65,
			MaxLayer:        92,
			LibraryVersions: []string{"5.0.0", "4.0.0"},
		},
	})
	if err != nil {
		t.Fatalf("phone.requestCall: %v", err)
	}
	pcWait := reqCallObj.(*tl.PhonePhoneCall).PhoneCall.(*tl.PhoneCallWaiting)

	_ = waitForPushUpdate[*tl.UpdatePhoneCall](t, cliB, 3*time.Second, func(u *tl.UpdatePhoneCall) bool {
		_, ok := u.PhoneCall.(*tl.PhoneCallRequested)
		return ok
	})
	inPhoneCall := &tl.InputPhoneCall{Id: pcWait.Id, AccessHash: pcWait.AccessHash}
	if _, err := cliB.Invoke(&tl.PhoneReceivedCallRequest{Peer: inPhoneCall}); err != nil {
		t.Fatalf("phone.receivedCall: %v", err)
	}
	ringingUpd := waitForPushUpdate[*tl.UpdatePhoneCall](t, cliA, 3*time.Second, func(u *tl.UpdatePhoneCall) bool {
		w, ok := u.PhoneCall.(*tl.PhoneCallWaiting)
		return ok && w.ReceiveDate != nil
	})
	if ringingUpd.PhoneCall.(*tl.PhoneCallWaiting).ReceiveDate == nil {
		t.Fatalf("expected ReceiveDate on caller PhoneCallWaiting")
	}

	if _, err := cliB.Invoke(&tl.PhoneAcceptCallRequest{
		Peer: inPhoneCall,
		GB:   callGB,
		Protocol: &tl.PhoneCallProtocol{
			UdpP2p:          true,
			UdpReflector:    true,
			MinLayer:        70,
			MaxLayer:        92,
			LibraryVersions: []string{"4.0.0"},
		},
	}); err != nil {
		t.Fatalf("phone.acceptCall: %v", err)
	}
	_ = waitForPushUpdate[*tl.UpdatePhoneCall](t, cliA, 3*time.Second, func(u *tl.UpdatePhoneCall) bool {
		_, ok := u.PhoneCall.(*tl.PhoneCallAccepted)
		return ok
	})

	confObj, err := cliA.Invoke(&tl.PhoneConfirmCallRequest{
		Peer:           inPhoneCall,
		GA:             callGA,
		KeyFingerprint: 777888,
		Protocol: &tl.PhoneCallProtocol{
			UdpP2p:          true,
			UdpReflector:    true,
			MinLayer:        65,
			MaxLayer:        92,
			LibraryVersions: []string{"5.0.0", "4.0.0"},
		},
	})
	if err != nil {
		t.Fatalf("phone.confirmCall: %v", err)
	}
	callerActive := confObj.(*tl.PhonePhoneCall).PhoneCall.(*tl.PhoneCall)
	if !bytes.Equal(callerActive.GAOrB, callGB) {
		t.Fatalf("caller must receive Bob's g_b in confirmCall response")
	}
	negProto := callerActive.Protocol.(*tl.PhoneCallProtocol)
	if negProto.MinLayer != 70 || len(negProto.LibraryVersions) != 1 || negProto.LibraryVersions[0] != "4.0.0" {
		t.Fatalf("unexpected negotiated call protocol: %+v", negProto)
	}
	var sawWebRTC, sawReflector bool
	for _, c := range callerActive.Connections {
		switch conn := c.(type) {
		case *tl.PhoneConnectionWebrtc:
			sawWebRTC = true
			if !conn.Stun || !conn.Turn || int(conn.Port) != stun.Port() {
				t.Fatalf("unexpected PhoneConnectionWebrtc: %+v", conn)
			}
			if _, ok := stun.VerifyCredential(conn.Username); !ok {
				t.Fatalf("STUN/TURN credential %q not registered on server", conn.Username)
			}
		case *tl.PhoneConnection:
			sawReflector = true
			if conn.Ipv6 == "::1" {
				t.Fatalf("PhoneConnection must not emit ::1 loopback IPv6")
			}
		}
	}
	if !sawWebRTC || !sawReflector {
		t.Fatalf("expected both PhoneConnectionWebrtc and PhoneConnection (got webrtc=%v reflector=%v)", sawWebRTC, sawReflector)
	}

	calleeActiveUpd := waitForPushUpdate[*tl.UpdatePhoneCall](t, cliB, 3*time.Second, func(u *tl.UpdatePhoneCall) bool {
		_, ok := u.PhoneCall.(*tl.PhoneCall)
		return ok
	})
	if !bytes.Equal(calleeActiveUpd.PhoneCall.(*tl.PhoneCall).GAOrB, callGA) {
		t.Fatalf("callee must receive Alice's g_a in active PhoneCall update")
	}

	if _, err := cliA.Invoke(&tl.PhoneDiscardCallRequest{
		Video:    true,
		Peer:     inPhoneCall,
		Duration: 15,
		Reason:   &tl.PhoneCallDiscardReasonHangup{},
	}); err != nil {
		t.Fatalf("phone.discardCall: %v", err)
	}
	histCallObj, err := cliA.Invoke(&tl.MessagesGetHistoryRequest{
		Peer:  &tl.InputPeerUser{UserId: bob.Id, AccessHash: *bob.AccessHash},
		Limit: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	foundCallAction := false
	for _, mc := range histCallObj.(*tl.MessagesMessages).Messages {
		if ms, ok := mc.(*tl.MessageService); ok {
			if act, ok := ms.Action.(*tl.MessageActionPhoneCall); ok && act.CallId == pcWait.Id && act.Video && act.Duration != nil && *act.Duration == 15 {
				foundCallAction = true
				break
			}
		}
	}
	if !foundCallAction {
		t.Fatalf("expected MessageActionPhoneCall in chat history after discardCall")
	}

	// 6. 2FA Cloud Password (SRP-6a): Valid Params, Auth Gate, Wrong M1 Reject, Valid M1 Login
	pwStateObj, err := cliA.Invoke(&tl.AccountGetPasswordRequest{})
	if err != nil {
		t.Fatalf("account.getPassword: %v", err)
	}
	pwState := pwStateObj.(*tl.AccountPassword)
	newAlgo := pwState.NewAlgo.(*tl.PasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow)
	if newAlgo.G != 3 || len(newAlgo.P) != 256 || !bytes.Equal(newAlgo.P, crypto.TelegramGoodPrimeBytes) {
		t.Fatalf("invalid SRP NewAlgo g=%d len(p)=%d", newAlgo.G, len(newAlgo.P))
	}

	const twoFAPass = "correct-horse-battery-staple"
	vHash := computeSRPVerifier(twoFAPass, newAlgo)
	if _, err := cliA.Invoke(&tl.AccountUpdatePasswordSettingsRequest{
		Password: &tl.InputCheckPasswordEmpty{},
		NewSettings: &tl.AccountPasswordInputSettings{
			NewAlgo:         newAlgo,
			NewPasswordHash: tl.Ptr(vHash),
			Hint:            tl.Ptr("gold_hint"),
		},
	}); err != nil {
		t.Fatalf("account.updatePasswordSettings(enable 2FA): %v", err)
	}

	cli2FA := dialMTPClient(t, addr, cfg.DCID, pubKey, rsaKey.Fingerprint)
	defer cli2FA.Close()
	sent2Obj, err := cli2FA.Invoke(&tl.AuthSendCodeRequest{
		PhoneNumber: "+15551110001",
		ApiId:       2040,
		ApiHash:     "test",
		Settings:    &tl.CodeSettings{},
	})
	if err != nil {
		t.Fatal(err)
	}
	sent2 := sent2Obj.(*tl.AuthSentCode)
	loginCode := codes.Get("15551110001")
	_, signErr := cli2FA.Invoke(&tl.AuthSignInRequest{
		PhoneNumber:   "+15551110001",
		PhoneCodeHash: sent2.PhoneCodeHash,
		PhoneCode:     tl.Ptr(loginCode),
	})
	var rpcErr *session.RPCError
	if !errors.As(signErr, &rpcErr) || rpcErr.Code != 401 || rpcErr.Message != "SESSION_PASSWORD_NEEDED" {
		t.Fatalf("expected 401 SESSION_PASSWORD_NEEDED on 2FA account, got %v", signErr)
	}

	pwChallengeObj, err := cli2FA.Invoke(&tl.AccountGetPasswordRequest{})
	if err != nil {
		t.Fatalf("account.getPassword during pending 2FA: %v", err)
	}
	pwChallenge := pwChallengeObj.(*tl.AccountPassword)
	if !pwChallenge.HasPassword || pwChallenge.Hint == nil || *pwChallenge.Hint != "gold_hint" {
		t.Fatalf("unexpected pending 2FA AccountPassword: %+v", pwChallenge)
	}

	srpCheck := computeSRPInputCheck(t, twoFAPass, pwChallenge)
	badCheck := &tl.InputCheckPasswordSRP{
		SrpId: srpCheck.SrpId,
		A:     srpCheck.A,
		M1:    make([]byte, 32),
	}
	_, badErr := cli2FA.Invoke(&tl.AuthCheckPasswordRequest{Password: badCheck})
	if !errors.As(badErr, &rpcErr) || rpcErr.Code != 400 || rpcErr.Message != "PASSWORD_HASH_INVALID" {
		t.Fatalf("expected 400 PASSWORD_HASH_INVALID for wrong M1, got %v", badErr)
	}

	auth2Obj, err := cli2FA.Invoke(&tl.AuthCheckPasswordRequest{Password: srpCheck})
	if err != nil {
		t.Fatalf("auth.checkPassword(valid SRP): %v", err)
	}
	if auth2Obj.(*tl.AuthAuthorization).User.(*tl.User).Id != alice.Id {
		t.Fatalf("expected AuthAuthorization for Alice (%d), got %+v", alice.Id, auth2Obj)
	}
}
