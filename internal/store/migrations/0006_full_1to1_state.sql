-- Wave 2: Full 1:1 stateful PostgreSQL persistence across all subsystems.

CREATE TABLE IF NOT EXISTS story_views (
    story_id   BIGINT NOT NULL,
    viewer_id  BIGINT NOT NULL,
    reaction   TEXT NOT NULL DEFAULT '',
    viewed_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (story_id, viewer_id)
);

CREATE TABLE IF NOT EXISTS story_peer_state (
    user_id     BIGINT NOT NULL,
    peer_id     BIGINT NOT NULL,
    max_read_id INT NOT NULL DEFAULT 0,
    hidden      BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (user_id, peer_id)
);

CREATE TABLE IF NOT EXISTS contact_notes (
    user_id        BIGINT NOT NULL,
    target_user_id BIGINT NOT NULL,
    note           TEXT NOT NULL DEFAULT '',
    close_friend   BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, target_user_id)
);

CREATE TABLE IF NOT EXISTS user_notify_settings (
    user_id       BIGINT NOT NULL,
    peer_key      TEXT NOT NULL,
    mute_until    INT NOT NULL DEFAULT 0,
    silent        BOOLEAN NOT NULL DEFAULT FALSE,
    show_previews BOOLEAN NOT NULL DEFAULT TRUE,
    stories_muted BOOLEAN NOT NULL DEFAULT FALSE,
    sound_json    JSONB NOT NULL DEFAULT '{}'::jsonb,
    PRIMARY KEY (user_id, peer_key)
);

CREATE TABLE IF NOT EXISTS user_privacy_rules (
    user_id    BIGINT NOT NULL,
    key_name   TEXT NOT NULL,
    rules_json JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, key_name)
);

CREATE TABLE IF NOT EXISTS user_secure_values (
    user_id    BIGINT NOT NULL,
    type_name  TEXT NOT NULL,
    value_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, type_name)
);

CREATE TABLE IF NOT EXISTS web_authorizations (
    hash         BIGINT PRIMARY KEY,
    user_id      BIGINT NOT NULL,
    bot_id       BIGINT NOT NULL DEFAULT 0,
    domain       TEXT NOT NULL DEFAULT '',
    browser      TEXT NOT NULL DEFAULT '',
    platform     TEXT NOT NULL DEFAULT '',
    ip           TEXT NOT NULL DEFAULT '',
    region       TEXT NOT NULL DEFAULT '',
    date_created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    date_active  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS star_ref_connections (
    id                  BIGSERIAL PRIMARY KEY,
    user_id             BIGINT NOT NULL,
    peer_type           SMALLINT NOT NULL DEFAULT 0,
    peer_id             BIGINT NOT NULL DEFAULT 0,
    bot_id              BIGINT NOT NULL,
    commission_permille INT NOT NULL DEFAULT 100,
    duration_months     INT NOT NULL DEFAULT 0,
    url                 TEXT NOT NULL,
    revenue             BIGINT NOT NULL DEFAULT 0,
    revoked             BOOLEAN NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS peer_usernames (
    owner_type SMALLINT NOT NULL,
    owner_id   BIGINT NOT NULL,
    username   TEXT NOT NULL,
    active     BOOLEAN NOT NULL DEFAULT TRUE,
    position   INT NOT NULL DEFAULT 0,
    PRIMARY KEY (owner_type, owner_id, username)
);

CREATE TABLE IF NOT EXISTS wallet_nfts (
    id                 BIGSERIAL PRIMARY KEY,
    user_id            BIGINT NOT NULL,
    address            TEXT NOT NULL,
    collection_address TEXT NOT NULL DEFAULT '',
    name               TEXT NOT NULL DEFAULT '',
    metadata_json      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS feed_post_reactions (
    user_id    BIGINT NOT NULL,
    channel_id BIGINT NOT NULL,
    msg_id     INT NOT NULL,
    reaction   SMALLINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, channel_id, msg_id)
);

CREATE TABLE IF NOT EXISTS feed_hidden_channels (
    user_id    BIGINT NOT NULL,
    channel_id BIGINT NOT NULL,
    PRIMARY KEY (user_id, channel_id)
);

CREATE TABLE IF NOT EXISTS ephemeral_welcome (
    user_id    BIGINT NOT NULL,
    peer_id    BIGINT NOT NULL,
    text       TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, peer_id)
);

CREATE TABLE IF NOT EXISTS exported_invoices (
    slug        TEXT PRIMARY KEY,
    user_id     BIGINT NOT NULL,
    payload_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    url         TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE dialogs ADD COLUMN IF NOT EXISTS pin_order INT NOT NULL DEFAULT 0;

ALTER TABLE messages ADD COLUMN IF NOT EXISTS contents_read BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE messages ADD COLUMN IF NOT EXISTS mentions_read BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE messages ADD COLUMN IF NOT EXISTS reactions_read BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE channels ADD COLUMN IF NOT EXISTS view_forum_as_messages BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE channels ADD COLUMN IF NOT EXISTS location_json JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE group_call_participants ADD COLUMN IF NOT EXISTS presentation_active BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE group_calls ADD COLUMN IF NOT EXISTS invite_hash TEXT NOT NULL DEFAULT '';

ALTER TABLE stories ADD COLUMN IF NOT EXISTS pinned_to_top BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE stories ADD COLUMN IF NOT EXISTS reactions_count INT NOT NULL DEFAULT 0;

ALTER TABLE bots ADD COLUMN IF NOT EXISTS menu_button_json JSONB NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE bots ADD COLUMN IF NOT EXISTS default_group_rights INT NOT NULL DEFAULT 0;
ALTER TABLE bots ADD COLUMN IF NOT EXISTS default_broadcast_rights INT NOT NULL DEFAULT 0;
