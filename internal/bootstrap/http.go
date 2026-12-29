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
<title>margeleT GRAM Checkout</title>
<style>body{font-family:system-ui,-apple-system,sans-serif;background:#17212b;color:#fff;display:flex;align-items:center;justify-content:center;min-height:100vh;margin:0}
.card{background:#232e3c;padding:24px;border-radius:14px;max-width:360px;width:90%;text-align:center;box-shadow:0 8px 24px rgba(0,0,0,.35)}
.badge{display:inline-block;background:#2b5278;color:#7cc2ff;font-size:12px;font-weight:600;padding:4px 10px;border-radius:999px;margin-bottom:10px}
.amt{font-size:22px;font-weight:700;margin:8px 0 4px}
button{background:#5288c1;color:#fff;border:0;border-radius:10px;padding:12px 20px;font-size:15px;font-weight:600;cursor:pointer;width:100%;margin-top:16px}
p{color:#8fa2b7;font-size:14px;margin:6px 0}</style></head>
<body><div class="card"><div class="badge">GRAM Wallet Checkout</div><h3 id="title">margeleT Checkout</h3>
<div class="amt" id="gramAmt">Paid via GRAM</div>
<p id="fiatDesc">Equivalent amount will be deducted from your GRAM wallet balance.</p>
<button id="payBtn" onclick="submitPay()">Confirm Payment with GRAM</button></div>
<script>
(function(){
  var q = new URLSearchParams(window.location.search);
  var t = q.get("title");
  var g = q.get("gram");
  var cur = q.get("currency");
  var amt = q.get("amount");
  if (t) document.getElementById("title").textContent = t;
  if (g) document.getElementById("gramAmt").textContent = g;
  if (cur && amt) {
    document.getElementById("fiatDesc").textContent = "Invoice total (" + cur + " " + amt + " minor units) settled in equivalent GRAM.";
  }
})();
function submitPay(){
  var g = new URLSearchParams(window.location.search).get("gram");
  var cardTitle = g ? ("GRAM Wallet (" + g + ")") : "GRAM Wallet";
  var data = JSON.stringify({
    credentials: { type: "gram_wallet", token: "gram_wallet_ok" },
    title: cardTitle
  });
  try { if (window.TelegramWebviewProxy && TelegramWebviewProxy.postEvent) { TelegramWebviewProxy.postEvent("payment_form_submit", data); } } catch (e) {}
  try { if (window.external && window.external.notify) { window.external.notify(JSON.stringify({ eventType: "payment_form_submit", eventData: JSON.parse(data) })); } } catch (e) {}
  try { if (window.parent && window.parent !== window) { window.parent.postMessage(JSON.stringify({ eventType: "payment_form_submit", eventData: JSON.parse(data) }), "*"); } } catch (e) {}
}
</script></body></html>`
