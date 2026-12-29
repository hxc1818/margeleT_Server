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

	mux.HandleFunc("/pay", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(selfHostedPayHTML))
	})
}

const selfHostedPayHTML = `<!doctype html>
<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>margeleT Self-Hosted Checkout</title>
<style>body{font-family:system-ui,-apple-system,sans-serif;background:#17212b;color:#fff;display:flex;align-items:center;justify-content:center;min-height:100vh;margin:0}
.card{background:#232e3c;padding:24px;border-radius:14px;max-width:340px;width:90%;text-align:center;box-shadow:0 8px 24px rgba(0,0,0,.35)}
button{background:#5288c1;color:#fff;border:0;border-radius:10px;padding:12px 20px;font-size:15px;font-weight:600;cursor:pointer;width:100%;margin-top:16px}
p{color:#8fa2b7;font-size:14px}</style></head>
<body><div class="card"><h3>margeleT Test Checkout</h3>
<p>Self-hosted local card confirmation (no real charge).</p>
<button id="payBtn" onclick="submitPay()">Confirm Payment</button></div>
<script>
function submitPay(){
  var data = JSON.stringify({
    credentials: { type: "card", token: "margelet_ok" },
    title: "MargeleT Local Test Card •••• 4242"
  });
  try { if (window.TelegramWebviewProxy && TelegramWebviewProxy.postEvent) { TelegramWebviewProxy.postEvent("payment_form_submit", data); } } catch (e) {}
  try { if (window.external && window.external.notify) { window.external.notify(JSON.stringify({ eventType: "payment_form_submit", eventData: JSON.parse(data) })); } } catch (e) {}
  try { if (window.parent && window.parent !== window) { window.parent.postMessage(JSON.stringify({ eventType: "payment_form_submit", eventData: JSON.parse(data) }), "*"); } } catch (e) {}
}
</script></body></html>`
