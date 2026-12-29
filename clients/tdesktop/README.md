# Telegram Desktop (Windows / Cross-Platform) Client Adaptation

`margeleT_Server` targets official upstream `tdesktop` Layer 237 cleanly via a minimal patch set and drop-in bootstrap module.

## What the Patch Changes

1. **Dynamic Bootstrap Discovery (`margelet_bootstrap.{h,cpp}`)**:
   - On startup (`DcOptions::constructFromBuiltIn()`), fetches `/servers.json` from `MARGELET_BOOTSTRAP_URL` (defaults to `http://127.0.0.1:8080/servers.json`).
   - Verifies optional `X-MargeleT-Signature` (Ed25519) when `MARGELET_BOOTSTRAP_PUBKEY_BASE64` is provided.
   - Loads each custom server's `dc_id`, `host`, `port`, and `rsa_public_key_pem` directly into `MTP::DcOptions::_publicKeys` and `_data` without rebuilding the client binary whenever the server changes.
   - Supports multi-server switching via `MARGELET_SERVER_ID` or local fallback `margelet_servers.json`.
2. **Official Server Isolation (`special_config_request.cpp`)**:
   - Disables Google Firebase / DNS-over-HTTPS fallback IP injection so traffic never silently leaks back to official Telegram datacenters.
3. **Auto-Updater Disabled**:
   - CMake builds use `-D DESKTOP_APP_DISABLE_AUTOUPDATE=ON` so official Telegram binary updates never overwrite the patched client.

## Applying & Building Locally or in GitHub Actions

```powershell
# From the repository root containing both margeleT_Server/ and tdesktop/
Copy-Item margeleT_Server/clients/tdesktop/margelet_bootstrap.h tdesktop/Telegram/SourceFiles/mtproto/
Copy-Item margeleT_Server/clients/tdesktop/margelet_bootstrap.cpp tdesktop/Telegram/SourceFiles/mtproto/
git -C tdesktop apply --ignore-whitespace ../margeleT_Server/clients/tdesktop/patches/0001-margelet-custom-bootstrap-and-rsa.patch
```

Then run `.github/workflows/tdesktop-win.yml` via GitHub Actions (`workflow_dispatch`) to compile `Telegram.exe` cleanly using MSVC without installing heavy C++ toolchains locally.
