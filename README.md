# margeleT_Server

A complete, 1:1, Layer 237 Telegram MTProto 2.0 server in Go implementing all **913 / 913 RPC methods** across all 29 namespaces with PostgreSQL persistence, content-addressed blob storage, built-in UDP VoIP reflector + Pion WebRTC SFU, self-hosted Stars/Payments/Wallet ledgers, OpenAI-compatible AI compose/translation, `@BotFather`/`@Stickers` + HTTP Bot API, and Telegram Desktop client adaptation patches.

## Highlights

- **Full MTProto 2.0 Stack (`pkg/mtproto`)**:
  - Transports: Abridged, Intermediate, Padded Intermediate (`0xDDDDDDDD`), Full, and Obfuscated2.
  - Key exchange: 2048-bit DH (`TelegramGoodPrimeBytes`, `g = 3`) + RSA-2048 OAEP/MTProto-padding handshake (`req_pq_multi`, `req_DH_params`, `set_client_DH_params`).
  - Session multiplexing: `msg_container`, `gzip_packed`, `msgs_ack`, `new_session_created`, `bad_msg_notification`, per-user multi-session `EventBus` live push.
- **100% Layer 237 TL & RPC Coverage (`pkg/tl`, `internal/rpc`)**:
  - Generated directly from `tdesktop` Layer 237 schemas (`schema/layer237/{api,mtproto}.tl`): 50 MTProto core defs, 1,792 API types, **913 / 913 RPC functions (100.0%)** across all 29 namespaces.
- **Storage (`internal/store`, `internal/blob`)**:
  - PostgreSQL (`pgx/v5`) schema across `0001_core.sql` and `0002_full_schema.sql`.
  - Automatic zero-config `embedded-postgres` (PostgreSQL 16.9) startup when `DATABASE_URL` is unset.
  - Local SHA-256 content-addressed file blob store (`internal/blob`).
- **Real Media & Bot Ecosystem (`pkg/calls`, `internal/botapi`)**:
  - 1:1 VoIP UDP Reflector (`pkg/calls/reflector.go`) routing peer_tag-addressed packets bidirectionally.
  - Group Calls / Livestreams / Conference Calls WebRTC SFU (`pion/webrtc/v4`, `pkg/calls/sfu.go`) + RTMP endpoint credentials.
  - HTTP Bot API gateway (`GET/POST /bot<token>/<method>`) + interactive `@BotFather` and `@Stickers` system bots.
- **Self-Hosted Commercial & AI Systems (`internal/ai`, `payments.go`, `wallet.go`)**:
  - Local Stars balance, Star Gifts, invoices/receipts, and TON ledger + TonConnect flows.
  - OpenAI-compatible HTTP client (`OPENAI_BASE_URL`, `OPENAI_API_KEY`, `OPENAI_MODEL`) with deterministic offline fallback for translate/summarize/compose/transcribe.
- **Client Discovery & Patches (`internal/bootstrap`, `clients/`)**:
  - Signed `GET /servers.json` bootstrap discovery (`X-MargeleT-Signature` Ed25519) + ready-to-apply `tdesktop` patch + Android blueprint + GitHub Actions CI.

## Quick Start

```powershell
# Build & run (starts embedded PostgreSQL 16.9 automatically if DATABASE_URL is unset)
go run ./cmd/server
```

Or run the complete build and test suite (no Docker required):

```powershell
go build ./...
go test -v -count=1 ./...
```

## Configuration Environment Variables

| Variable | Default | Description |
|---|---|---|
| `MARGELET_MTPROTO_ADDR` | `:10443` | MTProto TCP listener address |
| `MARGELET_BOOTSTRAP_ADDR` | `127.0.0.1:8080` | HTTP `/servers.json`, `/healthz`, and `/bot<token>/<method>` listener |
| `MARGELET_ADVERTISE_HOST` | `127.0.0.1` | Host advertised to clients & call connections |
| `MARGELET_ADVERTISE_PORT` | `10443` | Port advertised in `/servers.json` & `help.getConfig` |
| `MARGELET_DATA_DIR` | `./data` | RSA key, embedded PG data, and file blob storage directory |
| `DATABASE_URL` | *(empty -> embedded PG)* | External PostgreSQL DSN |
| `OPENAI_BASE_URL` | `https://api.openai.com/v1` | OpenAI-compatible API endpoint |
| `OPENAI_API_KEY` | *(empty -> offline fallback)* | API key for translation/AI compose/audio transcription |
| `OPENAI_MODEL` | `gpt-4o-mini` | Chat completion model name |
| `MARGELET_ADMIN_TOKEN` | generated in `<DataDir>/admin_token.txt` | Token for `/margelet/admin/*` device log request endpoints |

## Device Diagnostic Log Requests (Even Before Login)

Android clients built with the Margelet patch keep a background long-poll channel to `/margelet/log/poll` as soon as the app initializes, even on the login screen with no account signed in.

- Admin/device APIs (require `X-Margelet-Admin-Token` or `?token=`):
  - `GET /margelet/admin/devices` — list polling devices and their online state
  - `POST /margelet/admin/request-logs?device=<id>&message=...` — ask one device (or `device=all`) to upload logs
  - `GET /margelet/admin/requests` — request statuses (`pending`, `delivered`, `approved`, `uploaded`, `denied`)
- On the device, the request opens an **允许 / 拒绝** dialog. Allow uploads a bundle (logcat for the process, device/app info, small app log files) to `/margelet/log/upload`; Deny posts `/margelet/log/decision?allow=0`.
- Uploaded logs are stored under `<MARGELET_DATA_DIR>/device-logs/<device-id>/`.
- The OTP web panel (`/otp/`) includes a **设备日志请求** section that lists connected devices and provides a one-click **请求日志** button (it reads the local admin token automatically).
