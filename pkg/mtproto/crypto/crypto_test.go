package crypto

import (
	"bytes"
	"crypto/rand"
	"testing"

	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func TestIGERoundTrip(t *testing.T) {
	key := make([]byte, 32)
	iv := make([]byte, 32)
	plain := make([]byte, 64)
	for i := range key {
		key[i] = byte(i + 1)
		iv[i] = byte(0x80 + i)
	}
	for i := range plain {
		plain[i] = byte(i * 3)
	}
	ct, err := EncryptIGE(key, iv, plain)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(ct, plain) {
		t.Fatal("ciphertext equals plaintext")
	}
	pt, err := DecryptIGE(key, iv, ct)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pt, plain) {
		t.Fatalf("IGE round-trip mismatch:\ngot:  %x\nwant: %x", pt, plain)
	}
}

func TestRSAPadRoundTrip(t *testing.T) {
	rsaKey, err := GenerateRSA2048()
	if err != nil {
		t.Fatal(err)
	}
	if rsaKey.Fingerprint == 0 {
		t.Fatal("expected non-zero RSA fingerprint")
	}
	payload := []byte("hello-mtproto2-rsa-pad-test-payload-0123456789")
	ct, err := RSAPadEncrypt(&rsaKey.Private.PublicKey, payload)
	if err != nil {
		t.Fatal(err)
	}
	ptWithPad, err := rsaKey.RSAPadDecrypt(ct)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(ptWithPad, payload) {
		t.Fatalf("RSAPad decrypted prefix mismatch: %x", ptWithPad[:len(payload)])
	}
}

func TestMTProto2KDFRoundTrip(t *testing.T) {
	authKey := make([]byte, 256)
	if _, err := rand.Read(authKey); err != nil {
		t.Fatal(err)
	}
	padRand := make([]byte, 64)
	if _, err := rand.Read(padRand); err != nil {
		t.Fatal(err)
	}

	payload := []byte{0x78, 0x97, 0x46, 0x60, 1, 2, 3, 4}
	// Client -> Server (fromServer = false)
	pkt, err := EncryptMessage(authKey, 111, 222, 333, 1, payload, false, padRand)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := DecryptMessage(authKey, pkt, false)
	if err != nil {
		t.Fatal(err)
	}
	if dec.Salt != 111 || dec.SessionID != 222 || dec.MsgID != 333 || dec.SeqNo != 1 || !bytes.Equal(dec.Payload, payload) {
		t.Fatalf("client->server envelope mismatch: %+v", dec)
	}
	// Wrong direction must fail msg_key check
	if _, err := DecryptMessage(authKey, pkt, true); err == nil {
		t.Fatal("expected wrong direction decryption to fail")
	}
}

func TestDHFullExchange(t *testing.T) {
	pq, p, q, err := GeneratePQ()
	if err != nil {
		t.Fatal(err)
	}
	fp, fq, err := FactorPQ(pq)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(fp, p) || !bytes.Equal(fq, q) {
		t.Fatalf("PQ factorization mismatch: got (%x,%x) want (%x,%x)", fp, fq, p, q)
	}

	a, ga, err := GenerateDHKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	b, gb, err := GenerateDHKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	s1, err := ComputeDHSharedKey(a, gb)
	if err != nil {
		t.Fatal(err)
	}
	s2, err := ComputeDHSharedKey(b, ga)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(s1, s2) {
		t.Fatal("DH shared secrets do not match")
	}
	if AuthKeyID(s1) == 0 {
		t.Fatal("unexpected zero auth_key_id")
	}
	_ = tl.Layer
}
