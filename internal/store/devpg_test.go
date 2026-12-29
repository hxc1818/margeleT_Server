package store

import (
	"runtime"
	"testing"
)

func TestSafePGDir(t *testing.T) {
	if !isASCII("C:\\margeleT\\data") {
		t.Fatalf("expected ASCII path to report true")
	}
	if isASCII("E:\\整合\\项目\\TelegramServer\\margeleT_Server\\data") {
		t.Fatalf("expected non-ASCII path to report false")
	}

	asciiPath := "C:\\temp\\margelet_data"
	if got := safePGDir(asciiPath); got != asciiPath {
		t.Fatalf("expected ASCII path preserved, got %q", got)
	}

	nonASCII := "E:\\整合\\项目\\TelegramServer\\margeleT_Server\\data"
	got := safePGDir(nonASCII)
	if runtime.GOOS == "windows" {
		if !isASCII(got) || got == nonASCII {
			t.Fatalf("expected deterministic ASCII path on Windows, got %q", got)
		}
		if again := safePGDir(nonASCII); again != got {
			t.Fatalf("expected deterministic mapping, got %q vs %q", again, got)
		}
	}
}
