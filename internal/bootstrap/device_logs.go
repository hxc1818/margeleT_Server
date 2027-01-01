package bootstrap

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	deviceLogPollWait      = 25 * time.Second
	deviceLogMaxUpload     = 16 << 20 // 16 MiB
	deviceLogOnlineWindow  = 75 * time.Second
	deviceLogMaxMessageLen = 500
)

var deviceLogIDPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

// DeviceLogDevice describes a client that is polling the Margelet log request channel.
type DeviceLogDevice struct {
	ID                string    `json:"id"`
	Name              string    `json:"name,omitempty"`
	Model             string    `json:"model,omitempty"`
	Package           string    `json:"package,omitempty"`
	Version           string    `json:"version,omitempty"`
	RemoteAddr        string    `json:"remote_addr,omitempty"`
	FirstSeen         time.Time `json:"first_seen"`
	LastSeen          time.Time `json:"last_seen"`
	PollCount         int64     `json:"poll_count"`
	Online            bool      `json:"online"`
	PendingRequests   int       `json:"pending_requests"`
	LastRequestStatus string    `json:"last_request_status,omitempty"`
	LastLogFile       string    `json:"last_log_file,omitempty"`
}

// DeviceLogRequest is a server-initiated request asking a connected device to upload its logs.
type DeviceLogRequest struct {
	ID          string     `json:"id"`
	DeviceID    string     `json:"device_id"`
	Message     string     `json:"message"`
	Status      string     `json:"status"` // pending, delivered, approved, uploaded, denied
	CreatedAt   time.Time  `json:"created_at"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	LogFile     string     `json:"log_file,omitempty"`
	Bytes       int        `json:"bytes,omitempty"`
}

// DeviceLogManager delivers log-upload requests to connected clients over a long-poll
// channel and stores uploaded diagnostic logs under <dataDir>/device-logs.
type DeviceLogManager struct {
	mu         sync.Mutex
	dataDir    string
	adminToken string
	devices    map[string]*DeviceLogDevice
	requests   map[string]*DeviceLogRequest
	pending    map[string][]string
	notify     chan struct{}
	now        func() time.Time
	pollWait   time.Duration
}

// NewDeviceLogManager creates a manager and persists its admin token in <dataDir>/admin_token.txt.
func NewDeviceLogManager(dataDir string) *DeviceLogManager {
	return newDeviceLogManager(dataDir, os.Getenv("MARGELET_ADMIN_TOKEN"))
}

func newDeviceLogManager(dataDir, adminToken string) *DeviceLogManager {
	abs, err := filepath.Abs(dataDir)
	if err != nil {
		abs = dataDir
	}
	_ = os.MkdirAll(abs, 0o755)
	adminToken = strings.TrimSpace(adminToken)
	if adminToken == "" {
		tokenPath := filepath.Join(abs, "admin_token.txt")
		if raw, err := os.ReadFile(tokenPath); err == nil {
			adminToken = strings.TrimSpace(string(raw))
		}
		if adminToken == "" {
			adminToken = randomToken(24)
		}
	}
	if adminToken != "" {
		_ = os.WriteFile(filepath.Join(abs, "admin_token.txt"), []byte(adminToken+"\n"), 0o600)
	}
	return &DeviceLogManager{
		dataDir:    abs,
		adminToken: adminToken,
		devices:    make(map[string]*DeviceLogDevice),
		requests:   make(map[string]*DeviceLogRequest),
		pending:    make(map[string][]string),
		notify:     make(chan struct{}),
		now:        time.Now,
		pollWait:   deviceLogPollWait,
	}
}

// MountDeviceLogs registers device log polling, upload, and admin endpoints on mux.
func MountDeviceLogs(mux *http.ServeMux, dataDir string) *DeviceLogManager {
	m := NewDeviceLogManager(dataDir)
	m.Mount(mux)
	return m
}

// Mount attaches the manager's HTTP handlers to mux.
func (m *DeviceLogManager) Mount(mux *http.ServeMux) {
	mux.HandleFunc("/margelet/log/poll", m.handlePoll)
	mux.HandleFunc("/margelet/log/decision", m.handleDecision)
	mux.HandleFunc("/margelet/log/upload", m.handleUpload)
	mux.HandleFunc("/margelet/admin/devices", m.handleAdminDevices)
	mux.HandleFunc("/margelet/admin/request-logs", m.handleAdminRequestLogs)
	mux.HandleFunc("/margelet/admin/requests", m.handleAdminRequests)
}

// AdminToken returns the token required by the /margelet/admin/* endpoints.
func (m *DeviceLogManager) AdminToken() string {
	return m.adminToken
}

func (m *DeviceLogManager) checkAdmin(w http.ResponseWriter, r *http.Request) bool {
	tok := strings.TrimSpace(r.Header.Get("X-Margelet-Admin-Token"))
	if tok == "" {
		tok = strings.TrimSpace(r.URL.Query().Get("token"))
	}
	if m.adminToken == "" || subtle.ConstantTimeCompare([]byte(tok), []byte(m.adminToken)) != 1 {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "forbidden"})
		return false
	}
	return true
}

func (m *DeviceLogManager) handlePoll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	q := r.URL.Query()
	deviceID := strings.TrimSpace(q.Get("device"))
	if !deviceLogIDPattern.MatchString(deviceID) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid device id"})
		return
	}

	m.mu.Lock()
	now := m.now()
	dev := m.devices[deviceID]
	if dev == nil {
		dev = &DeviceLogDevice{ID: deviceID, FirstSeen: now}
		m.devices[deviceID] = dev
	}
	if v := strings.TrimSpace(q.Get("name")); v != "" {
		dev.Name = truncateString(v, 128)
	}
	if v := strings.TrimSpace(q.Get("model")); v != "" {
		dev.Model = truncateString(v, 128)
	}
	if v := strings.TrimSpace(q.Get("pkg")); v != "" {
		dev.Package = truncateString(v, 160)
	}
	if v := strings.TrimSpace(q.Get("ver")); v != "" {
		dev.Version = truncateString(v, 64)
	}
	if v := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); v != "" {
		dev.RemoteAddr = truncateString(strings.Split(v, ",")[0], 128)
	} else {
		dev.RemoteAddr = truncateString(r.RemoteAddr, 128)
	}
	dev.LastSeen = now
	dev.PollCount++
	if req, ok := m.popPendingLocked(deviceID); ok {
		m.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"request": req})
		return
	}
	deadline := now.Add(m.pollWait)

	for {
		waitCh := m.notify
		remaining := deadline.Sub(m.now())
		m.mu.Unlock()
		if remaining <= 0 {
			writeJSON(w, http.StatusOK, map[string]any{"request": nil})
			return
		}
		timer := time.NewTimer(remaining)
		select {
		case <-waitCh:
			timer.Stop()
		case <-r.Context().Done():
			timer.Stop()
			return
		case <-timer.C:
			writeJSON(w, http.StatusOK, map[string]any{"request": nil})
			return
		}
		m.mu.Lock()
		if req, ok := m.popPendingLocked(deviceID); ok {
			if dev := m.devices[deviceID]; dev != nil {
				dev.LastSeen = m.now()
			}
			m.mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"request": req})
			return
		}
		if m.now().After(deadline) {
			m.mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"request": nil})
			return
		}
	}
}

func (m *DeviceLogManager) popPendingLocked(deviceID string) (*DeviceLogRequest, bool) {
	queue := m.pending[deviceID]
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		req := m.requests[id]
		if req == nil {
			continue
		}
		m.pending[deviceID] = queue
		if len(queue) == 0 {
			delete(m.pending, deviceID)
		}
		now := m.now()
		req.Status = "delivered"
		req.DeliveredAt = &now
		out := *req
		return &out, true
	}
	return nil, false
}

func (m *DeviceLogManager) handleDecision(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	q := r.URL.Query()
	deviceID := strings.TrimSpace(q.Get("device"))
	requestID := strings.TrimSpace(q.Get("request_id"))
	allow := strings.TrimSpace(q.Get("allow"))
	if !deviceLogIDPattern.MatchString(deviceID) || requestID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid device or request id"})
		return
	}
	m.mu.Lock()
	req := m.requests[requestID]
	if req == nil || req.DeviceID != deviceID {
		m.mu.Unlock()
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "request not found"})
		return
	}
	now := m.now()
	switch allow {
	case "0", "false", "deny":
		if req.Status != "uploaded" {
			req.Status = "denied"
			req.CompletedAt = &now
		}
	case "1", "true", "allow":
		if req.Status == "delivered" || req.Status == "pending" {
			req.Status = "approved"
		}
	default:
		m.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid allow value"})
		return
	}
	out := *req
	m.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"request": out})
}

func (m *DeviceLogManager) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	q := r.URL.Query()
	deviceID := strings.TrimSpace(q.Get("device"))
	requestID := strings.TrimSpace(q.Get("request_id"))
	if !deviceLogIDPattern.MatchString(deviceID) || requestID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid device or request id"})
		return
	}
	m.mu.Lock()
	req := m.requests[requestID]
	if req == nil || req.DeviceID != deviceID {
		m.mu.Unlock()
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "request not found"})
		return
	}
	m.mu.Unlock()

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, deviceLogMaxUpload))
	if err != nil {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": "log upload too large"})
		return
	}
	if len(body) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "empty log upload"})
		return
	}

	safeReqID := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, requestID)
	relDir := filepath.Join("device-logs", deviceID)
	absDir := filepath.Join(m.dataDir, relDir)
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "cannot create log directory"})
		return
	}
	now := m.now()
	fname := fmt.Sprintf("%s_%s.log", now.UTC().Format("20060102-150405"), safeReqID)
	absPath := filepath.Join(absDir, fname)
	if err := os.WriteFile(absPath, body, 0o600); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "cannot store log upload"})
		return
	}
	relPath := filepath.ToSlash(filepath.Join(relDir, fname))

	m.mu.Lock()
	if req = m.requests[requestID]; req != nil {
		req.Status = "uploaded"
		req.CompletedAt = &now
		req.LogFile = relPath
		req.Bytes = len(body)
	}
	if dev := m.devices[deviceID]; dev != nil {
		dev.LastLogFile = relPath
	}
	out := DeviceLogRequest{}
	if req != nil {
		out = *req
	}
	m.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "request": out, "log_file": relPath, "bytes": len(body)})
}

func (m *DeviceLogManager) handleAdminDevices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if !m.checkAdmin(w, r) {
		return
	}
	m.mu.Lock()
	now := m.now()
	out := make([]DeviceLogDevice, 0, len(m.devices))
	for id, d := range m.devices {
		copyDev := *d
		copyDev.Online = now.Sub(d.LastSeen) <= deviceLogOnlineWindow
		copyDev.PendingRequests = len(m.pending[id])
		if latest := m.latestRequestForDeviceLocked(id); latest != nil {
			copyDev.LastRequestStatus = latest.Status
		}
		out = append(out, copyDev)
	}
	m.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].LastSeen.After(out[j].LastSeen) })
	writeJSON(w, http.StatusOK, map[string]any{"devices": out, "now": now})
}

func (m *DeviceLogManager) latestRequestForDeviceLocked(deviceID string) *DeviceLogRequest {
	var latest *DeviceLogRequest
	for _, req := range m.requests {
		if req.DeviceID != deviceID {
			continue
		}
		if latest == nil || req.CreatedAt.After(latest.CreatedAt) {
			latest = req
		}
	}
	return latest
}

func (m *DeviceLogManager) handleAdminRequestLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if !m.checkAdmin(w, r) {
		return
	}
	deviceID := strings.TrimSpace(r.URL.Query().Get("device"))
	message := strings.TrimSpace(r.URL.Query().Get("message"))
	if r.Method == http.MethodPost && strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		var body struct {
			Device  string `json:"device"`
			Message string `json:"message"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&body); err == nil {
			if deviceID == "" {
				deviceID = strings.TrimSpace(body.Device)
			}
			if message == "" {
				message = strings.TrimSpace(body.Message)
			}
		}
	}
	if message == "" {
		message = "服务器请求上传本设备的诊断日志。"
	}
	message = truncateString(message, deviceLogMaxMessageLen)

	m.mu.Lock()
	now := m.now()
	var targets []*DeviceLogDevice
	if deviceID != "" && deviceID != "*" && deviceID != "all" {
		dev := m.devices[deviceID]
		if dev == nil {
			m.mu.Unlock()
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "device has not polled the server yet", "device": deviceID})
			return
		}
		targets = append(targets, dev)
	} else {
		for _, dev := range m.devices {
			if now.Sub(dev.LastSeen) <= deviceLogOnlineWindow {
				targets = append(targets, dev)
			}
		}
		sort.Slice(targets, func(i, j int) bool { return targets[i].LastSeen.After(targets[j].LastSeen) })
	}
	if len(targets) == 0 {
		m.mu.Unlock()
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "no online devices"})
		return
	}
	out := make([]DeviceLogRequest, 0, len(targets))
	for _, dev := range targets {
		req := &DeviceLogRequest{
			ID:        randomToken(12),
			DeviceID:  dev.ID,
			Message:   message,
			Status:    "pending",
			CreatedAt: now,
		}
		m.requests[req.ID] = req
		m.pending[dev.ID] = append(m.pending[dev.ID], req.ID)
		out = append(out, *req)
	}
	close(m.notify)
	m.notify = make(chan struct{})
	m.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "requests": out})
}

func (m *DeviceLogManager) handleAdminRequests(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if !m.checkAdmin(w, r) {
		return
	}
	m.mu.Lock()
	out := make([]DeviceLogRequest, 0, len(m.requests))
	for _, req := range m.requests {
		out = append(out, *req)
	}
	m.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if len(out) > 100 {
		out = out[:100]
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": out})
}

func randomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
