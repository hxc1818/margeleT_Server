package session

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"sync"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/handshake"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/transport"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

// AuthKeyRecord represents stored metadata for an MTProto auth_key.
type AuthKeyRecord struct {
	AuthKeyID     int64
	AuthKey       []byte
	UserID        int64
	Layer         int32
	DeviceModel   string
	SystemVersion string
	AppVersion    string
	LangPack      string
	LangCode      string
}

// KeyStore reads and updates auth keys and server salts.
type KeyStore interface {
	handshake.AuthKeyStore
	GetAuthKey(ctx context.Context, authKeyID int64) (*AuthKeyRecord, error)
	GetSalts(ctx context.Context, authKeyID int64, limit int) (current int64, future []tl.FutureSalt, err error)
	UpdateAuthKeyMeta(ctx context.Context, authKeyID int64, layer int32, deviceModel, systemVersion, appVersion, langPack, langCode string) error
}

// PushBus allows a session to receive live server-pushed Updates for a logged-in user.
type PushBus interface {
	Subscribe(userID, authKeyID int64) (ch <-chan tl.Object, unsubscribe func())
}

// RPCError represents a structured Telegram MTProto rpc_error.
type RPCError struct {
	Code    int32
	Message string
}

func (e *RPCError) Error() string {
	return fmt.Sprintf("RPC_ERROR %d: %s", e.Code, e.Message)
}

// SessionContext carries per-connection and per-auth-key state into RPC handlers.
type SessionContext struct {
	AuthKeyID     int64
	SessionID     int64
	UserID        int64
	Layer         int32
	DeviceModel   string
	SystemVersion string
	AppVersion    string
	LangPack      string
	LangCode      string
	RemoteAddr    string

	// SetUserID updates the authenticated user for this active session and re-subscribes push updates.
	SetUserID func(userID int64)
}

// RPCHandler dispatches decoded API RPC functions.
type RPCHandler interface {
	HandleRPC(ctx context.Context, sc *SessionContext, req tl.Function) (tl.Object, error)
}

// Server accepts MTProto TCP connections and serves handshake + encrypted sessions.
type Server struct {
	handshake *handshake.Handler
	store     KeyStore
	bus       PushBus
	rpc       RPCHandler
	logger    *log.Logger
}

// NewServer constructs an MTProto session server.
func NewServer(rsaKey *crypto.ServerRSA, store KeyStore, bus PushBus, rpc RPCHandler, logger *log.Logger) *Server {
	if logger == nil {
		logger = log.Default()
	}
	return &Server{
		handshake: handshake.NewHandler(rsaKey, store),
		store:     store,
		bus:       bus,
		rpc:       rpc,
		logger:    logger,
	}
}

// ServeConn handles a single MTProto TCP connection until close or error.
func (s *Server) ServeConn(ctx context.Context, rawConn *transport.Conn) {
	defer rawConn.Close()

	var (
		mu          sync.Mutex
		authRec     *AuthKeyRecord
		currentSalt int64
		validSalts  map[int64]bool
		sessionID   int64
		hasSession  bool
		sendSeq     int32
		lastMsgID   int64

		pushMu    sync.Mutex
		unsubPush func()
		pushStop  chan struct{}
	)

	stopPush := func() {
		pushMu.Lock()
		defer pushMu.Unlock()
		if unsubPush != nil {
			unsubPush()
			unsubPush = nil
		}
		if pushStop != nil {
			close(pushStop)
			pushStop = nil
		}
	}
	defer stopPush()

	nextMsgID := func(isResponse bool) int64 {
		now := time.Now().Unix() << 32
		mod := int64(3) // server-initiated
		if isResponse {
			mod = 1 // response to client RPC
		}
		id := (now &^ 3) | mod
		if id <= lastMsgID {
			id = lastMsgID + 4
			id = (id &^ 3) | mod
		}
		lastMsgID = id
		return id
	}

	sendEncrypted := func(obj tl.Object, contentRelated bool, isResponse bool) error {
		payload, err := tl.Marshal(obj)
		if err != nil {
			return err
		}
		// Gzip large responses (> 1024 bytes) unless already gzip/container.
		if len(payload) > 1024 && obj.TypeID() != tl.GzipPackedID {
			if res, ok := obj.(*tl.RPCResult); ok {
				if gzBytes, err := tl.Marshal(&tl.GzipPacked{Inner: res.Result}); err == nil && len(gzBytes)+12 < len(payload) {
					wrapped := &tl.RPCResult{ReqMsgID: res.ReqMsgID, Result: &tl.GzipPacked{Inner: res.Result}}
					if p2, err := tl.Marshal(wrapped); err == nil {
						payload = p2
					}
				}
			}
		}

		mu.Lock()
		if authRec == nil {
			mu.Unlock()
			return fmt.Errorf("session: cannot send encrypted before auth_key loaded")
		}
		seqNo := sendSeq * 2
		if contentRelated {
			seqNo = sendSeq*2 + 1
			sendSeq++
		}
		msgID := nextMsgID(isResponse)
		salt := currentSalt
		sid := sessionID
		key := authRec.AuthKey
		mu.Unlock()

		var padRand [64]byte
		_, _ = rand.Read(padRand[:])
		pkt, err := crypto.EncryptMessage(key, salt, sid, msgID, seqNo, payload, true, padRand[:])
		if err != nil {
			return err
		}
		return rawConn.WritePacket(pkt)
	}

	startPush := func(userID, authKeyID int64) {
		stopPush()
		if s.bus == nil || (userID == 0 && authKeyID == 0) {
			return
		}
		ch, unsub := s.bus.Subscribe(userID, authKeyID)
		stop := make(chan struct{})
		pushMu.Lock()
		unsubPush = unsub
		pushStop = stop
		pushMu.Unlock()

		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case <-stop:
					return
				case obj, ok := <-ch:
					if !ok {
						return
					}
					if err := sendEncrypted(obj, true, false); err != nil {
						return
					}
				}
			}
		}()
	}

	for {
		if ctx.Err() != nil {
			return
		}
		pkt, err := rawConn.ReadPacket()
		if err != nil {
			if err != io.EOF {
				s.logger.Printf("mtproto read error (%v): %v", rawConn.RemoteAddr(), err)
			}
			return
		}
		if len(pkt) == 4 {
			// Quick-ack / keepalive / nop from client.
			continue
		}
		if len(pkt) < 8 {
			s.logger.Printf("mtproto short packet (%d) from %v", len(pkt), rawConn.RemoteAddr())
			return
		}

		authKeyID := int64(binary.LittleEndian.Uint64(pkt[0:8]))
		if authKeyID == 0 {
			respPkt, err := s.handshake.HandlePacket(ctx, pkt)
			if err != nil {
				s.logger.Printf("mtproto handshake error (%v): %v", rawConn.RemoteAddr(), err)
				return
			}
			if len(respPkt) > 0 {
				if err := rawConn.WritePacket(respPkt); err != nil {
					return
				}
			}
			continue
		}

		mu.Lock()
		needLoad := authRec == nil || authRec.AuthKeyID != authKeyID
		mu.Unlock()
		if needLoad {
			rec, err := s.store.GetAuthKey(ctx, authKeyID)
			if err != nil || rec == nil || len(rec.AuthKey) != 256 {
				_ = rawConn.WriteQuickError(-404)
				return
			}
			curSalt, futureSalts, err := s.store.GetSalts(ctx, authKeyID, 8)
			if err != nil {
				_ = rawConn.WriteQuickError(-404)
				return
			}
			saltMap := map[int64]bool{curSalt: true}
			for _, fs := range futureSalts {
				saltMap[fs.Salt] = true
			}
			mu.Lock()
			authRec = rec
			currentSalt = curSalt
			validSalts = saltMap
			mu.Unlock()
			startPush(rec.UserID, rec.AuthKeyID)
		}

		mu.Lock()
		key := authRec.AuthKey
		mu.Unlock()

		env, err := crypto.DecryptMessage(key, pkt, false)
		if err != nil {
			s.logger.Printf("mtproto decrypt error (%v): %v", rawConn.RemoteAddr(), err)
			return
		}

		mu.Lock()
		isNewSession := !hasSession || sessionID != env.SessionID
		if isNewSession {
			sessionID = env.SessionID
			hasSession = true
			sendSeq = 0
		}
		saltOK := validSalts[env.Salt]
		expectedSalt := currentSalt
		recSnapshot := *authRec
		mu.Unlock()

		if isNewSession {
			var uniq [8]byte
			_, _ = rand.Read(uniq[:])
			_ = sendEncrypted(&tl.NewSessionCreated{
				FirstMsgId: env.MsgID,
				UniqueId:   int64(binary.LittleEndian.Uint64(uniq[:])),
				ServerSalt: expectedSalt,
			}, true, false)
		}

		if !saltOK {
			_ = sendEncrypted(&tl.BadServerSalt{
				BadMsgId:      env.MsgID,
				BadMsgSeqno:   env.SeqNo,
				ErrorCode:     48,
				NewServerSalt: expectedSalt,
			}, false, false)
			continue
		}

		sc := &SessionContext{
			AuthKeyID:     recSnapshot.AuthKeyID,
			SessionID:     env.SessionID,
			UserID:        recSnapshot.UserID,
			Layer:         recSnapshot.Layer,
			DeviceModel:   recSnapshot.DeviceModel,
			SystemVersion: recSnapshot.SystemVersion,
			AppVersion:    recSnapshot.AppVersion,
			LangPack:      recSnapshot.LangPack,
			LangCode:      recSnapshot.LangCode,
			RemoteAddr:    rawConn.RemoteAddr().String(),
		}
		sc.SetUserID = func(uid int64) {
			mu.Lock()
			if authRec != nil {
				authRec.UserID = uid
			}
			mu.Unlock()
			sc.UserID = uid
			startPush(uid, recSnapshot.AuthKeyID)
		}

		s.handleEnvelope(ctx, sc, env.MsgID, env.Payload, sendEncrypted, func(layer int32, dm, sv, av, lp, lc string) {
			mu.Lock()
			if authRec != nil {
				if layer > 0 {
					authRec.Layer = layer
				}
				if dm != "" {
					authRec.DeviceModel = dm
					authRec.SystemVersion = sv
					authRec.AppVersion = av
					authRec.LangPack = lp
					authRec.LangCode = lc
				}
			}
			mu.Unlock()
			_ = s.store.UpdateAuthKeyMeta(ctx, recSnapshot.AuthKeyID, layer, dm, sv, av, lp, lc)
		})
	}
}

func (s *Server) handleEnvelope(
	ctx context.Context,
	sc *SessionContext,
	msgID int64,
	payload []byte,
	sendEncrypted func(obj tl.Object, contentRelated bool, isResponse bool) error,
	onMeta func(layer int32, dm, sv, av, lp, lc string),
) {
	obj, err := tl.Unmarshal(payload)
	if err != nil {
		s.logger.Printf("mtproto decode inner payload failed (auth=%d): %v", sc.AuthKeyID, err)
		if msgID != 0 && sendEncrypted != nil {
			_ = sendEncrypted(&tl.RPCResult{
				ReqMsgID: msgID,
				Result:   &tl.RpcError{ErrorCode: 400, ErrorMessage: "METHOD_INVALID"},
			}, true, true)
		}
		return
	}
	s.dispatchObject(ctx, sc, msgID, obj, sendEncrypted, onMeta)
}

func (s *Server) dispatchObject(
	ctx context.Context,
	sc *SessionContext,
	msgID int64,
	obj tl.Object,
	sendEncrypted func(obj tl.Object, contentRelated bool, isResponse bool) error,
	onMeta func(layer int32, dm, sv, av, lp, lc string),
) {
	switch v := obj.(type) {
	case *tl.MsgContainer:
		for _, m := range v.Messages {
			s.dispatchObject(ctx, sc, m.MsgID, m.Body, sendEncrypted, onMeta)
		}
	case *tl.MsgCopy:
		s.dispatchObject(ctx, sc, v.OrigMessage.MsgID, v.OrigMessage.Body, sendEncrypted, onMeta)
	case *tl.GzipPacked:
		if v.Inner != nil {
			s.dispatchObject(ctx, sc, msgID, v.Inner, sendEncrypted, onMeta)
		}
	case *tl.MsgsAck:
		// Client acknowledged messages; nothing to send back.
	case *tl.PingRequest:
		_ = sendEncrypted(&tl.Pong{MsgId: msgID, PingId: v.PingId}, false, true)
	case *tl.PingDelayDisconnectRequest:
		_ = sendEncrypted(&tl.Pong{MsgId: msgID, PingId: v.PingId}, false, true)
	case *tl.GetFutureSaltsRequest:
		_, salts, err := s.store.GetSalts(ctx, sc.AuthKeyID, int(v.Num))
		if err == nil {
			_ = sendEncrypted(&tl.FutureSalts{
				ReqMsgId: msgID,
				Now:      int32(time.Now().Unix()),
				Salts:    salts,
			}, false, true)
		}
	case *tl.DestroySessionRequest:
		if v.SessionId == sc.SessionID {
			_ = sendEncrypted(&tl.DestroySessionNone{SessionId: v.SessionId}, false, true)
		} else {
			_ = sendEncrypted(&tl.DestroySessionOk{SessionId: v.SessionId}, false, true)
		}
	case *tl.RpcDropAnswerRequest:
		_ = sendEncrypted(&tl.RpcAnswerUnknown{}, false, true)
	case *tl.MsgsStateReq:
		info := make([]byte, len(v.MsgIds))
		_ = sendEncrypted(&tl.MsgsStateInfo{ReqMsgId: msgID, Info: string(info)}, false, true)
	case *tl.MsgResendReq:
		// Nothing cached to resend.
	case *tl.HttpWait:
		// TCP session doesn't block on http_wait.

	default:
		// Unwrap API-level invoke* wrappers while preserving the outer msgID!
		inner := unwrapInvokeWrappers(sc, obj, onMeta)
		fn, ok := inner.(tl.Function)
		if !ok {
			s.logger.Printf("mtproto unhandled non-function object %T (0x%08x)", inner, inner.TypeID())
			return
		}
		if s.rpc == nil {
			_ = sendEncrypted(&tl.RPCResult{
				ReqMsgID: msgID,
				Result:   &tl.RpcError{ErrorCode: 501, ErrorMessage: "RPC_ROUTER_UNCONFIGURED"},
			}, true, true)
			return
		}
		res, rpcErr := s.rpc.HandleRPC(ctx, sc, fn)
		if rpcErr != nil {
			code := int32(400)
			msg := rpcErr.Error()
			if re, ok := rpcErr.(*RPCError); ok {
				code = re.Code
				msg = re.Message
			}
			_ = sendEncrypted(&tl.RPCResult{
				ReqMsgID: msgID,
				Result:   &tl.RpcError{ErrorCode: code, ErrorMessage: msg},
			}, true, true)
			return
		}
		_ = sendEncrypted(&tl.RPCResult{
			ReqMsgID: msgID,
			Result:   res,
		}, true, true)
	}
}

func unwrapInvokeWrappers(sc *SessionContext, obj tl.Object, onMeta func(layer int32, dm, sv, av, lp, lc string)) tl.Object {
	for {
		switch w := obj.(type) {
		case *tl.InvokeWithLayerRequest:
			sc.Layer = w.Layer
			onMeta(w.Layer, "", "", "", "", "")
			obj = w.Query
		case *tl.InitConnectionRequest:
			sc.DeviceModel = w.DeviceModel
			sc.SystemVersion = w.SystemVersion
			sc.AppVersion = w.AppVersion
			sc.LangPack = w.LangPack
			sc.LangCode = w.LangCode
			onMeta(0, w.DeviceModel, w.SystemVersion, w.AppVersion, w.LangPack, w.LangCode)
			obj = w.Query
		case *tl.InvokeWithoutUpdatesRequest:
			obj = w.Query
		case *tl.InvokeAfterMsgRequest:
			obj = w.Query
		case *tl.InvokeAfterMsgsRequest:
			obj = w.Query
		case *tl.InvokeWithMessagesRangeRequest:
			obj = w.Query
		case *tl.InvokeWithTakeoutRequest:
			obj = w.Query
		case *tl.InvokeWithBusinessConnectionRequest:
			obj = w.Query
		case *tl.InvokeWithGooglePlayIntegrityRequest:
			obj = w.Query
		case *tl.InvokeWithApnsSecretRequest:
			obj = w.Query
		case *tl.InvokeWithReCaptchaRequest:
			obj = w.Query
		case *tl.GzipPacked:
			if w.Inner == nil {
				return obj
			}
			obj = w.Inner
		default:
			return obj
		}
	}
}
