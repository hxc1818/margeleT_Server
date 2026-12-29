package calls

import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/binary"
	"net"
	"testing"
	"time"
)

func TestSTUNBindingAndTURNAllocateRelay(t *testing.T) {
	srv, err := StartSTUNTURN("127.0.0.1:0", "127.0.0.1")
	if err != nil {
		t.Fatalf("StartSTUNTURN: %v", err)
	}
	defer srv.Close()

	srvAddr, err := net.ResolveUDPAddr("udp4", "127.0.0.1:"+itoa(srv.Port()))
	if err != nil {
		t.Fatal(err)
	}
	cli, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	_ = cli.SetDeadline(time.Now().Add(3 * time.Second))

	// 1. STUN Binding Request
	tx1 := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	bindReq := buildSTUNMessage(stunBindingRequest, tx1, nil, nil)
	if _, err := cli.WriteToUDP(bindReq, srvAddr); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 2048)
	n, _, err := cli.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("STUN binding read: %v", err)
	}
	if binary.BigEndian.Uint16(buf[0:2]) != stunBindingSuccess {
		t.Fatalf("expected Binding Success (0x0101), got 0x%04x", binary.BigEndian.Uint16(buf[0:2]))
	}
	bindAttrs, _ := parseSTUNAttrs(buf[20:n])
	mapped, ok := decodeXorAddressAttr(bindAttrs[attrXorMappedAddress], tx1)
	if !ok || mapped.Port != cli.LocalAddr().(*net.UDPAddr).Port {
		t.Fatalf("unexpected XOR-MAPPED-ADDRESS: ok=%v mapped=%v wantPort=%d", ok, mapped, cli.LocalAddr().(*net.UDPAddr).Port)
	}

	// 2. Register TURN call credentials & trigger 401 challenge
	user, pass := srv.RegisterCallCredentials(77)
	tx2 := []byte{2, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	unauthAlloc := buildSTUNMessage(turnAllocateRequest, tx2, []stunAttr{
		{typ: attrRequestedTransport, val: []byte{17, 0, 0, 0}},
	}, nil)
	if _, err := cli.WriteToUDP(unauthAlloc, srvAddr); err != nil {
		t.Fatal(err)
	}
	n, _, err = cli.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("TURN 401 read: %v", err)
	}
	if binary.BigEndian.Uint16(buf[0:2]) != turnAllocateError {
		t.Fatalf("expected Allocate Error (0x0113), got 0x%04x", binary.BigEndian.Uint16(buf[0:2]))
	}
	errAttrs, _ := parseSTUNAttrs(buf[20:n])
	realm := string(errAttrs[attrRealm])
	nonce := errAttrs[attrNonce]
	if realm != turnRealm || len(nonce) == 0 {
		t.Fatalf("expected realm=%q and non-empty nonce, got %q / %x", turnRealm, realm, nonce)
	}

	// 3. Authenticated TURN Allocate with MESSAGE-INTEGRITY
	keySum := md5.Sum([]byte(user + ":" + realm + ":" + pass))
	tx3 := []byte{3, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	authAlloc := buildSTUNMessage(turnAllocateRequest, tx3, []stunAttr{
		{typ: attrUsername, val: []byte(user)},
		{typ: attrRealm, val: []byte(realm)},
		{typ: attrNonce, val: nonce},
		{typ: attrRequestedTransport, val: []byte{17, 0, 0, 0}},
	}, keySum[:])
	if _, err := cli.WriteToUDP(authAlloc, srvAddr); err != nil {
		t.Fatal(err)
	}
	n, _, err = cli.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("TURN auth allocate read: %v", err)
	}
	if binary.BigEndian.Uint16(buf[0:2]) != turnAllocateSuccess {
		t.Fatalf("expected Allocate Success (0x0103), got 0x%04x", binary.BigEndian.Uint16(buf[0:2]))
	}
	allocAttrs, miPos := parseSTUNAttrs(buf[20:n])
	if miPos < 0 || len(allocAttrs[attrMessageIntegrity]) != 20 {
		t.Fatalf("missing MESSAGE-INTEGRITY on Allocate Success")
	}
	// Verify server HMAC matches
	signedCopy := make([]byte, miPos)
	copy(signedCopy, buf[:miPos])
	binary.BigEndian.PutUint16(signedCopy[2:4], uint16((miPos+24)-20))
	mac := hmac.New(sha1.New, keySum[:])
	mac.Write(signedCopy)
	if !bytes.Equal(mac.Sum(nil), allocAttrs[attrMessageIntegrity]) {
		t.Fatalf("server MESSAGE-INTEGRITY verification failed")
	}
	relayed, ok := decodeXorAddressAttr(allocAttrs[attrXorRelayedAddress], tx3)
	if !ok || relayed.Port <= 0 {
		t.Fatalf("missing valid XOR-RELAYED-ADDRESS: %v", relayed)
	}

	// 4. CreatePermission + Send Indication -> external peer receives relayed UDP -> peer replies -> Data Indication back
	peer, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	_ = peer.SetDeadline(time.Now().Add(3 * time.Second))
	peerAddr := peer.LocalAddr().(*net.UDPAddr)

	tx4 := []byte{4, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	permReq := buildSTUNMessage(turnCreatePermRequest, tx4, []stunAttr{
		encodeXorAddressAttr(attrXorPeerAddress, peerAddr, tx4),
		{typ: attrUsername, val: []byte(user)},
		{typ: attrRealm, val: []byte(realm)},
		{typ: attrNonce, val: nonce},
	}, keySum[:])
	if _, err := cli.WriteToUDP(permReq, srvAddr); err != nil {
		t.Fatal(err)
	}
	if _, _, err := cli.ReadFromUDP(buf); err != nil {
		t.Fatalf("CreatePermission read: %v", err)
	}

	tx5 := []byte{5, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	sendInd := buildSTUNMessage(turnSendIndication, tx5, []stunAttr{
		encodeXorAddressAttr(attrXorPeerAddress, peerAddr, tx5),
		{typ: attrData, val: []byte("hello-turn-relay")},
	}, nil)
	if _, err := cli.WriteToUDP(sendInd, srvAddr); err != nil {
		t.Fatal(err)
	}

	pBuf := make([]byte, 2048)
	pn, _, err := peer.ReadFromUDP(pBuf)
	if err != nil || string(pBuf[:pn]) != "hello-turn-relay" {
		t.Fatalf("peer relay read got %q err=%v", string(pBuf[:pn]), err)
	}

	if _, err := peer.WriteToUDP([]byte("pong-from-peer"), relayed); err != nil {
		t.Fatal(err)
	}
	n, _, err = cli.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("client Data Indication read: %v", err)
	}
	if binary.BigEndian.Uint16(buf[0:2]) != turnDataIndication {
		t.Fatalf("expected Data Indication (0x0017), got 0x%04x", binary.BigEndian.Uint16(buf[0:2]))
	}
	indAttrs, _ := parseSTUNAttrs(buf[20:n])
	if string(indAttrs[attrData]) != "pong-from-peer" {
		t.Fatalf("unexpected relayed data: %q", string(indAttrs[attrData]))
	}
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
