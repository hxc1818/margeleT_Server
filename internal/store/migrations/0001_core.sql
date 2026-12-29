CREATE TABLE IF NOT EXISTS auth_keys (
    auth_key_id      BIGINT PRIMARY KEY,
    auth_key         BYTEA NOT NULL,
    user_id          BIGINT NOT NULL DEFAULT 0,
    temp_expires_at  TIMESTAMPTZ,
    perm_auth_key_id BIGINT NOT NULL DEFAULT 0,
    layer            INT NOT NULL DEFAULT 237,
    device_model     TEXT NOT NULL DEFAULT '',
    system_version   TEXT NOT NULL DEFAULT '',
    app_version      TEXT NOT NULL DEFAULT '',
    lang_code        TEXT NOT NULL DEFAULT 'en',
    hash             BIGINT NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    active_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auth_salts (
    auth_key_id BIGINT NOT NULL,
    salt        BIGINT NOT NULL,
    valid_since TIMESTAMPTZ NOT NULL,
    valid_until TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (auth_key_id, salt)
);

CREATE TABLE IF NOT EXISTS auth_phone_codes (
    phone_code_hash TEXT PRIMARY KEY,
    phone           TEXT NOT NULL,
    code            TEXT NOT NULL,
    auth_key_id     BIGINT NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    consumed        BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auth_login_tokens (
    token       BYTEA PRIMARY KEY,
    auth_key_id BIGINT NOT NULL,
    user_id     BIGINT NOT NULL DEFAULT 0,
    expires_at  TIMESTAMPTZ NOT NULL,
    accepted    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS users (
    id                BIGINT PRIMARY KEY,
    access_hash       BIGINT NOT NULL,
    phone             TEXT UNIQUE,
    username          TEXT UNIQUE,
    first_name        TEXT NOT NULL,
    last_name         TEXT NOT NULL DEFAULT '',
    bio               TEXT NOT NULL DEFAULT '',
    is_bot            BOOLEAN NOT NULL DEFAULT FALSE,
    is_support        BOOLEAN NOT NULL DEFAULT FALSE,
    is_verified       BOOLEAN NOT NULL DEFAULT FALSE,
    is_premium        BOOLEAN NOT NULL DEFAULT FALSE,
    photo_id          BIGINT NOT NULL DEFAULT 0,
    password_hash     BYTEA,
    password_salt     BYTEA,
    password_srp_g    INT NOT NULL DEFAULT 0,
    password_srp_p    BYTEA,
    password_srp_v    BYTEA,
    password_hint     TEXT NOT NULL DEFAULT '',
    last_seen_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    online_expires_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    next_msg_id       INT NOT NULL DEFAULT 0,
    pts               INT NOT NULL DEFAULT 1,
    qts               INT NOT NULL DEFAULT 0,
    seq               INT NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO users (id, access_hash, phone, username, first_name, last_name, bio, is_support, is_verified)
VALUES (777000, 777000000001, '42777', 'Telegram', 'Telegram', '', 'Official system notifications', TRUE, TRUE)
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS contacts (
    owner_id        BIGINT NOT NULL,
    contact_user_id BIGINT NOT NULL,
    first_name      TEXT NOT NULL DEFAULT '',
    last_name       TEXT NOT NULL DEFAULT '',
    phone           TEXT NOT NULL DEFAULT '',
    blocked         BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (owner_id, contact_user_id)
);

CREATE TABLE IF NOT EXISTS chats (
    id          BIGINT PRIMARY KEY,
    title       TEXT NOT NULL,
    creator_id  BIGINT NOT NULL,
    version     INT NOT NULL DEFAULT 1,
    date        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deactivated BOOLEAN NOT NULL DEFAULT FALSE,
    photo_id    BIGINT NOT NULL DEFAULT 0,
    about       TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS chat_participants (
    chat_id    BIGINT NOT NULL,
    user_id    BIGINT NOT NULL,
    inviter_id BIGINT NOT NULL DEFAULT 0,
    role       TEXT NOT NULL DEFAULT 'member',
    date       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (chat_id, user_id)
);

CREATE TABLE IF NOT EXISTS dialogs (
    user_id          BIGINT NOT NULL,
    peer_type        SMALLINT NOT NULL,
    peer_id          BIGINT NOT NULL,
    top_message_id   INT NOT NULL DEFAULT 0,
    read_inbox_max_id INT NOT NULL DEFAULT 0,
    read_outbox_max_id INT NOT NULL DEFAULT 0,
    unread_count     INT NOT NULL DEFAULT 0,
    pinned           BOOLEAN NOT NULL DEFAULT FALSE,
    folder_id        INT NOT NULL DEFAULT 0,
    draft_text       TEXT NOT NULL DEFAULT '',
    mute_until       INT NOT NULL DEFAULT 0,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, peer_type, peer_id)
);

CREATE TABLE IF NOT EXISTS messages (
    id              BIGSERIAL PRIMARY KEY,
    owner_id        BIGINT NOT NULL,
    msg_id          INT NOT NULL,
    peer_type       SMALLINT NOT NULL,
    peer_id         BIGINT NOT NULL,
    from_id         BIGINT NOT NULL,
    out             BOOLEAN NOT NULL,
    random_id       BIGINT NOT NULL DEFAULT 0,
    message         TEXT NOT NULL DEFAULT '',
    media_type      TEXT NOT NULL DEFAULT '',
    media_json      JSONB NOT NULL DEFAULT '{}'::jsonb,
    entities_json   JSONB NOT NULL DEFAULT '[]'::jsonb,
    reply_to_msg_id INT NOT NULL DEFAULT 0,
    fwd_json        JSONB,
    date            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    edit_date       TIMESTAMPTZ,
    deleted         BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (owner_id, msg_id)
);

CREATE INDEX IF NOT EXISTS idx_messages_owner_peer_msg
    ON messages (owner_id, peer_type, peer_id, msg_id DESC);

CREATE TABLE IF NOT EXISTS pts_updates (
    user_id   BIGINT NOT NULL,
    pts       INT NOT NULL,
    update_tl BYTEA NOT NULL,
    date      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, pts)
);

CREATE TABLE IF NOT EXISTS files (
    id              BIGINT PRIMARY KEY,
    access_hash     BIGINT NOT NULL,
    file_reference  BYTEA NOT NULL,
    owner_id        BIGINT NOT NULL,
    kind            TEXT NOT NULL,
    mime_type       TEXT NOT NULL DEFAULT '',
    file_name       TEXT NOT NULL DEFAULT '',
    size            BIGINT NOT NULL,
    md5_checksum    TEXT NOT NULL DEFAULT '',
    blob_key        TEXT NOT NULL,
    width           INT NOT NULL DEFAULT 0,
    height          INT NOT NULL DEFAULT 0,
    duration        INT NOT NULL DEFAULT 0,
    dc_id           INT NOT NULL DEFAULT 2,
    attributes_json JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS upload_parts (
    owner_auth_key_id BIGINT NOT NULL,
    file_id           BIGINT NOT NULL,
    file_part         INT NOT NULL,
    data_path         TEXT NOT NULL,
    size              INT NOT NULL,
    is_big            BOOLEAN NOT NULL DEFAULT FALSE,
    total_parts       INT NOT NULL DEFAULT 0,
    PRIMARY KEY (owner_auth_key_id, file_id, file_part)
);

CREATE TABLE IF NOT EXISTS user_photos (
    user_id    BIGINT NOT NULL,
    photo_id   BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, photo_id)
);

CREATE TABLE IF NOT EXISTS id_sequences (
    name     TEXT PRIMARY KEY,
    next_val BIGINT NOT NULL
);

INSERT INTO id_sequences (name, next_val) VALUES
    ('user_id', 1000000),
    ('chat_id', 100000),
    ('file_id', 5000000000)
ON CONFLICT (name) DO NOTHING;
