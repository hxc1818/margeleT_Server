package handshake

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/binary"
	"testing"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

type memAuthStore struct {
	authKeyID int64
	authKey   []byte
	salt      int64
}

func (m *memAuthStore) SaveAuthKey(_ context.Context, authKeyID int64, authKey []byte, initialSalt int64, _ *time.Time) error {
	m.authKeyID = authKeyID
	m.authKey = append([]byte(nil), authKey...)
	m.salt = initialSalt
	return nil
}

func wrapUnencrypted(obj tl.Object) []byte {
	body, err := tl.Marshal(obj)
	if err != nil {
		panic(err)
	}
	out := make([]byte, 20+len(body))
	binary.LittleEndian.PutUint64(out[8:16], uint64((time.Now().Unix()<<32)&^3))
	binary.LittleEndian.PutUint32(out[16:20], uint32(len(body)))
	copy(out[20:], body)
	return out
}

func unwrapUnencrypted(t *testing.T, pkt []byte) tl.Object {
	t.Helper()
	if len(pkt) < 20 {
		t.Fatalf("short unencrypted packet: %d", len(pkt))
	}
	msgLen := int(binary.LittleEndian.Uint32(pkt[16:20]))
	obj, err := tl.Unmarshal(pkt[20 : 20+msgLen])
	if err != nil {
		t.Fatalf("unmarshal unencrypted response: %v", err)
	}
	return obj
}

func TestHandshakeFullRoundTrip(t *testing.T) {
	rsaKey, err := crypto.GenerateRSA2048()
	if err != nil {
		t.Fatal(err)
	}
	store := &memAuthStore{}
	h := NewHandler(rsaKey, store)
	ctx := context.Background()

	var nonce [16]byte
	_, _ = rand.Read(nonce[:])

	// 1. req_pq_multi
	resPkt, err := h.HandlePacket(ctx, wrapUnencrypted(&tl.ReqPqMultiRequest{Nonce: nonce}))
	if err != nil {
		t.Fatal(err)
	}
	resPQ := unwrapUnencrypted(t, resPkt).(*tl.ResPQ)
	if resPQ.Nonce != nonce || len(resPQ.ServerPublicKeyFingerprints) != 1 || resPQ.ServerPublicKeyFingerprints[0] != rsaKey.Fingerprint {
		t.Fatalf("unexpected ResPQ: %+v", resPQ)
	}

	// 2. factor pq and send req_DH_params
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
		Dc:          2,
	})
	if err != nil {
		t.Fatal(err)
	}
	encData, err := crypto.RSAPadEncrypt(&rsaKey.Private.PublicKey, innerPQ)
	if err != nil {
		t.Fatal(err)
	}

	dhPkt, err := h.HandlePacket(ctx, wrapUnencrypted(&tl.ReqDHParamsRequest{
		Nonce:                nonce,
		ServerNonce:          resPQ.ServerNonce,
		P:                    string(p),
		Q:                    string(q),
		PublicKeyFingerprint: rsaKey.Fingerprint,
		EncryptedData:        string(encData),
	}))
	if err != nil {
		t.Fatal(err)
	}
	dhRes := unwrapUnencrypted(t, dhPkt).(*tl.ServerDHParamsOk)

	// 3. decrypt ServerDHInnerData and send set_client_DH_params
	tmpKey, tmpIV := crypto.DeriveTmpAESKeyIV(newNonce, resPQ.ServerNonce)
	plainAnswer, err := crypto.DecryptIGE(tmpKey[:], tmpIV[:], []byte(dhRes.EncryptedAnswer))
	if err != nil {
		t.Fatal(err)
	}
	innerObj, err := tl.Unmarshal(plainAnswer[20:])
	if err != nil {
		t.Fatal(err)
	}
	srvDH := innerObj.(*tl.ServerDHInnerData)

	bPriv, gb, err := crypto.GenerateDHKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	clientAuthKey, err := crypto.ComputeDHSharedKey(bPriv, []byte(srvDH.GA))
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

	genPkt, err := h.HandlePacket(ctx, wrapUnencrypted(&tl.SetClientDHParamsRequest{
		Nonce:         nonce,
		ServerNonce:   resPQ.ServerNonce,
		EncryptedData: string(encClientDH),
	}))
	if err != nil {
		t.Fatal(err)
	}
	okGen := unwrapUnencrypted(t, genPkt).(*tl.DhGenOk)
	wantHash1 := crypto.ComputeNewNonceHash(newNonce, 1, clientAuthKey)
	if okGen.NewNonceHash1 != wantHash1 {
		t.Fatalf("new_nonce_hash1 mismatch")
	}
	if !bytes.Equal(store.authKey, clientAuthKey) {
		t.Fatalf("server and client auth_key mismatch")
	}
	if store.authKeyID != crypto.AuthKeyID(clientAuthKey) {
		t.Fatalf("auth_key_id mismatch")
	}
}

func TestHandshakeIgnoresUnencryptedMsgsAck(t *testing.T) {
	rsaKey, err := crypto.GenerateRSA2048()
	if err != nil {
		t.Fatal(err)
	}
	store := &memAuthStore{}
	h := NewHandler(rsaKey, store)
	ctx := context.Background()

	// Real mobile tgnet sends unencrypted msgs_ack during/around DH handshake.
	ackResp, err := h.HandlePacket(ctx, wrapUnencrypted(&tl.MsgsAck{MsgIds: []int64{12345}}))
	if err != nil {
		t.Fatalf("unexpected error on unencrypted MsgsAck: %v", err)
	}
	if ackResp != nil {
		t.Fatalf("expected nil response for unencrypted MsgsAck, got %d bytes", len(ackResp))
	}

	// Ensure interleaving MsgsAck between ReqPqMulti and ReqDHParams still completes cleanly.
	var nonce [16]byte
	_, _ = rand.Read(nonce[:])
	resPkt, err := h.HandlePacket(ctx, wrapUnencrypted(&tl.ReqPqMultiRequest{Nonce: nonce}))
	if err != nil {
		t.Fatal(err)
	}
	resPQ := unwrapUnencrypted(t, resPkt).(*tl.ResPQ)

	if ackResp, err := h.HandlePacket(ctx, wrapUnencrypted(&tl.MsgsAck{MsgIds: []int64{int64(resPQ.ServerNonce[0])}})); err != nil || ackResp != nil {
		t.Fatalf("expected (nil, nil) on interleaved MsgsAck, got (%v, %v)", ackResp, err)
	}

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
		Dc:          2,
	})
	if err != nil {
		t.Fatal(err)
	}
	encData, err := crypto.RSAPadEncrypt(&rsaKey.Private.PublicKey, innerPQ)
	if err != nil {
		t.Fatal(err)
	}
	dhPkt, err := h.HandlePacket(ctx, wrapUnencrypted(&tl.ReqDHParamsRequest{
		Nonce:                nonce,
		ServerNonce:          resPQ.ServerNonce,
		P:                    string(p),
		Q:                    string(q),
		PublicKeyFingerprint: rsaKey.Fingerprint,
		EncryptedData:        string(encData),
	}))
	if err != nil {
		t.Fatal(err)
	}
	_ = unwrapUnencrypted(t, dhPkt).(*tl.ServerDHParamsOk)
}
