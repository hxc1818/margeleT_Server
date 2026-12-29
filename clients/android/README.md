# Telegram Android (`DrKLO/Telegram`) Adaptation Guide (Layer 237)

> Priority: Windows Desktop (`clients/tdesktop`) is the primary adapted client; this Android guide provides the corresponding native `tgnet` + FCM push patch blueprint.

## Architecture Changes Needed in `DrKLO/Telegram`

1. **Custom Server Discovery & Dynamic RSA Key Injection (`TMessagesProj/jni/tgnet/ConnectionsManager.cpp`)**:
   - Fetch `GET <bootstrap_url>/servers.json` on startup via Java/OkHttp and pass `{dcId, host, port, rsaPublicKeyPem, rsaFingerprint}` into native `ConnectionsManager::init(...)`.
   - Replace hardcoded `kPublicRSAKeys` lookup inside `Handshake::loadPublicKey` (`TMessagesProj/jni/tgnet/Handshake.cpp`) with the dynamically injected PEM keys from `/servers.json`.
   - Replace `datacenter->addAddressAndPort(...)` defaults in `Datacenter::Datacenter` with the bootstrap response entries.
2. **Self-Hosted Push Notification Bridge (Replaces Google Play FCM dependency for standalone LAN/private servers)**:
   - Client calls `account.registerDevice#ec86017a` (already 100% implemented in `internal/rpc/account_ext.go`, stored in PostgreSQL `account_devices`).
   - Add a background WebSocket / long-poll push listener service (or UnifiedPush distributor) connecting to `margeleT_Server` when Google FCM credentials are absent, or keep standard `GcmPushListenerService` pointing to your own Firebase Sender ID.
3. **Disable Official App Verification / Updater**:
   - Disable official signature checks / `BuildVars` update prompts in `TMessagesProj/src/main/java/org/telegram/messenger/BuildVars.java`.

See `patches/0001-margelet-android-bootstrap.patch` for the reference C++ / Java hook diffs.
