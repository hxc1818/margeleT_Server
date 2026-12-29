package e2e

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/blob"
	"github.com/hxc1818/margeleT_Server/internal/bootstrap"
	"github.com/hxc1818/margeleT_Server/internal/bus"
	"github.com/hxc1818/margeleT_Server/internal/config"
	"github.com/hxc1818/margeleT_Server/internal/rpc"
	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/transport"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func TestWalletBackupAndGiftFixesEndToEnd(t *testing.T) {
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
		ServerName:    "margeleT Fix E2E",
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

	_, edPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	httpMux := http.NewServeMux()
	bootstrap.Mount(httpMux, []bootstrap.ServerEntry{
		{
			ID:             "e2e-fix-dc2",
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
	cfg.BootstrapAddr = httpSrv.URL

	// Verify /pay checkout page returns valid HTML with payment_form_submit bridge.
	payResp, err := http.Get(httpSrv.URL + "/pay?amount=1199&currency=USD")
	if err != nil {
		t.Fatalf("GET /pay: %v", err)
	}
	payBody, _ := io.ReadAll(payResp.Body)
	payResp.Body.Close()
	if payResp.StatusCode != http.StatusOK || !strings.Contains(string(payBody), "payment_form_submit") {
		t.Fatalf("unexpected /pay response status=%d len=%d", payResp.StatusCode, len(payBody))
	}

	block, _ := pem.Decode([]byte(rsaKey.PublicPEM))
	pubKey, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	cliA := dialMTPClient(t, tcpLn.Addr().String(), cfg.DCID, pubKey, rsaKey.Fingerprint)
	defer cliA.Close()
	cliB := dialMTPClient(t, tcpLn.Addr().String(), cfg.DCID, pubKey, rsaKey.Fingerprint)
	defer cliB.Close()

	signUp := func(cli *mtpClient, phone, first string) *tl.User {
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

	_ = signUp(cliA, "+15551110001", "Alice")
	uB := signUp(cliB, "+15551110002", "Bob")
	var bobAH int64
	if uB.AccessHash != nil {
		bobAH = *uB.AccessHash
	}

	// 1. Verify help.getAppConfig unblocks gifts/premium purchase & exposes ton_usd_rate.
	appCfgObj, err := cliA.Invoke(&tl.HelpGetAppConfigRequest{Hash: 0})
	if err != nil {
		t.Fatalf("help.getAppConfig: %v", err)
	}
	appCfg := appCfgObj.(*tl.HelpAppConfig)
	jsonObj := appCfg.Config.(*tl.JsonObject)
	cfgMap := make(map[string]tl.JSONValueClass, len(jsonObj.Value))
	for _, kv := range jsonObj.Value {
		item := kv.(*tl.JsonObjectValue)
		cfgMap[item.Key] = item.Value
	}
	assertBoolCfg := func(key string, want bool) {
		val, ok := cfgMap[key].(*tl.JsonBool)
		if !ok {
			t.Fatalf("appConfig[%q] missing or not JsonBool: %T", key, cfgMap[key])
		}
		_, isTrue := val.Value.(*tl.BoolTrue)
		if isTrue != want {
			t.Fatalf("appConfig[%q] = %v, want %v", key, isTrue, want)
		}
	}
	assertBoolCfg("premium_purchase_blocked", false)
	assertBoolCfg("stargifts_blocked", false)
	assertBoolCfg("stars_purchase_blocked", false)
	assertBoolCfg("stars_gifts_enabled", true)
	if num, ok := cfgMap["ton_usd_rate"].(*tl.JsonNumber); !ok || num.Value != 1.40 {
		t.Fatalf("expected ton_usd_rate=1.40, got %#v", cfgMap["ton_usd_rate"])
	}

	// 2. Verify Star Gifts catalog returns 20 gifts with valid 512x512 3D WebP sticker documents.
	sgObj, err := cliA.Invoke(&tl.PaymentsGetStarGiftsRequest{Hash: 0})
	if err != nil {
		t.Fatalf("payments.getStarGifts: %v", err)
	}
	sgList := sgObj.(*tl.PaymentsStarGifts)
	if len(sgList.Gifts) != 20 {
		t.Fatalf("expected 20 star gifts, got %d", len(sgList.Gifts))
	}
	gift0 := sgList.Gifts[0].(*tl.StarGift)
	stickerDoc := gift0.Sticker.(*tl.Document)
	if stickerDoc.Size <= 1000 {
		t.Fatalf("expected non-trivial 3D WebP sticker size > 1000, got %d", stickerDoc.Size)
	}
	fileObj, err := cliA.Invoke(&tl.UploadGetFileRequest{
		Location: &tl.InputDocumentFileLocation{
			Id:            stickerDoc.Id,
			AccessHash:    stickerDoc.AccessHash,
			FileReference: stickerDoc.FileReference,
		},
		Offset: 0,
		Limit:  65536,
	})
	if err != nil {
		t.Fatalf("upload.getFile(sticker): %v", err)
	}
	upFile := fileObj.(*tl.UploadFile)
	if int64(len(upFile.Bytes)) != stickerDoc.Size || len(upFile.Bytes) < 16 || string(upFile.Bytes[:4]) != "RIFF" || string(upFile.Bytes[8:12]) != "WEBP" {
		t.Fatalf("unexpected sticker bytes len=%d (doc.Size=%d) hdr=%q", len(upFile.Bytes), stickerDoc.Size, upFile.Bytes[:min(16, len(upFile.Bytes))])
	}

	// 3. Top up Stars, send Star Gift to Bob, and verify users.getFullUser flags & StargiftsCount.
	topupInv := &tl.InputInvoiceStars{
		Purpose: &tl.InputStorePaymentStarsTopup{Stars: 5000, Currency: "XTR", Amount: 5000},
	}
	topupFormObj, err := cliA.Invoke(&tl.PaymentsGetPaymentFormRequest{Invoice: topupInv})
	if err != nil {
		t.Fatalf("payments.getPaymentForm(topup): %v", err)
	}
	topupForm := topupFormObj.(*tl.PaymentsPaymentFormStars)
	if _, err := cliA.Invoke(&tl.PaymentsSendStarsFormRequest{FormId: topupForm.FormId, Invoice: topupInv}); err != nil {
		t.Fatalf("payments.sendStarsForm(topup): %v", err)
	}

	giftInv := &tl.InputInvoiceStarGift{
		Peer:   &tl.InputPeerUser{UserId: uB.Id, AccessHash: bobAH},
		GiftId: gift0.Id,
	}
	giftFormObj, err := cliA.Invoke(&tl.PaymentsGetPaymentFormRequest{Invoice: giftInv})
	if err != nil {
		t.Fatalf("payments.getPaymentForm(starGift): %v", err)
	}
	giftForm := giftFormObj.(*tl.PaymentsPaymentFormStarGift)
	if _, err := cliA.Invoke(&tl.PaymentsSendStarsFormRequest{FormId: giftForm.FormId, Invoice: giftInv}); err != nil {
		t.Fatalf("payments.sendStarsForm(starGift): %v", err)
	}

	// 4. Send Premium Gift via Stars and check USD Premium Gift Code form URL.
	premStarsInv := &tl.InputInvoicePremiumGiftStars{
		UserId: &tl.InputUser{UserId: uB.Id, AccessHash: bobAH},
		Months: 3,
	}
	premFormObj, err := cliA.Invoke(&tl.PaymentsGetPaymentFormRequest{Invoice: premStarsInv})
	if err != nil {
		t.Fatalf("payments.getPaymentForm(premiumStars): %v", err)
	}
	premForm := premFormObj.(*tl.PaymentsPaymentFormStars)
	if _, err := cliA.Invoke(&tl.PaymentsSendStarsFormRequest{FormId: premForm.FormId, Invoice: premStarsInv}); err != nil {
		t.Fatalf("payments.sendStarsForm(premiumStars): %v", err)
	}

	usdPremInv := &tl.InputInvoicePremiumGiftCode{
		Purpose: &tl.InputStorePaymentPremiumGiftCode{
			Users:    []tl.InputUserClass{&tl.InputUser{UserId: uB.Id, AccessHash: bobAH}},
			Currency: "USD",
			Amount:   1199,
		},
		Option: &tl.PremiumGiftCodeOption{Users: 1, Months: 3, Currency: "USD", Amount: 1199},
	}
	usdFormObj, err := cliA.Invoke(&tl.PaymentsGetPaymentFormRequest{Invoice: usdPremInv})
	if err != nil {
		t.Fatalf("payments.getPaymentForm(premiumUSD): %v", err)
	}
	usdForm := usdFormObj.(*tl.PaymentsPaymentForm)
	if !strings.Contains(usdForm.Url, "/pay") {
		t.Fatalf("expected USD premium form Url to contain /pay, got %q", usdForm.Url)
	}

	fullUserObj, err := cliA.Invoke(&tl.UsersGetFullUserRequest{Id: &tl.InputUser{UserId: uB.Id, AccessHash: bobAH}})
	if err != nil {
		t.Fatalf("users.getFullUser: %v", err)
	}
	fullUser := fullUserObj.(*tl.UsersUserFull)
	uf := fullUser.FullUser.(*tl.UserFull)
	if !uf.DisplayGiftsButton {
		t.Fatalf("expected DisplayGiftsButton=true")
	}
	if uf.StargiftsCount == nil || *uf.StargiftsCount < 1 {
		t.Fatalf("expected StargiftsCount >= 1, got %v", uf.StargiftsCount)
	}
	var bobUser *tl.User
	for _, uc := range fullUser.Users {
		if u, ok := uc.(*tl.User); ok && u.Id == uB.Id {
			bobUser = u
			break
		}
	}
	if bobUser == nil || !bobUser.Premium {
		t.Fatalf("expected Bob Premium=true after Star Premium gift, got %#v", bobUser)
	}

	// 5. Wallet state + rev00 address + Rotation key + tde2e phrase export & enableBackup.
	wStateObj, err := cliA.Invoke(&tl.WalletGetStateRequest{})
	if err != nil {
		t.Fatalf("wallet.getState(A): %v", err)
	}
	wStateA := wStateObj.(*tl.WalletState)
	if !wStateA.BackupEnabled || !wStateA.CanExportPhrase || len(wStateA.Address) != 48 || len(wStateA.PublicKey) != 32 {
		t.Fatalf("unexpected wallet state: %+v", wStateA)
	}
	wantUQ, wantRaw, err := store.DeriveWalletRev00Address(wStateA.PublicKey)
	if err != nil || wantUQ != wStateA.Address {
		t.Fatalf("rev00 address mismatch: state=%q derived=%q err=%v", wStateA.Address, wantUQ, err)
	}

	exportObj, err := cliA.Invoke(&tl.WalletExportSecretPhraseRequest{})
	if err != nil {
		t.Fatalf("wallet.exportSecretPhrase: %v", err)
	}
	exportParts := exportObj.(*tl.WalletSecretPhraseParts)
	if exportParts.Token == "" || len(exportParts.Dcs) != 3 {
		t.Fatalf("invalid exportParts (want 3 DCs): %+v", exportParts)
	}

	var cliSeed [ed25519.SeedSize]byte
	if _, err := rand.Read(cliSeed[:]); err != nil {
		t.Fatal(err)
	}
	cliPub := ed25519.NewKeyFromSeed(cliSeed[:]).Public().(ed25519.PublicKey)
	cliA.mu.Lock()
	origSessID := cliA.sessionID
	cliA.mu.Unlock()
	openedShares := make([][]byte, 0, len(exportParts.Dcs))
	for i := range exportParts.Dcs {
		cliA.mu.Lock()
		cliA.sessionID = origSessID + int64(i) + 1
		cliA.mu.Unlock()
		sealedObj, err := cliA.Invoke(&tl.WalletFetchEncryptedSecretPhrasePartRequest{
			Token:     exportParts.Token,
			PublicKey: []byte(cliPub),
		})
		if err != nil {
			cliA.mu.Lock()
			cliA.sessionID = origSessID
			cliA.mu.Unlock()
			t.Fatalf("wallet.fetchEncryptedSecretPhrasePart[%d]: %v", i, err)
		}
		sealedBytes := sealedObj.(*tl.WalletEncryptedSecretPhrasePart).Data
		share, err := store.OpenWalletPhrasePart(cliSeed[:], sealedBytes)
		if err != nil {
			t.Fatalf("store.OpenWalletPhrasePart[%d]: %v", i, err)
		}
		openedShares = append(openedShares, share)
	}
	cliA.mu.Lock()
	cliA.sessionID = origSessID
	cliA.mu.Unlock()
	plainSeed215, err := store.CombineWalletSeedXOR(openedShares)
	if err != nil {
		t.Fatalf("store.CombineWalletSeedXOR: %v", err)
	}
	exportedPhrase := strings.Join(strings.Fields(strings.TrimSpace(string(plainSeed215))), " ")
	if !store.ValidateMnemonic(exportedPhrase) {
		t.Fatalf("exported phrase invalid: %q", exportedPhrase)
	}
	_, derivedPub, _, err := store.DeriveRotationHalfKey(exportedPhrase)
	if err != nil || !bytes.Equal(derivedPub, wStateA.PublicKey) {
		t.Fatalf("derived pubkey %x != state pubkey %x (err=%v)", derivedPub, wStateA.PublicKey, err)
	}

	holdersObj, err := cliA.Invoke(&tl.WalletGetBackupHolderDcsRequest{})
	if err != nil {
		t.Fatalf("wallet.getBackupHolderDcs: %v", err)
	}
	holders := holdersObj.(*tl.VectorObject[tl.Object]).Items
	if len(holders) != 3 {
		t.Fatalf("expected 3 backup holder DCs, got %d", len(holders))
	}
	shares, err := store.SplitWalletSeedXOR(plainSeed215, len(holders))
	if err != nil {
		t.Fatal(err)
	}
	sealedParts := make([][]byte, 0, len(holders))
	for i, h := range holders {
		hd := h.(*tl.WalletHolderDc)
		if hd.Dc != int32(i+1) || len(hd.PublicKey) != 32 {
			t.Fatalf("unexpected holder %d: %+v", i, hd)
		}
		sp, serr := store.SealWalletPhrasePart(hd.PublicKey, shares[i])
		if serr != nil {
			t.Fatalf("SealWalletPhrasePart[%d]: %v", i, serr)
		}
		sealedParts = append(sealedParts, sp)
	}
	reEnabledObj, err := cliA.Invoke(&tl.WalletEnableBackupRequest{Parts: sealedParts})
	if err != nil {
		t.Fatalf("wallet.enableBackup: %v", err)
	}
	reEnabled := reEnabledObj.(*tl.WalletState)
	if !reEnabled.BackupEnabled {
		t.Fatalf("expected BackupEnabled=true after wallet.enableBackup")
	}

	// 6. wallet.getGaslessInfo + wallet.sendTransfer updates.
	gasObj, err := cliA.Invoke(&tl.WalletGetGaslessInfoRequest{})
	if err != nil {
		t.Fatalf("wallet.getGaslessInfo: %v", err)
	}
	gasUpds := gasObj.(*tl.Updates)
	if len(gasUpds.Updates) != 1 {
		t.Fatalf("expected 1 update in gaslessInfo, got %d", len(gasUpds.Updates))
	}
	if _, ok := gasUpds.Updates[0].(*tl.UpdateWalletGaslessInfo); !ok {
		t.Fatalf("expected UpdateWalletGaslessInfo, got %T", gasUpds.Updates[0])
	}

	wStateBObj, err := cliB.Invoke(&tl.WalletGetStateRequest{})
	if err != nil {
		t.Fatalf("wallet.getState(B): %v", err)
	}
	wStateB := wStateBObj.(*tl.WalletState)
	boc := store.BuildTestTransferBOC(wStateB.Address, 1_500_000_000)
	sendObj, err := cliA.Invoke(&tl.WalletSendTransferRequest{
		DataNormal: boc,
		UserId:     &tl.InputUser{UserId: uB.Id, AccessHash: bobAH},
		RandomId:   time.Now().UnixNano(),
	})
	if err != nil {
		t.Fatalf("wallet.sendTransfer: %v", err)
	}
	sendUpds := sendObj.(*tl.Updates)
	var gotSentTx bool
	var gotWalletState bool
	for _, u := range sendUpds.Updates {
		switch tv := u.(type) {
		case *tl.UpdateSentWalletTransaction:
			if tv.MsgHash != "" && tv.Transaction != nil {
				gotSentTx = true
			}
		case *tl.UpdateWalletState:
			gotWalletState = true
		}
	}
	if !gotSentTx || !gotWalletState {
		t.Fatalf("wallet.sendTransfer updates missing expected items: gotSentTx=%v gotWalletState=%v (%#v)", gotSentTx, gotWalletState, sendUpds.Updates)
	}

	// 7. Toncenter endpoints: emulateTrace, jsonRPC (seqno + get_public_key), getAddressInformation, pendingTransactions.
	callToncenter := func(post bool, endpoint, query, payload string) map[string]any {
		var qPtr, pPtr *string
		if query != "" {
			qPtr = &query
		}
		if payload != "" {
			pPtr = &payload
		}
		resObj, err := cliA.Invoke(&tl.ToncenterPerformApiRequestRequest{
			Post:     post,
			Endpoint: endpoint,
			Query:    qPtr,
			Payload:  pPtr,
		})
		if err != nil {
			t.Fatalf("toncenter(%s): %v", endpoint, err)
		}
		rawJSON := resObj.(*tl.ToncenterApiResponse).Response.(*tl.DataJSON).Data
		var m map[string]any
		if err := json.Unmarshal([]byte(rawJSON), &m); err != nil {
			t.Fatalf("toncenter(%s) invalid JSON %q: %v", endpoint, rawJSON, err)
		}
		return m
	}

	bocB64 := base64.StdEncoding.EncodeToString(boc)
	emuPayload, _ := json.Marshal(map[string]any{"boc": bocB64})
	emu := callToncenter(true, "/api/emulate/v1/emulateTrace", "", string(emuPayload))
	traceObj := emu["trace"].(map[string]any)
	txHashStr := traceObj["tx_hash"].(string)
	txMap := emu["transactions"].(map[string]any)
	txRoot := txMap[txHashStr].(map[string]any)
	if txRoot["account"] != strings.ToUpper(wantRaw) || txRoot["total_fees"] != "5000000" {
		t.Fatalf("unexpected emulateTrace txRoot: %+v (want %s)", txRoot, strings.ToUpper(wantRaw))
	}
	desc := txRoot["description"].(map[string]any)
	if desc["aborted"] != false || !desc["compute_ph"].(map[string]any)["success"].(bool) || !desc["action"].(map[string]any)["success"].(bool) {
		t.Fatalf("unexpected emulateTrace description: %+v", desc)
	}

	rpcSeqPayload, _ := json.Marshal(map[string]any{
		"id":      1,
		"jsonrpc": "2.0",
		"method":  "runGetMethod",
		"params":  map[string]any{"address": wStateA.Address, "method": "seqno", "stack": []any{}},
	})
	rpcSeq := callToncenter(true, "/api/v2/jsonRPC", "", string(rpcSeqPayload))
	seqStack := rpcSeq["result"].(map[string]any)["stack"].([]any)
	if len(seqStack) != 1 || seqStack[0].([]any)[1] != "0x2" {
		t.Fatalf("unexpected jsonRPC seqno response: %+v", rpcSeq)
	}

	rpcPubPayload, _ := json.Marshal(map[string]any{
		"id":      2,
		"jsonrpc": "2.0",
		"method":  "runGetMethod",
		"params":  map[string]any{"address": wStateA.Address, "method": "get_public_key", "stack": []any{}},
	})
	rpcPub := callToncenter(true, "/api/v2/jsonRPC", "", string(rpcPubPayload))
	pubHexGot := rpcPub["result"].(map[string]any)["stack"].([]any)[0].([]any)[1].(string)
	wantPubHex := fmt.Sprintf("0x%s", new(big.Int).SetBytes(wStateA.PublicKey).Text(16))
	if pubHexGot != wantPubHex {
		t.Fatalf("jsonRPC get_public_key = %q, want %q", pubHexGot, wantPubHex)
	}

	addrInfo := callToncenter(false, "/api/v2/getAddressInformation", "address="+wStateA.Address, "")
	if okFlag, _ := addrInfo["ok"].(bool); !okFlag {
		t.Fatalf("getAddressInformation ok=false: %+v", addrInfo)
	}
	resInfo := addrInfo["result"].(map[string]any)
	if resInfo["state"] != "active" {
		t.Fatalf("getAddressInformation state=%v, want active", resInfo["state"])
	}

	pend := callToncenter(false, "/api/v3/pendingTransactions", "account="+wStateA.Address, "")
	if txsList, ok := pend["transactions"].([]any); !ok || len(txsList) != 0 {
		t.Fatalf("unexpected pendingTransactions response: %+v", pend)
	}
}
