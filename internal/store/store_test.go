package store

import (
	"context"
	"testing"
)

func TestStoreEmbeddedPGCore(t *testing.T) {
	tmp := t.TempDir()
	epg, err := StartEmbeddedPG(tmp)
	if err != nil {
		t.Fatalf("StartEmbeddedPG: %v", err)
	}
	defer func() { _ = epg.Stop() }()

	ctx := context.Background()
	st, err := Open(ctx, epg.DSN)
	if err != nil {
		t.Fatalf("Open store: %v", err)
	}
	defer st.Close()

	// Verify 777000 system user seeded.
	sys, err := st.GetUserByID(ctx, 777000)
	if err != nil || sys == nil || sys.FirstName != "Telegram" || !sys.IsSupport {
		t.Fatalf("system user 777000 check failed: user=%+v err=%v", sys, err)
	}

	// Save and load auth key.
	ak := make([]byte, 256)
	ak[0] = 0x55
	if err := st.SaveAuthKey(ctx, 999888, ak, 123456, nil); err != nil {
		t.Fatalf("SaveAuthKey: %v", err)
	}
	rec, err := st.GetAuthKey(ctx, 999888)
	if err != nil || rec == nil || len(rec.AuthKey) != 256 || rec.AuthKey[0] != 0x55 {
		t.Fatalf("GetAuthKey failed: rec=%+v err=%v", rec, err)
	}
	curSalt, salts, err := st.GetSalts(ctx, 999888, 4)
	if err != nil || curSalt != 123456 || len(salts) == 0 {
		t.Fatalf("GetSalts failed: cur=%d len=%d err=%v", curSalt, len(salts), err)
	}
}
