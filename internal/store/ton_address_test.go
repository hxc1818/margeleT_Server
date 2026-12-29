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

	rawAddr := FormatTONAddressRaw(1000002)
	if !strings.HasPrefix(rawAddr, "0:") || len(rawAddr) != 66 {
		t.Fatalf("unexpected raw TON address %q", rawAddr)
	}
	eqAddr := FormatTONAddressBounceable("margelet-pool")
	if !strings.HasPrefix(eqAddr, "EQ") || len(eqAddr) != 48 {
		t.Fatalf("unexpected EQ bounceable address %q", eqAddr)
	}

	normRaw, normUQ, ok := NormalizeTONAddress(rawAddr)
	if !ok || normRaw != rawAddr || normUQ != addr {
		t.Fatalf("NormalizeTONAddress(raw) got ok=%v raw=%q uq=%q", ok, normRaw, normUQ)
	}
	// Flipping bounceable tag from 0x51 ('UQ') -> 0x11 ('EQ') preserves canonical checksum & normalizes back to same UQ.
	normRaw2, normUQ2, ok2 := NormalizeTONAddress(eqAddr)
	if !ok2 || !strings.HasPrefix(normRaw2, "0:") || !strings.HasPrefix(normUQ2, "UQ") {
		t.Fatalf("NormalizeTONAddress(EQ) got ok=%v raw=%q uq=%q", ok2, normRaw2, normUQ2)
	}
	if _, _, badOK := NormalizeTONAddress("UQ_invalid_checksum_000"); badOK {
		t.Fatalf("expected invalid checksum TON address to fail normalization")
	}

	boc := BuildTestTransferBOC(addr, 2_500_000_000)
	destUQ, amt, hashHex, bocOK := ParseTONTransferBOC(boc)
	if !bocOK || destUQ != addr || amt != 2_500_000_000 || len(hashHex) != 64 {
		t.Fatalf("ParseTONTransferBOC mismatch: ok=%v dest=%q amt=%d hash=%q", bocOK, destUQ, amt, hashHex)
	}
}
