package e2e

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/blob"
	"github.com/hxc1818/margeleT_Server/internal/bootstrap"
	"github.com/hxc1818/margeleT_Server/internal/botapi"
	"github.com/hxc1818/margeleT_Server/internal/bus"
	"github.com/hxc1818/margeleT_Server/internal/config"
	"github.com/hxc1818/margeleT_Server/internal/rpc"
	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/calls"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/transport"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
	"github.com/pion/webrtc/v4"
)

type captureCodeSender struct {
	mu    sync.Mutex
	codes map[string]string
}

func (c *captureCodeSender) SendCode(_ context.Context, phone, code, _ string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.codes[phone] = code
	return nil
}

func (c *captureCodeSender) Get(phone string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.codes[phone]
}

type mtpClient struct {
	conn      *transport.Conn
	authKey   []byte
	authKeyID int64
	salt      int64
	sessionID int64

	mu      sync.Mutex
	seq     int32
	lastID  int64
	inited  bool
	pending map[int64]chan tl.Object

	newSessCh chan *tl.NewSessionCreated
	pushCh    chan tl.Object
	closed    chan struct{}
}

func dialMTPClient(t *testing.T, addr string, dcID int32, rsaPub *rsa.PublicKey, rsaFP int64) *mtpClient {
	t.Helper()
	raw, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}
	tc, err := transport.DialClientConn(raw, transport.ModePaddedIntermediate, true, int16(dcID))
	if err != nil {
		t.Fatalf("DialClientConn: %v", err)
	}

	var sidBuf [8]byte
	_, _ = rand.Read(sidBuf[:])
	c := &mtpClient{
		conn:      tc,
		sessionID: int64(binary.LittleEndian.Uint64(sidBuf[:])),
		pending:   make(map[int64]chan tl.Object),
		newSessCh: make(chan *tl.NewSessionCreated, 8),
		pushCh:    make(chan tl.Object, 64),
		closed:    make(chan struct{}),
	}

	// Perform full DH handshake
	var nonce [16]byte
	_, _ = rand.Read(nonce[:])

	sendUnenc := func(obj tl.Object) tl.Object {
		body, err := tl.Marshal(obj)
		if err != nil {
			t.Fatal(err)
		}
		pkt := make([]byte, 20+len(body))
		binary.LittleEndian.PutUint64(pkt[8:16], uint64(c.nextMsgID()))
		binary.LittleEndian.PutUint32(pkt[16:20], uint32(len(body)))
		copy(pkt[20:], body)
		if err := tc.WritePacket(pkt); err != nil {
			t.Fatal(err)
		}
		respPkt, err := tc.ReadPacket()
		if err != nil {
			t.Fatal(err)
		}
		msgLen := int(binary.LittleEndian.Uint32(respPkt[16:20]))
		out, err := tl.Unmarshal(respPkt[20 : 20+msgLen])
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	resPQ := sendUnenc(&tl.ReqPqMultiRequest{Nonce: nonce}).(*tl.ResPQ)
	p, q, err := crypto.FactorPQ([]byte(resPQ.Pq))
	if err != nil {
		t.Fatal(err)
	}
	var newNonce [32]byte
	_, _ = rand.Read(newNonce[:])

	innerPQ, err := tl.Marshal(&tl.PQInnerDataDc{
		Pq:          resPQ.Pq,
		P:           string(p),
		Q:           string(q),
		Nonce:       nonce,
		ServerNonce: resPQ.ServerNonce,
		NewNonce:    newNonce,
		Dc:          dcID,
	})
	if err != nil {
		t.Fatal(err)
	}
	encPQ, err := crypto.RSAPadEncrypt(rsaPub, innerPQ)
	if err != nil {
		t.Fatal(err)
	}
	dhParams := sendUnenc(&tl.ReqDHParamsRequest{
		Nonce:                nonce,
		ServerNonce:          resPQ.ServerNonce,
		P:                    string(p),
		Q:                    string(q),
		PublicKeyFingerprint: rsaFP,
		EncryptedData:        string(encPQ),
	}).(*tl.ServerDHParamsOk)

	tmpKey, tmpIV := crypto.DeriveTmpAESKeyIV(newNonce, resPQ.ServerNonce)
	plainAnswer, err := crypto.DecryptIGE(tmpKey[:], tmpIV[:], []byte(dhParams.EncryptedAnswer))
	if err != nil {
		t.Fatal(err)
	}
	srvDHObj, err := tl.Unmarshal(plainAnswer[20:])
	if err != nil {
		t.Fatal(err)
	}
	srvDH := srvDHObj.(*tl.ServerDHInnerData)

	bPriv, gb, err := crypto.GenerateDHKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	authKey, err := crypto.ComputeDHSharedKey(bPriv, []byte(srvDH.GA))
	if err != nil {
		t.Fatal(err)
	}

	clientDHBytes, err := tl.Marshal(&tl.ClientDHInnerData{
		Nonce:       nonce,
		ServerNonce: resPQ.ServerNonce,
		RetryId:     0,
		GB:          string(gb),
	})
	if err != nil {
		t.Fatal(err)
	}
	sum := sha1.Sum(clientDHBytes)
	rawClientDH := append(sum[:], clientDHBytes...)
	if rem := len(rawClientDH) % 16; rem != 0 {
		rawClientDH = append(rawClientDH, make([]byte, 16-rem)...)
	}
	encClientDH, err := crypto.EncryptIGE(tmpKey[:], tmpIV[:], rawClientDH)
	if err != nil {
		t.Fatal(err)
	}
	dhGen := sendUnenc(&tl.SetClientDHParamsRequest{
		Nonce:         nonce,
		ServerNonce:   resPQ.ServerNonce,
		EncryptedData: string(encClientDH),
	}).(*tl.DhGenOk)
	wantHash := crypto.ComputeNewNonceHash(newNonce, 1, authKey)
	if dhGen.NewNonceHash1 != wantHash {
		t.Fatalf("client dh_gen_ok hash mismatch")
	}

	c.authKey = authKey
	c.authKeyID = crypto.AuthKeyID(authKey)
	c.salt = crypto.InitialServerSalt(newNonce, resPQ.ServerNonce)

	go c.readLoop()
	return c
}

func (c *mtpClient) Close() {
	_ = c.conn.Close()
}

func (c *mtpClient) nextMsgID() int64 {
	now := time.Now().Unix() << 32
	id := now &^ 3
	if id <= c.lastID {
		id = c.lastID + 4
	}
	c.lastID = id
	return id
}

func (c *mtpClient) readLoop() {
	defer close(c.closed)
	for {
		pkt, err := c.conn.ReadPacket()
		if err != nil {
			return
		}
		if len(pkt) < 24 {
			continue
		}
		env, err := crypto.DecryptMessage(c.authKey, pkt, true)
		if err != nil {
			return
		}
		obj, err := tl.Unmarshal(env.Payload)
		if err != nil {
			if fb := decodeVectorRPCResult(env.Payload); fb != nil {
				obj = fb
			} else {
				continue
			}
		}
		c.handleIncoming(obj)
	}
}

func decodeVectorRPCResult(payload []byte) tl.Object {
	if len(payload) < 16 || binary.LittleEndian.Uint32(payload[0:4]) != tl.RPCResultID {
		return nil
	}
	reqMsgID := int64(binary.LittleEndian.Uint64(payload[4:12]))
	inner := payload[12:]
	if len(inner) >= 8 && binary.LittleEndian.Uint32(inner[0:4]) == tl.GzipPackedID {
		packed, berr := tl.NewBufferFromBytes(inner[4:]).ReadBytes()
		if berr != nil {
			return nil
		}
		gr, gerr := gzip.NewReader(bytes.NewReader(packed))
		if gerr != nil {
			return nil
		}
		raw, rerr := io.ReadAll(io.LimitReader(gr, 8<<20))
		_ = gr.Close()
		if rerr != nil {
			return nil
		}
		inner = raw
	}
	if len(inner) < 8 || binary.LittleEndian.Uint32(inner[0:4]) != tl.VectorConstructorID {
		return nil
	}
	count := binary.LittleEndian.Uint32(inner[4:8])
	if count > 0 && int64(len(inner)-8) == int64(count)*8 {
		v64 := &tl.VectorInt64{}
		if err := v64.Decode(tl.NewBufferFromBytes(inner[4:])); err == nil {
			return &tl.RPCResult{ReqMsgID: reqMsgID, Result: v64}
		}
	}
	v := &tl.VectorInt32{}
	if err := v.Decode(tl.NewBufferFromBytes(inner[4:])); err != nil {
		return nil
	}
	return &tl.RPCResult{ReqMsgID: reqMsgID, Result: v}
}

func (c *mtpClient) handleIncoming(obj tl.Object) {
	switch v := obj.(type) {
	case *tl.MsgContainer:
		for _, m := range v.Messages {
			c.handleIncoming(m.Body)
		}
	case *tl.GzipPacked:
		if v.Inner != nil {
			c.handleIncoming(v.Inner)
		}
	case *tl.NewSessionCreated:
		select {
		case c.newSessCh <- v:
		default:
		}
	case *tl.BadServerSalt:
		c.mu.Lock()
		c.salt = v.NewServerSalt
		c.mu.Unlock()
	case *tl.RPCResult:
		res := v.Result
		if gz, ok := res.(*tl.GzipPacked); ok && gz.Inner != nil {
			res = gz.Inner
		}
		c.mu.Lock()
		ch := c.pending[v.ReqMsgID]
		delete(c.pending, v.ReqMsgID)
		c.mu.Unlock()
		if ch != nil {
			ch <- res
		}
	default:
		select {
		case c.pushCh <- obj:
		default:
		}
	}
}

func (c *mtpClient) Invoke(fn tl.Function) (tl.Object, error) {
	c.mu.Lock()
	var reqObj tl.Object = fn
	if !c.inited {
		c.inited = true
		reqObj = &tl.InvokeWithLayerRequest{
			Layer: tl.Layer,
			Query: &tl.InitConnectionRequest{
				ApiId:          17349,
				DeviceModel:    "E2E-Test",
				SystemVersion:  "Windows 11",
				AppVersion:     "6.0.0",
				SystemLangCode: "en",
				LangPack:       "tdesktop",
				LangCode:       "en",
				Query:          fn,
			},
		}
	}
	payload, err := tl.Marshal(reqObj)
	if err != nil {
		c.mu.Unlock()
		return nil, err
	}
	msgID := c.nextMsgID()
	seqNo := c.seq*2 + 1
	c.seq++
	salt := c.salt
	ch := make(chan tl.Object, 1)
	c.pending[msgID] = ch
	c.mu.Unlock()

	var padRand [64]byte
	_, _ = rand.Read(padRand[:])
	pkt, err := crypto.EncryptMessage(c.authKey, salt, c.sessionID, msgID, seqNo, payload, false, padRand[:])
	if err != nil {
		return nil, err
	}
	if err := c.conn.WritePacket(pkt); err != nil {
		return nil, err
	}
	select {
	case res := <-ch:
		if re, ok := res.(*tl.RpcError); ok {
			return nil, &session.RPCError{Code: re.ErrorCode, Message: re.ErrorMessage}
		}
		return res, nil
	case <-time.After(10 * time.Second):
		return nil, fmt.Errorf("timeout waiting for rpc_result (%s)", fn.MethodName())
	}
}

func TestMTProtoEndToEnd(t *testing.T) {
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
		ServerName:    "margeleT E2E",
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

	cov := router.Coverage()
	if cov.Total != 913 || cov.Implemented != cov.Total {
		t.Fatalf("unexpected RPC coverage: %d / %d", cov.Implemented, cov.Total)
	}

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

	edPub, edPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	httpMux := http.NewServeMux()
	bootstrap.Mount(httpMux, []bootstrap.ServerEntry{
		{
			ID:             "e2e-dc2",
			Name:           cfg.ServerName,
			DCID:           cfg.DCID,
			Host:           cfg.AdvertiseHost,
			Port:           int(cfg.AdvertisePort),
			RSAPublicKey:   rsaKey.PublicPEM,
			RSAFingerprint: rsaKey.Fingerprint,
		},
	}, edPriv)
	botapi.NewServer(st, eb).Mount(httpMux)
	httpSrv := httptest.NewServer(httpMux)
	defer httpSrv.Close()

	// 1. Bootstrap server discovery + Ed25519 signature check
	resp, err := http.Get(httpSrv.URL + "/servers.json")
	if err != nil {
		t.Fatal(err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	sigBytes, err := base64.StdEncoding.DecodeString(resp.Header.Get("X-MargeleT-Signature"))
	if err != nil || !ed25519.Verify(edPub, bodyBytes, sigBytes) {
		t.Fatalf("bootstrap Ed25519 signature verification failed")
	}
	var srvList bootstrap.ServerListResponse
	if err := json.Unmarshal(bodyBytes, &srvList); err != nil || len(srvList.Servers) != 1 {
		t.Fatalf("invalid servers.json: %v", err)
	}
	entry := srvList.Servers[0]
	block, _ := pem.Decode([]byte(entry.RSAPublicKey))
	pubKey, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	// 2. Dial Alice & Bob over Obfuscated2 + Padded Intermediate
	addr := fmt.Sprintf("%s:%d", entry.Host, entry.Port)
	cliA := dialMTPClient(t, addr, entry.DCID, pubKey, entry.RSAFingerprint)
	defer cliA.Close()
	cliB := dialMTPClient(t, addr, entry.DCID, pubKey, entry.RSAFingerprint)
	defer cliB.Close()

	// 3. help.getConfig + new_session_created
	cfgObj, err := cliA.Invoke(&tl.HelpGetConfigRequest{})
	if err != nil {
		t.Fatalf("help.getConfig: %v", err)
	}
	tlCfg := cfgObj.(*tl.Config)
	if tlCfg.ThisDc != 2 {
		t.Fatalf("expected ThisDc=2, got %d", tlCfg.ThisDc)
	}
	select {
	case <-cliA.newSessCh:
	case <-time.After(3 * time.Second):
		t.Fatal("expected new_session_created on first encrypted call")
	}

	// 4. Register Alice (+15550001001) and Bob (+15550001002)
	registerUser := func(cli *mtpClient, phone, first, last, username string) *tl.User {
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
		normPhone := phone[1:]
		code := codes.Get(normPhone)
		if len(code) != 5 {
			t.Fatalf("expected 5-digit code for %s, got %q", normPhone, code)
		}
		// SignIn before signup should return auth.authorizationSignUpRequired without consuming phone_code_hash
		signInObj, err := cli.Invoke(&tl.AuthSignInRequest{
			PhoneNumber:   phone,
			PhoneCodeHash: sent.PhoneCodeHash,
			PhoneCode:     tl.Ptr(code),
		})
		if err != nil {
			t.Fatalf("expected auth.authorizationSignUpRequired without error, got: %v", err)
		}
		if _, ok := signInObj.(*tl.AuthAuthorizationSignUpRequired); !ok {
			t.Fatalf("expected *tl.AuthAuthorizationSignUpRequired, got %T", signInObj)
		}
		authObj, err := cli.Invoke(&tl.AuthSignUpRequest{
			PhoneNumber:   phone,
			PhoneCodeHash: sent.PhoneCodeHash,
			FirstName:     first,
			LastName:      last,
		})
		if err != nil {
			t.Fatalf("auth.signUp %s: %v", phone, err)
		}
		u := authObj.(*tl.AuthAuthorization).User.(*tl.User)
		if u.Id == 0 {
			t.Fatalf("expected non-zero user id")
		}
		updU, err := cli.Invoke(&tl.AccountUpdateUsernameRequest{Username: username})
		if err != nil {
			t.Fatalf("updateUsername %s: %v", username, err)
		}
		return updU.(*tl.User)
	}

	alice := registerUser(cliA, "+15550001001", "Alice", "Tester", "alice")
	bob := registerUser(cliB, "+15550001002", "Bob", "Tester", "bob")

	// Verify Android legacy langpack constructors (0x800fd57d, 0x9ab5c58e, 0x2e1ee318) round-trip
	legacyLangObj, err := cliA.Invoke(&tl.LegacyLangpackGetLanguagesRequest{})
	if err != nil {
		t.Fatalf("legacy langpack.getLanguages: %v", err)
	}
	if vec, ok := legacyLangObj.(*tl.VectorObject[tl.Object]); !ok || len(vec.Items) == 0 {
		t.Fatalf("expected non-empty VectorObject of languages, got %T", legacyLangObj)
	}
	legacyPackObj, err := cliA.Invoke(&tl.LegacyLangpackGetLangPackRequest{LangCode: "en"})
	if err != nil {
		t.Fatalf("legacy langpack.getLangPack: %v", err)
	}
	if diff, ok := legacyPackObj.(*tl.LangPackDifference); !ok || diff.LangCode != "en" {
		t.Fatalf("expected LangPackDifference(en), got %T (%+v)", legacyPackObj, legacyPackObj)
	}
	legacyStrObj, err := cliA.Invoke(&tl.LegacyLangpackGetStringsRequest{LangCode: "en", Keys: []string{"lng_app_name"}})
	if err != nil {
		t.Fatalf("legacy langpack.getStrings: %v", err)
	}
	if vec, ok := legacyStrObj.(*tl.VectorObject[tl.Object]); !ok || len(vec.Items) != 1 {
		t.Fatalf("expected 1-item VectorObject of LangPackString, got %T", legacyStrObj)
	}
	legacyDiffObj, err := cliA.Invoke(&tl.LegacyUpdatesGetDifferenceRequest{Pts: 0, Date: int32(time.Now().Unix()), Qts: 0})
	if err != nil {
		t.Fatalf("legacy updates.getDifference: %v", err)
	}
	switch legacyDiffObj.(type) {
	case *tl.UpdatesDifferenceEmpty, *tl.UpdatesDifference, *tl.UpdatesDifferenceSlice:
	default:
		t.Fatalf("unexpected legacy updates.getDifference response type: %T", legacyDiffObj)
	}
	stickerSetObj, err := cliA.Invoke(&tl.MessagesGetStickerSetRequest{
		Stickerset: &tl.InputStickerSetShortName{ShortName: "GiftsPremium"},
		Hash:       0,
	})
	if err != nil {
		t.Fatalf("messages.getStickerSet: %v", err)
	}
	stickerSet, ok := stickerSetObj.(*tl.MessagesStickerSet)
	if !ok || stickerSet.Set == nil {
		t.Fatalf("expected *tl.MessagesStickerSet with non-nil Set, got %T (%+v)", stickerSetObj, stickerSetObj)
	}
	if set, ok := stickerSet.Set.(*tl.StickerSet); !ok || set.ShortName != "GiftsPremium" {
		t.Fatalf("expected StickerSet(GiftsPremium), got %T (%+v)", stickerSet.Set, stickerSet.Set)
	}

	// Resolve Bob's username from Alice
	resObj, err := cliA.Invoke(&tl.ContactsResolveUsernameRequest{Username: "bob"})
	if err != nil {
		t.Fatalf("resolveUsername: %v", err)
	}
	resPeer := resObj.(*tl.ContactsResolvedPeer)
	if resPeer.Peer.(*tl.PeerUser).UserId != bob.Id {
		t.Fatalf("resolved wrong user ID")
	}

	// 5. Direct message + live push + readHistory + updates.getDifference
	bobPeer := &tl.InputPeerUser{UserId: bob.Id, AccessHash: *bob.AccessHash}
	alicePeer := &tl.InputPeerUser{UserId: alice.Id, AccessHash: *alice.AccessHash}

	if _, err := cliA.Invoke(&tl.MessagesSendMessageRequest{
		Peer:     bobPeer,
		Message:  "Hello Bob from Layer 237!",
		RandomId: 10001,
	}); err != nil {
		t.Fatalf("sendMessage: %v", err)
	}

	// Wait for live push on cliB
	var pushedMsg *tl.Message
	deadline := time.After(5 * time.Second)
	for pushedMsg == nil {
		select {
		case p := <-cliB.pushCh:
			if upds, ok := p.(*tl.Updates); ok {
				for _, u := range upds.Updates {
					if unm, ok := u.(*tl.UpdateNewMessage); ok {
						if m, ok := unm.Message.(*tl.Message); ok && m.Message == "Hello Bob from Layer 237!" {
							pushedMsg = m
						}
					}
				}
			}
		case <-deadline:
			t.Fatal("timed out waiting for live UpdateNewMessage push to Bob")
		}
	}

	// Bob checks getHistory & readHistory
	histObj, err := cliB.Invoke(&tl.MessagesGetHistoryRequest{Peer: alicePeer, Limit: 10})
	if err != nil {
		t.Fatalf("getHistory: %v", err)
	}
	hist := histObj.(*tl.MessagesMessages)
	if len(hist.Messages) == 0 || hist.Messages[0].(*tl.Message).Message != "Hello Bob from Layer 237!" {
		t.Fatalf("unexpected history on Bob: %+v", hist.Messages)
	}

	if _, err := cliB.Invoke(&tl.MessagesReadHistoryRequest{Peer: alicePeer, MaxId: pushedMsg.Id}); err != nil {
		t.Fatalf("readHistory: %v", err)
	}

	diffObj, err := cliB.Invoke(&tl.UpdatesGetDifferenceRequest{Pts: 1, Date: int32(time.Now().Unix()), Qts: 0})
	if err != nil {
		t.Fatalf("getDifference: %v", err)
	}
	diff := diffObj.(*tl.UpdatesDifference)
	if len(diff.NewMessages) == 0 {
		t.Fatalf("expected non-empty UpdatesDifference.NewMessages")
	}

	// 6. Multi-part file upload + media message + download + SHA-256 verification
	fileData := make([]byte, 150*1024)
	_, _ = rand.Read(fileData)
	wantSHA := sha256.Sum256(fileData)

	const partSize = 64 * 1024
	const clientFileID int64 = 888777666
	parts := int32((len(fileData) + partSize - 1) / partSize)
	for i := int32(0); i < parts; i++ {
		start := int(i) * partSize
		end := start + partSize
		if end > len(fileData) {
			end = len(fileData)
		}
		if _, err := cliA.Invoke(&tl.UploadSaveFilePartRequest{
			FileId:   clientFileID,
			FilePart: i,
			Bytes:    fileData[start:end],
		}); err != nil {
			t.Fatalf("saveFilePart %d: %v", i, err)
		}
	}

	sendMediaRes, err := cliA.Invoke(&tl.MessagesSendMediaRequest{
		Peer: bobPeer,
		Media: &tl.InputMediaUploadedDocument{
			File:     &tl.InputFile{Id: clientFileID, Parts: parts, Name: "secret.bin"},
			MimeType: "application/octet-stream",
			Attributes: []tl.DocumentAttributeClass{
				&tl.DocumentAttributeFilename{FileName: "secret.bin"},
			},
		},
		Message:  "Attachment",
		RandomId: 10002,
	})
	if err != nil {
		t.Fatalf("sendMedia: %v", err)
	}
	_ = sendMediaRes

	// Bob fetches history and downloads document via upload.getFile
	hist2 := func() *tl.MessagesMessages {
		o, err := cliB.Invoke(&tl.MessagesGetHistoryRequest{Peer: alicePeer, Limit: 5})
		if err != nil {
			t.Fatal(err)
		}
		return o.(*tl.MessagesMessages)
	}()
	var doc *tl.Document
	for _, m := range hist2.Messages {
		msg := m.(*tl.Message)
		if md, ok := msg.Media.(*tl.MessageMediaDocument); ok {
			doc = md.Document.(*tl.Document)
			break
		}
	}
	if doc == nil || doc.Size != int64(len(fileData)) {
		t.Fatalf("uploaded document missing or size mismatch: %+v", doc)
	}

	var downloaded bytes.Buffer
	var off int64
	for off < doc.Size {
		ufObj, err := cliB.Invoke(&tl.UploadGetFileRequest{
			Location: &tl.InputDocumentFileLocation{
				Id:            doc.Id,
				AccessHash:    doc.AccessHash,
				FileReference: doc.FileReference,
			},
			Offset: off,
			Limit:  64 * 1024,
		})
		if err != nil {
			t.Fatalf("upload.getFile offset=%d: %v", off, err)
		}
		uf := ufObj.(*tl.UploadFile)
		if len(uf.Bytes) == 0 {
			break
		}
		downloaded.Write(uf.Bytes)
		off += int64(len(uf.Bytes))
	}
	gotSHA := sha256.Sum256(downloaded.Bytes())
	if gotSHA != wantSHA {
		t.Fatalf("downloaded file SHA-256 mismatch (got %d bytes, want %d)", downloaded.Len(), len(fileData))
	}

	// 7. Basic group chat
	invObj, err := cliA.Invoke(&tl.MessagesCreateChatRequest{
		Users: []tl.InputUserClass{
			&tl.InputUser{UserId: bob.Id, AccessHash: *bob.AccessHash},
		},
		Title: "MargeleT Test Group",
	})
	if err != nil {
		t.Fatalf("createChat: %v", err)
	}
	chat := invObj.(*tl.MessagesInvitedUsers).Updates.(*tl.Updates).Chats[0].(*tl.Chat)
	if _, err := cliA.Invoke(&tl.MessagesSendMessageRequest{
		Peer:     &tl.InputPeerChat{ChatId: chat.Id},
		Message:  "Welcome to group!",
		RandomId: 10003,
	}); err != nil {
		t.Fatalf("send group message: %v", err)
	}

	grpHistObj, err := cliB.Invoke(&tl.MessagesGetHistoryRequest{
		Peer:  &tl.InputPeerChat{ChatId: chat.Id},
		Limit: 10,
	})
	if err != nil {
		t.Fatalf("bob getHistory group: %v", err)
	}
	grpHist := grpHistObj.(*tl.MessagesMessages)
	if len(grpHist.Messages) != 2 || grpHist.Messages[0].(*tl.Message).Message != "Welcome to group!" {
		t.Fatalf("unexpected group history: %+v", grpHist.Messages)
	}
	if ms, ok := grpHist.Messages[1].(*tl.MessageService); !ok {
		t.Fatalf("expected MessageActionChatCreate service message at [1], got %T", grpHist.Messages[1])
	} else if _, ok := ms.Action.(*tl.MessageActionChatCreate); !ok {
		t.Fatalf("expected MessageActionChatCreate action, got %T", ms.Action)
	}

	// 8. Stage A: Channels, posting, join, channel difference, stories, stickers, communities
	chUpdObj, err := cliA.Invoke(&tl.ChannelsCreateChannelRequest{
		Broadcast: true,
		Title:     "MargeleT News",
		About:     "Official Layer 237 test channel",
	})
	if err != nil {
		t.Fatalf("createChannel: %v", err)
	}
	ch := chUpdObj.(*tl.Updates).Chats[0].(*tl.Channel)
	inCh := &tl.InputChannel{ChannelId: ch.Id, AccessHash: *ch.AccessHash}
	if _, err := cliA.Invoke(&tl.ChannelsUpdateUsernameRequest{Channel: inCh, Username: "margeletnews"}); err != nil {
		t.Fatalf("channels.updateUsername: %v", err)
	}
	if _, err := cliB.Invoke(&tl.ChannelsJoinChannelRequest{Channel: inCh}); err != nil {
		t.Fatalf("channels.joinChannel: %v", err)
	}
	if _, err := cliA.Invoke(&tl.MessagesSendMessageRequest{
		Peer:     &tl.InputPeerChannel{ChannelId: ch.Id, AccessHash: *ch.AccessHash},
		Message:  "Channel Broadcast #1",
		RandomId: 10004,
	}); err != nil {
		t.Fatalf("send channel message: %v", err)
	}
	chDiffObj, err := cliB.Invoke(&tl.UpdatesGetChannelDifferenceRequest{
		Channel: inCh,
		Filter:  &tl.ChannelMessagesFilterEmpty{},
		Pts:     1,
		Limit:   20,
	})
	if err != nil {
		t.Fatalf("getChannelDifference: %v", err)
	}
	chDiff := chDiffObj.(*tl.UpdatesChannelDifference)
	var sawChCreate, sawBroadcast bool
	for _, nm := range chDiff.NewMessages {
		switch mv := nm.(type) {
		case *tl.MessageService:
			if _, ok := mv.Action.(*tl.MessageActionChannelCreate); ok {
				sawChCreate = true
			}
		case *tl.Message:
			if mv.Message == "Channel Broadcast #1" {
				sawBroadcast = true
			}
		}
	}
	if !sawChCreate || !sawBroadcast {
		t.Fatalf("unexpected channel difference: %+v", chDiff.NewMessages)
	}

	// Stories
	if _, err := cliA.Invoke(&tl.StoriesSendStoryRequest{
		Peer:     &tl.InputPeerSelf{},
		Media:    &tl.InputMediaEmpty{},
		Caption:  tl.Ptr("First Layer 237 Story!"),
		RandomId: 10005,
	}); err != nil {
		t.Fatalf("stories.sendStory: %v", err)
	}
	allStObj, err := cliA.Invoke(&tl.StoriesGetAllStoriesRequest{})
	if err != nil {
		t.Fatalf("stories.getAllStories: %v", err)
	}
	allSt := allStObj.(*tl.StoriesAllStories)
	if len(allSt.PeerStories) != 1 {
		t.Fatalf("expected 1 peer story, got %d", len(allSt.PeerStories))
	}

	// Stickers & Communities
	ssObj, err := cliA.Invoke(&tl.StickersCreateStickerSetRequest{
		UserId:    &tl.InputUserSelf{},
		Title:     "Test Pack",
		ShortName: "test_pack_237",
	})
	if err != nil {
		t.Fatalf("stickers.createStickerSet: %v", err)
	}
	if ssObj.(*tl.MessagesStickerSet).Set.(*tl.StickerSet).ShortName != "test_pack_237" {
		t.Fatalf("unexpected stickerset")
	}
	if _, err := cliA.Invoke(&tl.CommunitiesCreateRequest{
		Title: "Test Community",
		Peer:  &tl.InputPeerSelf{},
	}); err != nil {
		t.Fatalf("communities.create: %v", err)
	}

	// 9. Stage B: account.registerDevice, Secret Chat E2E, Reactions, Chat Invite, Dialog Filters, AI Translate, Forum Topics
	regDevObj, err := cliA.Invoke(&tl.AccountRegisterDeviceRequest{
		TokenType:  1,
		Token:      "apns-test-token-237",
		AppSandbox: &tl.BoolFalse{},
		Secret:     []byte{1, 2, 3, 4},
		OtherUids:  []int64{},
	})
	if err != nil || !tl.IsTrue(regDevObj.(tl.BoolClass)) {
		t.Fatalf("account.registerDevice: %v", err)
	}

	dhCfgObj, err := cliA.Invoke(&tl.MessagesGetDhConfigRequest{Version: 0, RandomLength: 32})
	if err != nil {
		t.Fatalf("messages.getDhConfig: %v", err)
	}
	if dhCfgObj.(*tl.MessagesDhConfig).G != 3 {
		t.Fatalf("unexpected dh g=%d", dhCfgObj.(*tl.MessagesDhConfig).G)
	}

	reqEncObj, err := cliA.Invoke(&tl.MessagesRequestEncryptionRequest{
		UserId:   &tl.InputUser{UserId: bob.Id, AccessHash: *bob.AccessHash},
		RandomId: 4242,
		GA:       []byte{0x11, 0x22, 0x33, 0x44},
	})
	if err != nil {
		t.Fatalf("messages.requestEncryption: %v", err)
	}
	encWait := reqEncObj.(*tl.EncryptedChatWaiting)
	accEncObj, err := cliB.Invoke(&tl.MessagesAcceptEncryptionRequest{
		Peer:           &tl.InputEncryptedChat{ChatId: encWait.Id, AccessHash: encWait.AccessHash},
		GB:             []byte{0x55, 0x66, 0x77, 0x88},
		KeyFingerprint: 99887766,
	})
	if err != nil {
		t.Fatalf("messages.acceptEncryption: %v", err)
	}
	encActive := accEncObj.(*tl.EncryptedChat)
	if encActive.KeyFingerprint != 99887766 {
		t.Fatalf("unexpected secret chat key_fingerprint=%d", encActive.KeyFingerprint)
	}
	if _, err := cliA.Invoke(&tl.MessagesSendEncryptedRequest{
		Peer:     &tl.InputEncryptedChat{ChatId: encWait.Id, AccessHash: encWait.AccessHash},
		RandomId: 9001,
		Data:     []byte("e2e-encrypted-bytes"),
	}); err != nil {
		t.Fatalf("messages.sendEncrypted: %v", err)
	}

	rxList := []tl.ReactionClass{&tl.ReactionEmoji{Emoticon: "🔥"}}
	if _, err := cliB.Invoke(&tl.MessagesSendReactionRequest{
		Peer:     alicePeer,
		MsgId:    pushedMsg.Id,
		Reaction: &rxList,
	}); err != nil {
		t.Fatalf("messages.sendReaction: %v", err)
	}

	invExportObj, err := cliA.Invoke(&tl.MessagesExportChatInviteRequest{
		Peer:  &tl.InputPeerChannel{ChannelId: ch.Id, AccessHash: *ch.AccessHash},
		Title: tl.Ptr("Public Join"),
	})
	if err != nil {
		t.Fatalf("messages.exportChatInvite: %v", err)
	}
	invExport := invExportObj.(*tl.ChatInviteExported)
	chkInvObj, err := cliB.Invoke(&tl.MessagesCheckChatInviteRequest{Hash: invExport.Link})
	if err != nil {
		t.Fatalf("messages.checkChatInvite: %v", err)
	}
	if chkInvObj.(*tl.ChatInvite).Title != "Public Join" && chkInvObj.(*tl.ChatInvite).Title != "MargeleT News" {
		t.Fatalf("unexpected checkChatInvite title=%s", chkInvObj.(*tl.ChatInvite).Title)
	}

	if _, err := cliA.Invoke(&tl.MessagesUpdateDialogFilterRequest{
		Id: 2,
		Filter: &tl.DialogFilter{
			Id:       2,
			Title:    &tl.TextWithEntities{Text: "Work"},
			Contacts: true,
		},
	}); err != nil {
		t.Fatalf("messages.updateDialogFilter: %v", err)
	}
	dfObj, err := cliA.Invoke(&tl.MessagesGetDialogFiltersRequest{})
	if err != nil {
		t.Fatalf("messages.getDialogFilters: %v", err)
	}
	if len(dfObj.(*tl.MessagesDialogFilters).Filters) < 2 {
		t.Fatalf("expected >= 2 dialog filters, got %d", len(dfObj.(*tl.MessagesDialogFilters).Filters))
	}

	trSrc := []tl.TextWithEntitiesClass{&tl.TextWithEntities{Text: "Hello Stage B"}}
	trObj, err := cliA.Invoke(&tl.MessagesTranslateTextRequest{
		Text:   &trSrc,
		ToLang: "zh",
	})
	if err != nil || len(trObj.(*tl.MessagesTranslateResult).Result) != 1 {
		t.Fatalf("messages.translateText: %v", err)
	}

	forumChObj, err := cliA.Invoke(&tl.ChannelsCreateChannelRequest{
		Megagroup: true,
		Forum:     true,
		Title:     "MargeleT Forum",
		About:     "Topics",
	})
	if err != nil {
		t.Fatalf("create forum channel: %v", err)
	}
	forumCh := forumChObj.(*tl.Updates).Chats[0].(*tl.Channel)
	forumPeer := &tl.InputPeerChannel{ChannelId: forumCh.Id, AccessHash: *forumCh.AccessHash}
	if _, err := cliA.Invoke(&tl.MessagesCreateForumTopicRequest{
		Peer:     forumPeer,
		Title:    "General",
		RandomId: 777111,
	}); err != nil {
		t.Fatalf("messages.createForumTopic: %v", err)
	}
	topicsObj, err := cliA.Invoke(&tl.MessagesGetForumTopicsRequest{Peer: forumPeer, Limit: 10})
	if err != nil {
		t.Fatalf("messages.getForumTopics: %v", err)
	}
	topics := topicsObj.(*tl.MessagesForumTopics)
	if topics.Count != 1 || topics.Topics[0].(*tl.ForumTopic).Title != "General" {
		t.Fatalf("unexpected forum topics: %+v", topics)
	}

	// 10. Stage C: 1:1 VoIP Reflector Call, Pion WebRTC Group Call SFU, Stars/Payments, Wallet, AI Compose, SMS Jobs, Bots & HTTP Bot API
	callCfgObj, err := cliA.Invoke(&tl.PhoneGetCallConfigRequest{})
	if err != nil {
		t.Fatalf("phone.getCallConfig: %v", err)
	}
	if callCfgObj.(*tl.DataJSON).Data == "" {
		t.Fatalf("expected non-empty phone call config JSON")
	}

	proto := &tl.PhoneCallProtocol{UdpP2p: true, UdpReflector: true, MinLayer: 65, MaxLayer: 92, LibraryVersions: []string{"5.0.0"}}
	reqCallObj, err := cliA.Invoke(&tl.PhoneRequestCallRequest{
		UserId:   &tl.InputUser{UserId: bob.Id, AccessHash: *bob.AccessHash},
		RandomId: 5511,
		GAHash:   make([]byte, 32),
		Protocol: proto,
	})
	if err != nil {
		t.Fatalf("phone.requestCall: %v", err)
	}
	pcWait := reqCallObj.(*tl.PhonePhoneCall).PhoneCall.(*tl.PhoneCallWaiting)
	if _, err := cliB.Invoke(&tl.PhoneAcceptCallRequest{
		Peer:     &tl.InputPhoneCall{Id: pcWait.Id, AccessHash: pcWait.AccessHash},
		GB:       []byte{1, 2, 3, 4},
		Protocol: proto,
	}); err != nil {
		t.Fatalf("phone.acceptCall: %v", err)
	}
	confCallObj, err := cliA.Invoke(&tl.PhoneConfirmCallRequest{
		Peer:           &tl.InputPhoneCall{Id: pcWait.Id, AccessHash: pcWait.AccessHash},
		GA:             []byte{5, 6, 7, 8},
		KeyFingerprint: 12345678,
		Protocol:       proto,
	})
	if err != nil {
		t.Fatalf("phone.confirmCall: %v", err)
	}
	activeCall := confCallObj.(*tl.PhonePhoneCall).PhoneCall.(*tl.PhoneCall)
	if len(activeCall.Connections) == 0 || activeCall.Connections[0].(*tl.PhoneConnection).Port != int32(ref.Port()) {
		t.Fatalf("expected reflector port %d on PhoneConnection, got %+v", ref.Port(), activeCall.Connections)
	}
	if _, err := cliA.Invoke(&tl.PhoneDiscardCallRequest{
		Peer:     &tl.InputPhoneCall{Id: pcWait.Id, AccessHash: pcWait.AccessHash},
		Duration: 5,
		Reason:   &tl.PhoneCallDiscardReasonHangup{},
	}); err != nil {
		t.Fatalf("phone.discardCall: %v", err)
	}

	// Group call + live WebRTC SDP offer -> SFU answer + RTMP URL
	gcUpdObj, err := cliA.Invoke(&tl.PhoneCreateGroupCallRequest{
		Peer:       &tl.InputPeerChannel{ChannelId: ch.Id, AccessHash: *ch.AccessHash},
		RandomId:   5522,
		Title:      tl.Ptr("Live Stream"),
		RtmpStream: true,
	})
	if err != nil {
		t.Fatalf("phone.createGroupCall: %v", err)
	}
	gc := gcUpdObj.(*tl.Updates).Updates[0].(*tl.UpdateGroupCall).Call.(*tl.GroupCall)
	clientPC, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer clientPC.Close()
	_, _ = clientPC.CreateDataChannel("audio", nil)
	offer, err := clientPC.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	offerPayload, _ := json.Marshal(map[string]string{"type": offer.Type.String(), "sdp": offer.SDP})
	joinObj, err := cliA.Invoke(&tl.PhoneJoinGroupCallRequest{
		Call:   &tl.InputGroupCall{Id: gc.Id, AccessHash: gc.AccessHash},
		JoinAs: &tl.InputPeerSelf{},
		Params: &tl.DataJSON{Data: string(offerPayload)},
	})
	if err != nil {
		t.Fatalf("phone.joinGroupCall: %v", err)
	}
	connUpd := joinObj.(*tl.Updates).Updates[0].(*tl.UpdateGroupCallConnection)
	var ansMap map[string]any
	_ = json.Unmarshal([]byte(connUpd.Params.(*tl.DataJSON).Data), &ansMap)
	if ansMap["type"] != "answer" || ansMap["sdp"] == "" {
		t.Fatalf("expected WebRTC SDP answer from SFU, got %+v", ansMap)
	}
	if _, err := cliA.Invoke(&tl.PhoneGetGroupCallStreamRtmpUrlRequest{
		Peer:   &tl.InputPeerChannel{ChannelId: ch.Id, AccessHash: *ch.AccessHash},
		Revoke: &tl.BoolFalse{},
	}); err != nil {
		t.Fatalf("phone.getGroupCallStreamRtmpUrl: %v", err)
	}
	if _, err := cliA.Invoke(&tl.PhoneDiscardGroupCallRequest{
		Call: &tl.InputGroupCall{Id: gc.Id, AccessHash: gc.AccessHash},
	}); err != nil {
		t.Fatalf("phone.discardGroupCall: %v", err)
	}

	// Stars, Payments, Wallet, AI Compose, SMS Jobs
	starsBeforeObj, err := cliA.Invoke(&tl.PaymentsGetStarsStatusRequest{Peer: &tl.InputPeerSelf{}})
	if err != nil {
		t.Fatalf("payments.getStarsStatus: %v", err)
	}
	balBefore := starsBeforeObj.(*tl.PaymentsStarsStatus).Balance.(*tl.StarsAmount).Amount
	if _, err := cliA.Invoke(&tl.PaymentsSendStarsFormRequest{FormId: 1, Invoice: &tl.InputInvoiceSlug{Slug: "test"}}); err != nil {
		t.Fatalf("payments.sendStarsForm: %v", err)
	}
	starsAfterObj, err := cliA.Invoke(&tl.PaymentsGetStarsStatusRequest{Peer: &tl.InputPeerSelf{}})
	if err != nil {
		t.Fatalf("payments.getStarsStatus after: %v", err)
	}
	balAfter := starsAfterObj.(*tl.PaymentsStarsStatus).Balance.(*tl.StarsAmount).Amount
	if balAfter != balBefore-50 {
		t.Fatalf("expected Stars debit 50 (%d -> %d), got %d", balBefore, balBefore-50, balAfter)
	}
	if _, err := cliA.Invoke(&tl.PaymentsGetStarGiftsRequest{Hash: 0}); err != nil {
		t.Fatalf("payments.getStarGifts: %v", err)
	}

	walletObj, err := cliA.Invoke(&tl.WalletGetStateRequest{})
	if err != nil {
		t.Fatalf("wallet.getState: %v", err)
	}
	if walletObj.(*tl.WalletState).Balance <= 0 {
		t.Fatalf("expected positive default TON balance, got %+v", walletObj)
	}
	if _, err := cliA.Invoke(&tl.ToncenterGetStreamingUrlRequest{}); err != nil {
		t.Fatalf("toncenter.getStreamingUrl: %v", err)
	}
	if _, err := cliA.Invoke(&tl.AicomposeCreateToneRequest{EmojiId: 1, Title: "Crisp", Prompt: "Short"}); err != nil {
		t.Fatalf("aicompose.createTone: %v", err)
	}
	if _, err := cliA.Invoke(&tl.SmsjobsGetStatusRequest{}); err != nil {
		t.Fatalf("smsjobs.getStatus: %v", err)
	}

	// Bots RPC + live HTTP Bot API gateway (/bot<token>/getMe + sendMessage)
	botUserObj, err := cliA.Invoke(&tl.BotsCreateBotRequest{
		Name:      "MargeleT Echo Bot",
		Username:  "margelet_echo_bot",
		ManagerId: &tl.InputUserSelf{},
	})
	if err != nil {
		t.Fatalf("bots.createBot: %v", err)
	}
	botUser := botUserObj.(*tl.User)
	tokObj, err := cliA.Invoke(&tl.BotsExportBotTokenRequest{
		Bot:    &tl.InputUser{UserId: botUser.Id, AccessHash: *botUser.AccessHash},
		Revoke: &tl.BoolFalse{},
	})
	if err != nil {
		t.Fatalf("bots.exportBotToken: %v", err)
	}
	botToken := tokObj.(*tl.BotsExportedBotToken).Token

	getMeResp, err := http.Get(fmt.Sprintf("%s/bot%s/getMe", httpSrv.URL, botToken))
	if err != nil {
		t.Fatalf("HTTP Bot API getMe: %v", err)
	}
	var getMeJSON map[string]any
	_ = json.NewDecoder(getMeResp.Body).Decode(&getMeJSON)
	getMeResp.Body.Close()
	if getMeJSON["ok"] != true {
		t.Fatalf("HTTP Bot API getMe not ok: %+v", getMeJSON)
	}

	sendPayload, _ := json.Marshal(map[string]any{"chat_id": alice.Id, "text": "Hello from HTTP Bot API!"})
	botSendResp, err := http.Post(fmt.Sprintf("%s/bot%s/sendMessage", httpSrv.URL, botToken), "application/json", bytes.NewReader(sendPayload))
	if err != nil {
		t.Fatalf("HTTP Bot API sendMessage: %v", err)
	}
	var sendJSON map[string]any
	_ = json.NewDecoder(botSendResp.Body).Decode(&sendJSON)
	botSendResp.Body.Close()
	if sendJSON["ok"] != true {
		t.Fatalf("HTTP Bot API sendMessage not ok: %+v", sendJSON)
	}

	// 11. Stage E Deep State Round-Trips
	e2eBobPeer := &tl.InputPeerUser{UserId: bob.Id, AccessHash: *bob.AccessHash}
	e2eAlicePeer := &tl.InputPeerUser{UserId: alice.Id, AccessHash: *alice.AccessHash}

	// 11a. Polls: create, vote, verify results & voter list, add & delete answer
	pollMsgObj, err := cliA.Invoke(&tl.MessagesSendMediaRequest{
		Peer: e2eBobPeer,
		Media: &tl.InputMediaPoll{
			Poll: &tl.Poll{
				PublicVoters: true,
				Question:     &tl.TextWithEntities{Text: "Best protocol?"},
				Answers: []tl.PollAnswerClass{
					&tl.PollAnswer{Text: &tl.TextWithEntities{Text: "MTProto"}, Option: []byte("a")},
					&tl.PollAnswer{Text: &tl.TextWithEntities{Text: "HTTP"}, Option: []byte("b")},
				},
			},
		},
		RandomId: 90101,
	})
	if err != nil {
		t.Fatalf("messages.sendMedia(poll): %v", err)
	}
	var pollMsgID int32
	for _, u := range pollMsgObj.(*tl.Updates).Updates {
		if um, ok := u.(*tl.UpdateMessageID); ok {
			pollMsgID = um.Id
			break
		}
	}
	if pollMsgID == 0 {
		t.Fatalf("missing poll msg_id in %+v", pollMsgObj)
	}
	if _, err := cliA.Invoke(&tl.MessagesSendVoteRequest{
		Peer:    e2eBobPeer,
		MsgId:   pollMsgID,
		Options: [][]byte{[]byte("a")},
	}); err != nil {
		t.Fatalf("messages.sendVote: %v", err)
	}
	pollResObj, err := cliA.Invoke(&tl.MessagesGetPollResultsRequest{Peer: e2eBobPeer, MsgId: pollMsgID})
	if err != nil {
		t.Fatalf("messages.getPollResults: %v", err)
	}
	ump := pollResObj.(*tl.Updates).Updates[0].(*tl.UpdateMessagePoll)
	res := ump.Results.(*tl.PollResults)
	if res.TotalVoters == nil || *res.TotalVoters != 1 {
		t.Fatalf("expected TotalVoters=1, got %+v", res.TotalVoters)
	}
	votesObj, err := cliA.Invoke(&tl.MessagesGetPollVotesRequest{Peer: e2eBobPeer, Id: pollMsgID, Limit: 10})
	if err != nil {
		t.Fatalf("messages.getPollVotes: %v", err)
	}
	if votesObj.(*tl.MessagesVotesList).Count != 1 {
		t.Fatalf("expected 1 poll vote row, got %+v", votesObj)
	}
	if _, err := cliA.Invoke(&tl.MessagesAddPollAnswerRequest{
		Peer:   e2eBobPeer,
		MsgId:  pollMsgID,
		Answer: &tl.InputPollAnswer{Text: &tl.TextWithEntities{Text: "QUIC"}},
	}); err != nil {
		t.Fatalf("messages.addPollAnswer: %v", err)
	}
	if _, err := cliA.Invoke(&tl.MessagesDeletePollAnswerRequest{
		Peer:   e2eBobPeer,
		MsgId:  pollMsgID,
		Option: []byte("b"),
	}); err != nil {
		t.Fatalf("messages.deletePollAnswer: %v", err)
	}

	// 11b. Scheduled messages: schedule in future, inspect scheduled history, send now + due scheduler delivery
	schedAt := int32(time.Now().Unix()) + 60
	schedObj, err := cliA.Invoke(&tl.MessagesSendMessageRequest{
		Peer:         e2eBobPeer,
		Message:      "Future Scheduled Msg",
		RandomId:     90201,
		ScheduleDate: &schedAt,
	})
	if err != nil {
		t.Fatalf("messages.sendMessage(scheduled): %v", err)
	}
	schedID := schedObj.(*tl.Updates).Updates[0].(*tl.UpdateNewScheduledMessage).Message.(*tl.Message).Id
	schedHistObj, err := cliA.Invoke(&tl.MessagesGetScheduledHistoryRequest{Peer: e2eBobPeer})
	if err != nil {
		t.Fatalf("messages.getScheduledHistory: %v", err)
	}
	if len(schedHistObj.(*tl.MessagesMessages).Messages) != 1 {
		t.Fatalf("expected 1 scheduled message, got %d", len(schedHistObj.(*tl.MessagesMessages).Messages))
	}
	if _, err := cliA.Invoke(&tl.MessagesSendScheduledMessagesRequest{Peer: e2eBobPeer, Id: []int32{schedID}}); err != nil {
		t.Fatalf("messages.sendScheduledMessages: %v", err)
	}
	if _, err := st.SaveScheduledMessage(ctx, alice.Id, store.PeerTypeUser, bob.Id, "Due Auto Delivery!", time.Now().Add(-2*time.Second)); err != nil {
		t.Fatalf("SaveScheduledMessage due: %v", err)
	}
	router.ProcessDueScheduledMessages(ctx)
	bobHistObj, err := cliB.Invoke(&tl.MessagesGetHistoryRequest{Peer: e2eAlicePeer, Limit: 20})
	if err != nil {
		t.Fatalf("bob getHistory after scheduler: %v", err)
	}
	foundDue := false
	for _, m := range bobHistObj.(*tl.MessagesMessages).Messages {
		if msg, ok := m.(*tl.Message); ok && msg.Message == "Due Auto Delivery!" {
			foundDue = true
			break
		}
	}
	if !foundDue {
		t.Fatalf("expected due scheduled message delivered to Bob history")
	}

	// 11c. Quick Replies, Fact Check, Todo, and Real Local OpenGraph WebPage Fetch
	if _, err := cliA.Invoke(&tl.MessagesEditQuickReplyShortcutRequest{ShortcutId: 7, Shortcut: "welcome"}); err != nil {
		t.Fatalf("messages.editQuickReplyShortcut: %v", err)
	}
	qrObj, err := cliA.Invoke(&tl.MessagesGetQuickRepliesRequest{})
	if err != nil {
		t.Fatalf("messages.getQuickReplies: %v", err)
	}
	if len(qrObj.(*tl.MessagesQuickReplies).QuickReplies) == 0 {
		t.Fatalf("expected persisted quick reply")
	}
	if _, err := cliA.Invoke(&tl.MessagesEditFactCheckRequest{
		Peer:  e2eBobPeer,
		MsgId: pollMsgID,
		Text:  &tl.TextWithEntities{Text: "Verified on localhost"},
	}); err != nil {
		t.Fatalf("messages.editFactCheck: %v", err)
	}
	fcObj, err := cliA.Invoke(&tl.MessagesGetFactCheckRequest{Peer: e2eBobPeer, MsgId: []int32{pollMsgID}})
	if err != nil {
		t.Fatalf("messages.getFactCheck: %v", err)
	}
	fcVec := fcObj.(*tl.VectorObject[tl.Object])
	if len(fcVec.Items) != 1 || fcVec.Items[0].(*tl.FactCheck).Text.(*tl.TextWithEntities).Text != "Verified on localhost" {
		t.Fatalf("unexpected fact check response: %+v", fcVec)
	}
	if _, err := cliA.Invoke(&tl.MessagesAppendTodoListRequest{
		Peer:  e2eBobPeer,
		MsgId: pollMsgID,
		List:  []tl.TodoItemClass{&tl.TodoItem{Id: 1, Title: &tl.TextWithEntities{Text: "Ship client builds"}}},
	}); err != nil {
		t.Fatalf("messages.appendTodoList: %v", err)
	}
	if _, err := cliA.Invoke(&tl.MessagesToggleTodoCompletedRequest{
		Peer:      e2eBobPeer,
		MsgId:     pollMsgID,
		Completed: []int32{1},
	}); err != nil {
		t.Fatalf("messages.toggleTodoCompleted: %v", err)
	}
	ogSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, `<!doctype html><html><head>
			<meta property="og:site_name" content="MargeleT Test"/>
			<meta property="og:title" content="Live OG Preview"/>
			<meta property="og:description" content="Real HTTP OpenGraph parse"/>
		</head><body>ok</body></html>`)
	}))
	defer ogSrv.Close()
	wpObj, err := cliA.Invoke(&tl.MessagesGetWebPageRequest{Url: ogSrv.URL})
	if err != nil {
		t.Fatalf("messages.getWebPage: %v", err)
	}
	wp := wpObj.(*tl.MessagesWebPage).Webpage.(*tl.WebPage)
	if wp.Title == nil || *wp.Title != "Live OG Preview" || wp.SiteName == nil || *wp.SiteName != "MargeleT Test" {
		t.Fatalf("unexpected OpenGraph webpage: %+v", wp)
	}

	// 11d. Star Gifts Lifecycle (send -> list -> save -> upgrade -> collection -> convert) & Premium Boosts
	giftCatalog, _ := cliA.Invoke(&tl.PaymentsGetStarGiftsRequest{Hash: 0})
	giftID := giftCatalog.(*tl.PaymentsStarGifts).Gifts[0].(*tl.StarGift).Id
	sendGiftObj, err := cliA.Invoke(&tl.PaymentsSendStarsFormRequest{
		FormId: 2,
		Invoice: &tl.InputInvoiceStarGift{
			Peer:    e2eBobPeer,
			GiftId:  giftID,
			Message: &tl.TextWithEntities{Text: "Congrats!"},
		},
	})
	if err != nil {
		t.Fatalf("payments.sendStarsForm(starGift): %v", err)
	}
	sentGiftID := int64(sendGiftObj.(*tl.PaymentsPaymentResult).Updates.(*tl.Updates).Updates[0].(*tl.UpdateMessageID).Id)
	savedGiftsObj, err := cliB.Invoke(&tl.PaymentsGetSavedStarGiftsRequest{Peer: &tl.InputPeerSelf{}, Limit: 10})
	if err != nil {
		t.Fatalf("payments.getSavedStarGifts: %v", err)
	}
	if savedGiftsObj.(*tl.PaymentsSavedStarGifts).Count < 1 {
		t.Fatalf("expected Bob to have received >=1 Star Gift")
	}
	if _, err := cliB.Invoke(&tl.PaymentsSaveStarGiftRequest{Stargift: &tl.InputSavedStarGiftUser{MsgId: int32(sentGiftID)}}); err != nil {
		t.Fatalf("payments.saveStarGift: %v", err)
	}
	if _, err := cliB.Invoke(&tl.PaymentsUpgradeStarGiftRequest{Stargift: &tl.InputSavedStarGiftUser{MsgId: int32(sentGiftID)}}); err != nil {
		t.Fatalf("payments.upgradeStarGift: %v", err)
	}
	colObj, err := cliB.Invoke(&tl.PaymentsCreateStarGiftCollectionRequest{
		Peer:     &tl.InputPeerSelf{},
		Title:    "Rare",
		Stargift: []tl.InputSavedStarGiftClass{&tl.InputSavedStarGiftUser{MsgId: int32(sentGiftID)}},
	})
	if err != nil {
		t.Fatalf("payments.createStarGiftCollection: %v", err)
	}
	if colObj.(*tl.StarGiftCollection).Title != "Rare" {
		t.Fatalf("unexpected gift collection: %+v", colObj)
	}
	if _, err := cliB.Invoke(&tl.PaymentsConvertStarGiftRequest{Stargift: &tl.InputSavedStarGiftUser{MsgId: int32(sentGiftID)}}); err != nil {
		t.Fatalf("payments.convertStarGift: %v", err)
	}

	chPeer := &tl.InputPeerChannel{ChannelId: ch.Id, AccessHash: *ch.AccessHash}
	if _, err := cliA.Invoke(&tl.PremiumApplyBoostRequest{Peer: chPeer, Slots: &[]int32{1}}); err != nil {
		t.Fatalf("premium.applyBoost: %v", err)
	}
	myBoostsObj, err := cliA.Invoke(&tl.PremiumGetMyBoostsRequest{})
	if err != nil {
		t.Fatalf("premium.getMyBoosts: %v", err)
	}
	if len(myBoostsObj.(*tl.PremiumMyBoosts).MyBoosts) == 0 {
		t.Fatalf("expected active boost in getMyBoosts")
	}
	statusObj, err := cliA.Invoke(&tl.PremiumGetBoostsStatusRequest{Peer: chPeer})
	if err != nil {
		t.Fatalf("premium.getBoostsStatus: %v", err)
	}
	if statusObj.(*tl.PremiumBoostsStatus).Boosts < 1 {
		t.Fatalf("expected >=1 boost on channel, got %+v", statusObj)
	}

	// 11e. Wallet user-to-user transfer, staking, TonConnect lifecycle
	bobWBeforeObj, _ := cliB.Invoke(&tl.WalletGetStateRequest{})
	bobWBefore := bobWBeforeObj.(*tl.WalletState).Balance
	amtBuf := make([]byte, 8)
	binary.BigEndian.PutUint64(amtBuf, 250000000)
	if _, err := cliA.Invoke(&tl.WalletSendTransferRequest{
		DataNormal: amtBuf,
		UserId:     &tl.InputUser{UserId: bob.Id, AccessHash: *bob.AccessHash},
		RandomId:   90301,
	}); err != nil {
		t.Fatalf("wallet.sendTransfer: %v", err)
	}
	bobWAfterObj, _ := cliB.Invoke(&tl.WalletGetStateRequest{})
	bobWAfter := bobWAfterObj.(*tl.WalletState).Balance
	if bobWAfter != bobWBefore+250000000 {
		t.Fatalf("expected Bob TON balance %d -> %d, got %d", bobWBefore, bobWBefore+250000000, bobWAfter)
	}
	if _, err := cliA.Invoke(&tl.WalletStakeRequest{Amount: 500000000}); err != nil {
		t.Fatalf("wallet.stake: %v", err)
	}
	stakeObj, err := cliA.Invoke(&tl.WalletGetStakingInfoRequest{})
	if err != nil {
		t.Fatalf("wallet.getStakingInfo: %v", err)
	}
	if stakeObj.(*tl.WalletStakingInfo).Staked < 500000000 {
		t.Fatalf("expected staked >= 500000000, got %+v", stakeObj)
	}
	tcSessObj, err := cliA.Invoke(&tl.WalletTonConnectCreateSessionRequest{DappClientId: "dapp-1", ManifestUrl: "https://example.com/manifest.json"})
	if err != nil {
		t.Fatalf("wallet.tonConnectCreateSession: %v", err)
	}
	tcID := tcSessObj.(*tl.TonConnectSession).Id
	tcListObj, _ := cliA.Invoke(&tl.WalletTonConnectGetSessionsRequest{})
	if len(tcListObj.(*tl.WalletTonConnectSessions).Sessions) == 0 {
		t.Fatalf("expected saved TonConnect session")
	}
	if _, err := cliA.Invoke(&tl.WalletTonConnectCloseSessionRequest{SessionId: tcID}); err != nil {
		t.Fatalf("wallet.tonConnectCloseSession: %v", err)
	}

	// 11f. Account settings persistence round-trip
	if _, err := cliA.Invoke(&tl.AccountSetContactSignUpNotificationRequest{Silent: &tl.BoolTrue{}}); err != nil {
		t.Fatalf("account.setContactSignUpNotification: %v", err)
	}
	csnObj, err := cliA.Invoke(&tl.AccountGetContactSignUpNotificationRequest{})
	if err != nil {
		t.Fatalf("account.getContactSignUpNotification: %v", err)
	}
	if !tl.IsTrue(csnObj.(tl.BoolClass)) {
		t.Fatalf("expected ContactSignUpNotification=true after save")
	}
	if _, err := cliA.Invoke(&tl.AccountSetAccountTTLRequest{Ttl: &tl.AccountDaysTTL{Days: 90}}); err != nil {
		t.Fatalf("account.setAccountTTL: %v", err)
	}
	ttlObj, err := cliA.Invoke(&tl.AccountGetAccountTTLRequest{})
	if err != nil {
		t.Fatalf("account.getAccountTTL: %v", err)
	}
	if ttlObj.(*tl.AccountDaysTTL).Days != 90 {
		t.Fatalf("expected AccountTTL=90, got %+v", ttlObj)
	}
}
