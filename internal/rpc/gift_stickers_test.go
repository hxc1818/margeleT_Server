package rpc

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGiftStickerWebPValid(t *testing.T) {
	dumpDir := t.TempDir()
	for giftID := int64(5001); giftID <= 5008; giftID++ {
		data := starGiftStickerBytes(giftID + 9000000)
		if len(data) < 30 {
			t.Fatalf("gift %d WebP too short: %d bytes", giftID, len(data))
		}
		if string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" || string(data[12:16]) != "VP8L" {
			t.Fatalf("gift %d invalid WebP header: %x", giftID, data[:16])
		}
		riffSize := binary.LittleEndian.Uint32(data[4:8])
		if int(riffSize)+8 != len(data) {
			t.Fatalf("gift %d RIFF size mismatch: header=%d len=%d", giftID, riffSize+8, len(data))
		}
		if data[20] != 0x2f {
			t.Fatalf("gift %d invalid VP8L signature byte: 0x%02x", giftID, data[20])
		}
		if err := os.WriteFile(filepath.Join(dumpDir, string(rune('a'+giftID-5001))+".webp"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(starGiftStickerBytes(9005001), starGiftStickerBytes(9005001)) {
		t.Fatalf("cached gift sticker mismatch")
	}
	if py, err := exec.LookPath("python"); err == nil {
		verifyPy := filepath.Join(dumpDir, "verify.py")
		const script = "import glob, sys\nfrom PIL import Image\nfiles = sorted(glob.glob(sys.argv[1] + '/*.webp'))\nassert len(files) == 8, f'expected 8 webp files, got {len(files)}'\nfor f in files:\n    im = Image.open(f)\n    im.load()\n    assert im.size == (64, 64), f'{f} size {im.size}'\n    assert im.mode == 'RGBA', f'{f} mode {im.mode}'\n"
		if err := os.WriteFile(verifyPy, []byte(script), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, perr := exec.Command(py, verifyPy, dumpDir).CombinedOutput(); perr != nil {
			// Ignore only if Pillow isn't installed in CI; if PIL fails on decoding, fail test.
			if bytes.Contains(out, []byte("PIL")) && !bytes.Contains(out, []byte("No module named")) {
				t.Fatalf("PIL failed to decode generated WebP: %v\n%s", perr, string(out))
			}
			if !bytes.Contains(out, []byte("No module named")) {
				t.Fatalf("python WebP verification failed: %v\n%s", perr, string(out))
			}
		}
	}
}
