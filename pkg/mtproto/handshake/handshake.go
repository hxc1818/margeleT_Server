package handshake

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"sync"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

// AuthKeyStore persists newly created MTProto auth keys and initial server salts.
type AuthKeyStore interface {
	SaveAuthKey(ctx context.Context, authKeyID int64, authKey []byte, initialSalt int64, tempExpiresAt *time.Time) error
}

type pendingPQ struct {
	nonce       [16]byte
	serverNonce [16]byte
	pq          []byte
	p           []byte
	q           []byte
	createdAt   time.Time
}

type pendingDH struct {
	nonce       [16]byte
	serverNonce [16]byte
	newNonce    [32]byte
	tmpKey      [32]byte
	tmpIV       [32]byte
	a           []byte
	ga          []byte
	expiresIn   int32
	createdAt   time.Time
}

// Handler handles unencrypted (auth_key_id == 0) MTProto DH handshake packets.
type Handler struct {
	rsa   *crypto.ServerRSA
	store AuthKeyStore

	mu      sync.Mutex
	pqState map[[16]byte]*pendingPQ
	dhState map[[16]byte]*pendingDH
	lastID  int64
}

// NewHandler creates a DH handshake handler using the given server RSA key and AuthKeyStore.
func NewHandler(rsaKey *crypto.ServerRSA, store AuthKeyStore) *Handler {
	return &Handler{
		rsa:     rsaKey,
		store:   store,
		pqState: make(map[[16]byte]*pendingPQ),
		dhState: make(map[[16]byte]*pendingDH),
	}
}

// HandlePacket parses an unencrypted packet (auth_key_id == 0) and returns the framed unencrypted response packet.
func (h *Handler) HandlePacket(ctx context.Context, pkt []byte) ([]byte, error) {
	if len(pkt) < 20 {
		return nil, fmt.Errorf("handshake: packet too short (%d)", len(pkt))
	}
	authKeyID := binary.LittleEndian.Uint64(pkt[0:8])
	if authKeyID != 0 {
		return nil, fmt.Errorf("handshake: expected auth_key_id=0, got %d", authKeyID)
	}
	reqMsgID := int64(binary.LittleEndian.Uint64(pkt[8:16]))
	msgLen := int(binary.LittleEndian.Uint32(pkt[16:20]))
	if msgLen < 4 || 20+msgLen > len(pkt) {
		return nil, fmt.Errorf("handshake: invalid unencrypted msg_len %d (pkt=%d)", msgLen, len(pkt))
	}
	_ = reqMsgID

	obj, err := tl.Unmarshal(pkt[20 : 20+msgLen])
	if err != nil {
		return nil, fmt.Errorf("handshake: decode request: %w", err)
	}

	var resp tl.Object
	switch req := obj.(type) {
	case *tl.ReqPqRequest:
		resp, err = h.onReqPQ(req.Nonce)
	case *tl.ReqPqMultiRequest:
		resp, err = h.onReqPQ(req.Nonce)
	case *tl.ReqDHParamsRequest:
		resp, err = h.onReqDHParams(req)
	case *tl.SetClientDHParamsRequest:
		resp, err = h.onSetClientDHParams(ctx, req)
	case *tl.MsgsAck:
		return nil, nil
	default:
		return nil, fmt.Errorf("handshake: unexpected unencrypted object %T (0x%08x)", obj, obj.TypeID())
	}
	if err != nil || resp == nil {
		return nil, err
	}

	body, err := tl.Marshal(resp)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 20+len(body))
	// auth_key_id = 0
	binary.LittleEndian.PutUint64(out[8:16], uint64(h.nextUnencryptedMsgID()))
	binary.LittleEndian.PutUint32(out[16:20], uint32(len(body)))
	copy(out[20:], body)
	return out, nil
}

func (h *Handler) nextUnencryptedMsgID() int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now().Unix() << 32
	id := (now &^ 3) | 1
	if id <= h.lastID {
		id = h.lastID + 4
	}
	h.lastID = id
	return id
}

func (h *Handler) onReqPQ(nonce [16]byte) (tl.Object, error) {
	pq, p, q, err := crypto.GeneratePQ()
	if err != nil {
		return nil, err
	}
	var serverNonce [16]byte
	if _, err := rand.Read(serverNonce[:]); err != nil {
		return nil, err
	}

	h.mu.Lock()
	h.pruneLocked()
	h.pqState[serverNonce] = &pendingPQ{
		nonce:       nonce,
		serverNonce: serverNonce,
		pq:          pq,
		p:           p,
		q:           q,
		createdAt:   time.Now(),
	}
	h.mu.Unlock()

	return &tl.ResPQ{
		Nonce:                       nonce,
		ServerNonce:                 serverNonce,
		Pq:                          string(pq),
		ServerPublicKeyFingerprints: []int64{h.rsa.Fingerprint},
	}, nil
}

func (h *Handler) onReqDHParams(req *tl.ReqDHParamsRequest) (tl.Object, error) {
	h.mu.Lock()
	st, ok := h.pqState[req.ServerNonce]
	if ok {
		delete(h.pqState, req.ServerNonce)
	}
	h.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("handshake: unknown server_nonce in req_DH_params")
	}
	if st.nonce != req.Nonce {
		return nil, fmt.Errorf("handshake: nonce mismatch in req_DH_params")
	}
	if req.PublicKeyFingerprint != h.rsa.Fingerprint {
		return nil, fmt.Errorf("handshake: unknown rsa fingerprint %d (want %d)", req.PublicKeyFingerprint, h.rsa.Fingerprint)
	}
	if !bytes.Equal([]byte(req.P), st.p) || !bytes.Equal([]byte(req.Q), st.q) {
		return nil, fmt.Errorf("handshake: p/q mismatch in req_DH_params")
	}

	plainWithPad, err := h.rsa.RSAPadDecrypt([]byte(req.EncryptedData))
	if err != nil {
		return nil, fmt.Errorf("handshake: rsa decrypt failed: %w", err)
	}
	// Decode boxed P_Q_inner_data from the prefix of plainWithPad (random padding follows).
	b := tl.NewBufferFromBytes(plainWithPad)
	innerObj, err := tl.DecodeObject(b)
	if err != nil {
		return nil, fmt.Errorf("handshake: decode p_q_inner_data: %w", err)
	}

	var innerPQ, innerP, innerQ string
	var innerNonce, innerServerNonce [16]byte
	var newNonce [32]byte
	var expiresIn int32

	switch v := innerObj.(type) {
	case *tl.PQInnerData:
		innerPQ, innerP, innerQ = v.Pq, v.P, v.Q
		innerNonce, innerServerNonce, newNonce = v.Nonce, v.ServerNonce, v.NewNonce
	case *tl.PQInnerDataDc:
		innerPQ, innerP, innerQ = v.Pq, v.P, v.Q
		innerNonce, innerServerNonce, newNonce = v.Nonce, v.ServerNonce, v.NewNonce
	case *tl.PQInnerDataTemp:
		innerPQ, innerP, innerQ = v.Pq, v.P, v.Q
		innerNonce, innerServerNonce, newNonce = v.Nonce, v.ServerNonce, v.NewNonce
		expiresIn = v.ExpiresIn
	case *tl.PQInnerDataTempDc:
		innerPQ, innerP, innerQ = v.Pq, v.P, v.Q
		innerNonce, innerServerNonce, newNonce = v.Nonce, v.ServerNonce, v.NewNonce
		expiresIn = v.ExpiresIn
	default:
		return nil, fmt.Errorf("handshake: unexpected inner type %T", innerObj)
	}

	if innerNonce != req.Nonce || innerServerNonce != req.ServerNonce ||
		!bytes.Equal([]byte(innerPQ), st.pq) ||
		!bytes.Equal([]byte(innerP), st.p) ||
		!bytes.Equal([]byte(innerQ), st.q) {
		return nil, fmt.Errorf("handshake: p_q_inner_data field mismatch")
	}

	a, ga, err := crypto.GenerateDHKeyPair()
	if err != nil {
		return nil, err
	}
	tmpKey, tmpIV := crypto.DeriveTmpAESKeyIV(newNonce, req.ServerNonce)

	dhInner := &tl.ServerDHInnerData{
		Nonce:       req.Nonce,
		ServerNonce: req.ServerNonce,
		G:           crypto.TelegramDHGenerator,
		DhPrime:     string(crypto.TelegramGoodPrimeBytes),
		GA:          string(ga),
		ServerTime:  int32(time.Now().Unix()),
	}
	dhBytes, err := tl.Marshal(dhInner)
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum(dhBytes)
	raw := make([]byte, 20+len(dhBytes))
	copy(raw[:20], sum[:])
	copy(raw[20:], dhBytes)
	if rem := len(raw) % 16; rem != 0 {
		pad := make([]byte, 16-rem)
		_, _ = rand.Read(pad)
		raw = append(raw, pad...)
	}
	encAnswer, err := crypto.EncryptIGE(tmpKey[:], tmpIV[:], raw)
	if err != nil {
		return nil, err
	}

	h.mu.Lock()
	h.dhState[req.ServerNonce] = &pendingDH{
		nonce:       req.Nonce,
		serverNonce: req.ServerNonce,
		newNonce:    newNonce,
		tmpKey:      tmpKey,
		tmpIV:       tmpIV,
		a:           a,
		ga:          ga,
		expiresIn:   expiresIn,
		createdAt:   time.Now(),
	}
	h.mu.Unlock()

	return &tl.ServerDHParamsOk{
		Nonce:           req.Nonce,
		ServerNonce:     req.ServerNonce,
		EncryptedAnswer: string(encAnswer),
	}, nil
}

func (h *Handler) onSetClientDHParams(ctx context.Context, req *tl.SetClientDHParamsRequest) (tl.Object, error) {
	h.mu.Lock()
	st, ok := h.dhState[req.ServerNonce]
	if ok {
		delete(h.dhState, req.ServerNonce)
	}
	h.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("handshake: unknown server_nonce in set_client_DH_params")
	}
	if st.nonce != req.Nonce {
		return nil, fmt.Errorf("handshake: nonce mismatch in set_client_DH_params")
	}

	plain, err := crypto.DecryptIGE(st.tmpKey[:], st.tmpIV[:], []byte(req.EncryptedData))
	if err != nil {
		return nil, fmt.Errorf("handshake: decrypt client_DH_inner_data: %w", err)
	}
	if len(plain) < 24 {
		return nil, fmt.Errorf("handshake: client_DH_inner_data too short")
	}
	gotHash := plain[:20]
	b := tl.NewBufferFromBytes(plain[20:])
	obj, err := tl.DecodeObject(b)
	if err != nil {
		return nil, fmt.Errorf("handshake: decode client_DH_inner_data: %w", err)
	}
	clientDH, ok := obj.(*tl.ClientDHInnerData)
	if !ok {
		return nil, fmt.Errorf("handshake: expected ClientDHInnerData, got %T", obj)
	}
	// Verify SHA1 of exact marshaled ClientDHInnerData prefix.
	exactLen := b.Offset()
	wantHash := sha1.Sum(plain[20 : 20+exactLen])
	if !bytes.Equal(gotHash, wantHash[:]) {
		return nil, fmt.Errorf("handshake: client_DH_inner_data sha1 mismatch")
	}
	if clientDH.Nonce != req.Nonce || clientDH.ServerNonce != req.ServerNonce {
		return nil, fmt.Errorf("handshake: client_DH_inner_data nonce mismatch")
	}

	authKey, err := crypto.ComputeDHSharedKey(st.a, []byte(clientDH.GB))
	if err != nil {
		hash3 := crypto.ComputeNewNonceHash(st.newNonce, 3, make([]byte, 256))
		return &tl.DhGenFail{
			Nonce:         req.Nonce,
			ServerNonce:   req.ServerNonce,
			NewNonceHash3: hash3,
		}, nil
	}

	authKeyID := crypto.AuthKeyID(authKey)
	initialSalt := crypto.InitialServerSalt(st.newNonce, st.serverNonce)

	var tempExpiresAt *time.Time
	if st.expiresIn > 0 {
		t := time.Now().Add(time.Duration(st.expiresIn) * time.Second)
		tempExpiresAt = &t
	}
	if h.store != nil {
		if err := h.store.SaveAuthKey(ctx, authKeyID, authKey, initialSalt, tempExpiresAt); err != nil {
			return nil, fmt.Errorf("handshake: save auth key: %w", err)
		}
	}

	hash1 := crypto.ComputeNewNonceHash(st.newNonce, 1, authKey)
	return &tl.DhGenOk{
		Nonce:         req.Nonce,
		ServerNonce:   req.ServerNonce,
		NewNonceHash1: hash1,
	}, nil
}

func (h *Handler) pruneLocked() {
	cutoff := time.Now().Add(-5 * time.Minute)
	for k, v := range h.pqState {
		if v.createdAt.Before(cutoff) {
			delete(h.pqState, k)
		}
	}
	for k, v := range h.dhState {
		if v.createdAt.Before(cutoff) {
			delete(h.dhState, k)
		}
	}
}
