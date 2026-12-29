package rpc

import "testing"

func TestRPCCoverageReport(t *testing.T) {
	r := NewRouter(nil, nil, nil, nil, nil, nil)
	cov := r.Coverage()
	if cov.Total != 913 {
		t.Fatalf("expected 913 total Layer 237 methods, got %d", cov.Total)
	}
	if cov.Implemented < 95 {
		t.Fatalf("expected at least 95 M1 implemented RPC methods, got %d", cov.Implemented)
	}
	t.Logf("M1 RPC coverage: %d / %d (%.1f%%)", cov.Implemented, cov.Total, float64(cov.Implemented)*100/float64(cov.Total))
}
