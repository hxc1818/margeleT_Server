package bootstrap

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
)

// ServerEntry describes a selectable MTProto server profile returned by /servers.json.
type ServerEntry struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	DCID           int32  `json:"dc_id"`
	Host           string `json:"host"`
	Port           int    `json:"port"`
	RSAPublicKey   string `json:"rsa_public_key_pem"`
	RSAFingerprint int64  `json:"rsa_fingerprint"`
	TestMode       bool   `json:"test_mode"`
}

// ServerListResponse is the JSON payload served on GET /servers.json.
type ServerListResponse struct {
	Version int           `json:"version"`
	Servers []ServerEntry `json:"servers"`
}

// NewHandler serves GET /servers.json (with optional Ed25519 signature header) and GET /healthz.
func NewHandler(entries []ServerEntry, signingKey ed25519.PrivateKey) http.Handler {
	mux := http.NewServeMux()
	Mount(mux, entries, signingKey)
	return mux
}

// Mount attaches /servers.json and /healthz handlers to an existing ServeMux.
func Mount(mux *http.ServeMux, entries []ServerEntry, signingKey ed25519.PrivateKey) {
	payload, _ := json.MarshalIndent(ServerListResponse{
		Version: 1,
		Servers: entries,
	}, "", "  ")
	var sigHeader string
	if len(signingKey) == ed25519.PrivateKeySize {
		sig := ed25519.Sign(signingKey, payload)
		sigHeader = base64.StdEncoding.EncodeToString(sig)
	}

	mux.HandleFunc("/servers.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if sigHeader != "" {
			w.Header().Set("X-MargeleT-Signature", sigHeader)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(payload)
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
}
