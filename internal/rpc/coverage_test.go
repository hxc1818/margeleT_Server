package rpc

import (
	"sort"
	"testing"
)

func TestRPCCoverageReport(t *testing.T) {
	r := NewRouter(nil, nil, nil, nil, nil, nil)
	cov := r.Coverage()
	if cov.Total != 913 {
		t.Fatalf("expected 913 total Layer 237 methods, got %d", cov.Total)
	}

	keys := make([]string, 0, len(cov.ByNamespace))
	for k := range cov.ByNamespace {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		p := cov.ByNamespace[k]
		t.Logf("  %-14s %3d / %3d", k, p[0], p[1])
	}
	t.Logf("TOTAL RPC coverage: %d / %d (%.1f%%)", cov.Implemented, cov.Total, float64(cov.Implemented)*100/float64(cov.Total))

	stageAFull := []string{
		"root", "channels", "stories", "stickers", "chatlists", "folders",
		"communities", "ephemeral", "stats", "feed", "help", "contacts",
		"auth", "users", "photos", "upload", "updates", "langpack",
	}
	for _, ns := range stageAFull {
		p := cov.ByNamespace[ns]
		if p[0] != p[1] {
			t.Fatalf("namespace %s incomplete: %d / %d", ns, p[0], p[1])
		}
	}
	if cov.Implemented < 344 {
		t.Fatalf("expected >= 344 implemented RPCs after Stage A, got %d", cov.Implemented)
	}
}
