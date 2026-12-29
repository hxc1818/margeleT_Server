package store

import (
	"encoding/base64"
	"encoding/binary"
	"strings"
	"testing"
)

func TestFormatTONAddress(t *testing.T) {
	addr := FormatTONAddress(1000002)
	if len(addr) != 48 {
		t.Fatalf("expected 48-char TON address, got %d (%q)", len(addr), addr)
	}
	if !strings.HasPrefix(addr, "UQ") {
		t.Fatalf("expected non-bounceable UQ prefix, got %q", addr)
	}
	raw, err := base64.RawURLEncoding.DecodeString(addr)
	if err != nil {
		t.Fatalf("invalid base64url: %v", err)
	}
	if len(raw) != 36 {
		t.Fatalf("expected 36 decoded bytes, got %d", len(raw))
	}
	if raw[0] != 0x51 || raw[1] != 0x00 {
		t.Fatalf("unexpected tag/workchain: 0x%02x 0x%02x", raw[0], raw[1])
	}
	gotCRC := binary.BigEndian.Uint16(raw[34:36])
	wantCRC := crc16CCITT(raw[:34])
	if gotCRC != wantCRC {
		t.Fatalf("CRC16 mismatch: got 0x%04x, want 0x%04x", gotCRC, wantCRC)
	}
	pub := FormatTONPublicKey(1000002)
	if len(pub) != 32 || isAllZero(pub) {
		t.Fatalf("expected non-zero 32-byte Ed25519 pubkey, got len=%d", len(pub))
	}
}
