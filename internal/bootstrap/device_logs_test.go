package bootstrap

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDeviceLogRequestUploadFlow(t *testing.T) {
	mgr := newDeviceLogManager(t.TempDir(), "secret-token")
	mgr.pollWait = 2 * time.Second
	mux := http.NewServeMux()
	mgr.Mount(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	type pollResult struct {
		status int
		body   map[string]any
		err    error
	}
	pollCh := make(chan pollResult, 1)
	go func() {
		u := srv.URL + "/margelet/log/poll?device=dev-1&name=Pixel&model=Pixel8&pkg=com.margelet.messenger&ver=1.0"
		resp, err := http.Get(u)
		if err != nil {
			pollCh <- pollResult{err: err}
			return
		}
		defer resp.Body.Close()
		var body map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&body)
		pollCh <- pollResult{status: resp.StatusCode, body: body}
	}()

	// Wait until the device has registered by polling the admin device list.
	var devices []DeviceLogDevice
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/margelet/admin/devices", nil)
		req.Header.Set("X-Margelet-Admin-Token", "secret-token")
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			var out struct {
				Devices []DeviceLogDevice `json:"devices"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&out)
			resp.Body.Close()
			if len(out.Devices) == 1 {
				devices = out.Devices
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(devices) != 1 || devices[0].ID != "dev-1" {
		t.Fatalf("device did not register: %+v", devices)
	}
	if devices[0].Name != "Pixel" || devices[0].Package != "com.margelet.messenger" {
		t.Fatalf("unexpected device metadata: %+v", devices[0])
	}

	// Admin requests logs for the device; the long poll should wake immediately.
	body := bytes.NewBufferString(`{"device":"dev-1","message":"please upload logs"}`)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/margelet/admin/request-logs", body)
	req.Header.Set("X-Margelet-Admin-Token", "secret-token")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request-logs: %v", err)
	}
	var created struct {
		OK       bool               `json:"ok"`
		Requests []DeviceLogRequest `json:"requests"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !created.OK || len(created.Requests) != 1 {
		t.Fatalf("unexpected request-logs response: status=%d body=%+v", resp.StatusCode, created)
	}
	reqID := created.Requests[0].ID
	if reqID == "" || created.Requests[0].Message != "please upload logs" {
		t.Fatalf("unexpected created request: %+v", created.Requests[0])
	}

	select {
	case res := <-pollCh:
		if res.err != nil {
			t.Fatalf("poll failed: %v", res.err)
		}
		if res.status != http.StatusOK {
			t.Fatalf("poll status = %d", res.status)
		}
		raw, _ := json.Marshal(res.body["request"])
		var got DeviceLogRequest
		_ = json.Unmarshal(raw, &got)
		if got.ID != reqID || got.Status != "delivered" {
			t.Fatalf("poll delivered unexpected request: %+v", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for long poll to deliver request")
	}

	// Client uploads logs.
	upload := strings.Repeat("log line\n", 100)
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/margelet/log/upload?device=dev-1&request_id="+url.QueryEscape(reqID), strings.NewReader(upload))
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	var up struct {
		OK      bool             `json:"ok"`
		Request DeviceLogRequest `json:"request"`
		LogFile string           `json:"log_file"`
		Bytes   int              `json:"bytes"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&up)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !up.OK || up.Request.Status != "uploaded" {
		t.Fatalf("unexpected upload response: status=%d body=%+v", resp.StatusCode, up)
	}
	if up.Bytes != len(upload) || up.LogFile == "" {
		t.Fatalf("unexpected upload metadata: %+v", up)
	}
	stored, err := os.ReadFile(filepath.Join(mgr.dataDir, filepath.FromSlash(up.LogFile)))
	if err != nil {
		t.Fatalf("read stored log: %v", err)
	}
	if string(stored) != upload {
		t.Fatalf("stored log content mismatch")
	}

	// Devices list should reflect uploaded request.
	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/margelet/admin/devices", nil)
	req.Header.Set("X-Margelet-Admin-Token", "secret-token")
	resp, _ = http.DefaultClient.Do(req)
	var devOut struct {
		Devices []DeviceLogDevice `json:"devices"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&devOut)
	resp.Body.Close()
	if len(devOut.Devices) != 1 || devOut.Devices[0].LastRequestStatus != "uploaded" || devOut.Devices[0].LastLogFile != up.LogFile {
		t.Fatalf("device list not updated: %+v", devOut.Devices)
	}

	// Empty poll returns request=null after the wait window.
	mgr.pollWait = 100 * time.Millisecond
	start := time.Now()
	resp, err = http.Get(srv.URL + "/margelet/log/poll?device=dev-1")
	if err != nil {
		t.Fatalf("empty poll: %v", err)
	}
	var empty struct {
		Request *DeviceLogRequest `json:"request"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&empty)
	resp.Body.Close()
	if empty.Request != nil {
		t.Fatalf("expected empty poll, got %+v", empty.Request)
	}
	if time.Since(start) < 50*time.Millisecond {
		t.Fatalf("empty poll returned too quickly: %v", time.Since(start))
	}
}

func TestDeviceLogDenyAndAdminAuth(t *testing.T) {
	mgr := newDeviceLogManager(t.TempDir(), "admin-secret")
	mgr.pollWait = 2 * time.Second
	mux := http.NewServeMux()
	mgr.Mount(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Missing/wrong admin token.
	for _, tok := range []string{"", "wrong"} {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/margelet/admin/devices", nil)
		if tok != "" {
			req.Header.Set("X-Margelet-Admin-Token", tok)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("token %q: status=%d, want 403", tok, resp.StatusCode)
		}
	}
	// Invalid device id.
	resp, err := http.Get(srv.URL + "/margelet/log/poll?device=bad%20id")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid device id status=%d", resp.StatusCode)
	}
	// Unknown device request 404.
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/margelet/admin/request-logs?device=unknown", nil)
	req.Header.Set("X-Margelet-Admin-Token", "admin-secret")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown device status=%d", resp.StatusCode)
	}

	// Poll in background, create request, receive it, then deny.
	pollCh := make(chan DeviceLogRequest, 1)
	go func() {
		resp, err := http.Get(srv.URL + "/margelet/log/poll?device=dev-deny")
		if err != nil {
			return
		}
		defer resp.Body.Close()
		var out struct {
			Request *DeviceLogRequest `json:"request"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		if out.Request != nil {
			pollCh <- *out.Request
		}
	}()
	time.Sleep(80 * time.Millisecond)

	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/margelet/admin/request-logs?device=dev-deny", nil)
	req.Header.Set("X-Margelet-Admin-Token", "admin-secret")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var created struct {
		Requests []DeviceLogRequest `json:"requests"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	if len(created.Requests) != 1 {
		t.Fatalf("expected 1 request, got %+v", created)
	}
	var delivered DeviceLogRequest
	select {
	case delivered = <-pollCh:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for delivered request")
	}
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/margelet/log/decision?device=dev-deny&request_id="+url.QueryEscape(delivered.ID)+"&allow=0", nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var denied struct {
		Request DeviceLogRequest `json:"request"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&denied)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || denied.Request.Status != "denied" || denied.Request.CompletedAt == nil {
		t.Fatalf("unexpected deny response: status=%d body=%+v", resp.StatusCode, denied)
	}
}
