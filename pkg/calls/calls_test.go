package calls

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
)

func TestReflectorBidirectionalRelay(t *testing.T) {
	ref, err := StartReflector("127.0.0.1:0")
	if err != nil {
		t.Fatalf("StartReflector: %v", err)
	}
	defer ref.Close()

	tagA, tagB, err := ref.RegisterCall()
	if err != nil {
		t.Fatalf("RegisterCall: %v", err)
	}

	serverAddr, _ := net.ResolveUDPAddr("udp4", fmt.Sprintf("127.0.0.1:%d", ref.Port()))
	connA, err := net.DialUDP("udp4", nil, serverAddr)
	if err != nil {
		t.Fatalf("dial A: %v", err)
	}
	defer connA.Close()

	connB, err := net.DialUDP("udp4", nil, serverAddr)
	if err != nil {
		t.Fatalf("dial B: %v", err)
	}
	defer connB.Close()

	// Both legs send an initial hello packet with their own peer_tag so reflector learns both endpoints.
	pktAHello := append(tagA[:], []byte("hello-a")...)
	pktBHello := append(tagB[:], []byte("hello-b")...)
	if _, err := connB.Write(pktBHello); err != nil {
		t.Fatal(err)
	}
	time.Sleep(25 * time.Millisecond)
	if _, err := connA.Write(pktAHello); err != nil {
		t.Fatal(err)
	}

	_ = connB.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 256)
	n, err := connB.Read(buf)
	if err != nil {
		t.Fatalf("read on B: %v", err)
	}
	if !bytes.Equal(buf[:16], tagB[:]) || string(buf[16:n]) != "hello-a" {
		t.Fatalf("unexpected relayed packet on B: %x %q", buf[:16], string(buf[16:n]))
	}
}

func TestSFUWebRTCOfferAnswer(t *testing.T) {
	sfu := NewSFU()
	room := sfu.GetOrCreateRoom(1001, 2002, "Voice Chat", true)
	defer sfu.CloseRoom(1001)

	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatalf("client PeerConnection: %v", err)
	}
	defer pc.Close()

	if _, err := pc.CreateDataChannel("media", nil); err != nil {
		t.Fatalf("CreateDataChannel: %v", err)
	}
	offer, err := pc.CreateOffer(nil)
	if err != nil {
		t.Fatalf("CreateOffer: %v", err)
	}
	if err := pc.SetLocalDescription(offer); err != nil {
		t.Fatalf("SetLocalDescription: %v", err)
	}

	offerJSON, _ := json.Marshal(map[string]string{
		"type": offer.Type.String(),
		"sdp":  offer.SDP,
	})
	ansJSON, err := room.NegotiateParticipant(42, 90001, string(offerJSON))
	if err != nil {
		t.Fatalf("NegotiateParticipant: %v", err)
	}

	var parsed struct {
		Type   string `json:"type"`
		SDP    string `json:"sdp"`
		CallID int64  `json:"callId"`
	}
	if err := json.Unmarshal([]byte(ansJSON), &parsed); err != nil {
		t.Fatalf("unmarshal answer: %v", err)
	}
	if parsed.Type != "answer" || parsed.SDP == "" || parsed.CallID != 1001 {
		t.Fatalf("unexpected answer: %+v", parsed)
	}
}
