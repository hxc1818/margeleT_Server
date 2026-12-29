package transport

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"net"
	"testing"
)

func TestAllTransportModesRoundTrip(t *testing.T) {
	cases := []struct {
		name       string
		mode       Mode
		obfuscated bool
	}{
		{"Abridged", ModeAbridged, false},
		{"Intermediate", ModeIntermediate, false},
		{"PaddedIntermediate", ModePaddedIntermediate, false},
		{"Full", ModeFull, false},
		{"Obfuscated2_Abridged", ModeAbridged, true},
		{"Obfuscated2_Intermediate", ModeIntermediate, true},
		{"Obfuscated2_PaddedIntermediate", ModePaddedIntermediate, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cRaw, sRaw := net.Pipe()
			defer cRaw.Close()
			defer sRaw.Close()

			// Test an encrypted-shaped packet (auth_key_id != 0, 24 + 32 = 56 bytes) and an unencrypted-shaped packet.
			pkt1 := make([]byte, 24+32)
			pkt1[0] = 0x11
			_, _ = rand.Read(pkt1[1:])

			pkt2 := make([]byte, 20+16)
			// auth_key_id = 0, msgLen = 16
			pkt2[16] = 16

			done := make(chan error, 1)
			go func() {
				srvConn, err := AcceptServerConn(sRaw)
				if err != nil {
					done <- fmt.Errorf("accept: %w", err)
					return
				}
				if srvConn.Mode() != tc.mode || srvConn.Obfuscated() != tc.obfuscated {
					done <- fmt.Errorf("negotiated mode=%v obf=%v, want mode=%v obf=%v", srvConn.Mode(), srvConn.Obfuscated(), tc.mode, tc.obfuscated)
					return
				}
				p1, err := srvConn.ReadPacket()
				if err != nil {
					done <- err
					return
				}
				if !bytes.Equal(p1, pkt1) {
					done <- fmt.Errorf("pkt1 mismatch")
					return
				}
				if err := srvConn.WritePacket(pkt1); err != nil {
					done <- err
					return
				}
				p2, err := srvConn.ReadPacket()
				if err != nil {
					done <- err
					return
				}
				if !bytes.Equal(p2, pkt2) {
					done <- fmt.Errorf("pkt2 mismatch")
					return
				}
				done <- srvConn.WritePacket(pkt2)
			}()

			cliConn, err := DialClientConn(cRaw, tc.mode, tc.obfuscated, 2)
			if err != nil {
				t.Fatalf("dial: %v", err)
			}
			if err := cliConn.WritePacket(pkt1); err != nil {
				t.Fatal(err)
			}
			got1, err := cliConn.ReadPacket()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got1, pkt1) {
				t.Fatalf("client pkt1 mismatch")
			}
			if err := cliConn.WritePacket(pkt2); err != nil {
				t.Fatal(err)
			}
			got2, err := cliConn.ReadPacket()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got2, pkt2) {
				t.Fatalf("client pkt2 mismatch")
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
}
