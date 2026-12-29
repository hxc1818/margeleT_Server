-- Stage A: Full Telegram subsystems PostgreSQL schema

CREATE TABLE IF NOT EXISTS channels (
    id                  BIGINT PRIMARY KEY,
    access_hash         BIGINT NOT NULL,
    title               TEXT NOT NULL,
    username            TEXT UNIQUE,
    about               TEXT NOT NULL DEFAULT '',
    creator_id          BIGINT NOT NULL,
    broadcast           BOOLEAN NOT NULL DEFAULT TRUE,
    megagroup           BOOLEAN NOT NULL DEFAULT FALSE,
    gigagroup           BOOLEAN NOT NULL DEFAULT FALSE,
    forum               BOOLEAN NOT NULL DEFAULT FALSE,
    signatures          BOOLEAN NOT NULL DEFAULT FALSE,
    slowmode_seconds    INT NOT NULL DEFAULT 0,
    linked_chat_id      BIGINT NOT NULL DEFAULT 0,
    photo_id            BIGINT NOT NULL DEFAULT 0,
    stickerset_id       BIGINT NOT NULL DEFAULT 0,
    noforwards          BOOLEAN NOT NULL DEFAULT FALSE,
    join_to_send        BOOLEAN NOT NULL DEFAULT FALSE,
    join_request        BOOLEAN NOT NULL DEFAULT FALSE,
    prehistory_hidden   BOOLEAN NOT NULL DEFAULT FALSE,
    participants_hidden BOOLEAN NOT NULL DEFAULT FALSE,
    antispam            BOOLEAN NOT NULL DEFAULT FALSE,
    color_id            INT NOT NULL DEFAULT 0,
    level               INT NOT NULL DEFAULT 0,
    paid_messages_stars BIGINT NOT NULL DEFAULT 0,
    next_msg_id         INT NOT NULL DEFAULT 0,
    pts                 INT NOT NULL DEFAULT 1,
    date                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted             BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS channel_participants (
    channel_id        BIGINT NOT NULL,
    user_id           BIGINT NOT NULL,
    role              TEXT NOT NULL DEFAULT 'member',
    inviter_id        BIGINT NOT NULL DEFAULT 0,
    admin_rights_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    banned_rights_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    rank              TEXT NOT NULL DEFAULT '',
    date              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (channel_id, user_id)
);

CREATE TABLE IF NOT EXISTS channel_messages (
    channel_id      BIGINT NOT NULL,
    msg_id          INT NOT NULL,
    from_id         BIGINT NOT NULL DEFAULT 0,
    message         TEXT NOT NULL DEFAULT '',
    media_type      TEXT NOT NULL DEFAULT '',
    media_json      JSONB NOT NULL DEFAULT '{}'::jsonb,
    entities_json   JSONB NOT NULL DEFAULT '[]'::jsonb,
    reply_to_msg_id INT NOT NULL DEFAULT 0,
    topic_id        INT NOT NULL DEFAULT 0,
    views           INT NOT NULL DEFAULT 1,
    forwards        INT NOT NULL DEFAULT 0,
    date            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    edit_date       TIMESTAMPTZ,
    deleted         BOOLEAN NOT NULL DEFAULT FALSE,
    pinned          BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (channel_id, msg_id)
);

CREATE INDEX IF NOT EXISTS idx_channel_messages_desc ON channel_messages (channel_id, msg_id DESC);

CREATE TABLE IF NOT EXISTS channel_pts_updates (
    channel_id BIGINT NOT NULL,
    pts        INT NOT NULL,
    update_tl  BYTEA NOT NULL,
    date       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (channel_id, pts)
);

CREATE TABLE IF NOT EXISTS channel_admin_log (
    id           BIGSERIAL PRIMARY KEY,
    channel_id   BIGINT NOT NULL,
    user_id      BIGINT NOT NULL,
    action       TEXT NOT NULL,
    details_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    date         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS forum_topics (
    channel_id    BIGINT NOT NULL,
    topic_id      INT NOT NULL,
    title         TEXT NOT NULL,
    icon_color    INT NOT NULL DEFAULT 0,
    icon_emoji_id BIGINT NOT NULL DEFAULT 0,
    creator_id    BIGINT NOT NULL,
    closed        BOOLEAN NOT NULL DEFAULT FALSE,
    pinned        BOOLEAN NOT NULL DEFAULT FALSE,
    hidden        BOOLEAN NOT NULL DEFAULT FALSE,
    top_message   INT NOT NULL DEFAULT 0,
    date          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (channel_id, topic_id)
);

CREATE TABLE IF NOT EXISTS chat_invites (
    link           TEXT PRIMARY KEY,
    peer_type      SMALLINT NOT NULL,
    peer_id        BIGINT NOT NULL,
    admin_id       BIGINT NOT NULL,
    title          TEXT NOT NULL DEFAULT '',
    expire_date    TIMESTAMPTZ,
    usage_limit    INT NOT NULL DEFAULT 0,
    usage_count    INT NOT NULL DEFAULT 0,
    request_needed BOOLEAN NOT NULL DEFAULT FALSE,
    revoked        BOOLEAN NOT NULL DEFAULT FALSE,
    permanent      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS stories (
    id          SERIAL,
    peer_type   SMALLINT NOT NULL,
    peer_id     BIGINT NOT NULL,
    story_id    INT NOT NULL,
    from_id     BIGINT NOT NULL,
    caption     TEXT NOT NULL DEFAULT '',
    media_json  JSONB NOT NULL DEFAULT '{}'::jsonb,
    pinned      BOOLEAN NOT NULL DEFAULT FALSE,
    views_count INT NOT NULL DEFAULT 0,
    date        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expire_date TIMESTAMPTZ NOT NULL,
    deleted     BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (peer_type, peer_id, story_id)
);

CREATE TABLE IF NOT EXISTS story_albums (
    peer_type  SMALLINT NOT NULL,
    peer_id    BIGINT NOT NULL,
    album_id   INT NOT NULL,
    title      TEXT NOT NULL,
    story_ids  INT[] NOT NULL DEFAULT '{}',
    sort_order INT NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_type, peer_id, album_id)
);

CREATE TABLE IF NOT EXISTS sticker_sets (
    id          BIGINT PRIMARY KEY,
    access_hash BIGINT NOT NULL,
    short_name  TEXT UNIQUE NOT NULL,
    title       TEXT NOT NULL,
    owner_id    BIGINT NOT NULL,
    is_emoji    BOOLEAN NOT NULL DEFAULT FALSE,
    is_mask     BOOLEAN NOT NULL DEFAULT FALSE,
    archived    BOOLEAN NOT NULL DEFAULT FALSE,
    count       INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sticker_items (
    set_id      BIGINT NOT NULL,
    document_id BIGINT NOT NULL,
    emoticon    TEXT NOT NULL DEFAULT '',
    sort_order  INT NOT NULL DEFAULT 0,
    PRIMARY KEY (set_id, document_id)
);

CREATE TABLE IF NOT EXISTS user_sticker_sets (
    user_id    BIGINT NOT NULL,
    set_id     BIGINT NOT NULL,
    archived   BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INT NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, set_id)
);

CREATE TABLE IF NOT EXISTS dialog_filters (
    user_id    BIGINT NOT NULL,
    filter_id  INT NOT NULL,
    title      TEXT NOT NULL,
    data_json  JSONB NOT NULL DEFAULT '{}'::jsonb,
    sort_order INT NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, filter_id)
);

CREATE TABLE IF NOT EXISTS chatlist_invites (
    slug       TEXT PRIMARY KEY,
    user_id    BIGINT NOT NULL,
    filter_id  INT NOT NULL,
    title      TEXT NOT NULL DEFAULT '',
    peers_json JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS communities (
    id          BIGINT PRIMARY KEY,
    access_hash BIGINT NOT NULL,
    title       TEXT NOT NULL,
    about       TEXT NOT NULL DEFAULT '',
    creator_id  BIGINT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS community_peers (
    community_id BIGINT NOT NULL,
    peer_type    SMALLINT NOT NULL,
    peer_id      BIGINT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'linked',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (community_id, peer_type, peer_id)
);

CREATE TABLE IF NOT EXISTS ephemeral_messages (
    id         BIGSERIAL PRIMARY KEY,
    peer_type  SMALLINT NOT NULL,
    peer_id    BIGINT NOT NULL,
    sender_id  BIGINT NOT NULL,
    message    TEXT NOT NULL,
    is_welcome BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS polls (
    id              BIGINT PRIMARY KEY,
    owner_peer_type SMALLINT NOT NULL,
    owner_peer_id   BIGINT NOT NULL,
    msg_id          INT NOT NULL,
    question        TEXT NOT NULL,
    options_json    JSONB NOT NULL,
    closed          BOOLEAN NOT NULL DEFAULT FALSE,
    multiple_choice BOOLEAN NOT NULL DEFAULT FALSE,
    quiz            BOOLEAN NOT NULL DEFAULT FALSE,
    solution        TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS poll_votes (
    poll_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    options TEXT[] NOT NULL,
    date    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (poll_id, user_id)
);

CREATE TABLE IF NOT EXISTS message_reactions (
    peer_type SMALLINT NOT NULL,
    peer_id   BIGINT NOT NULL,
    msg_id    INT NOT NULL,
    user_id   BIGINT NOT NULL,
    reaction  TEXT NOT NULL,
    date      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (peer_type, peer_id, msg_id, user_id, reaction)
);

CREATE TABLE IF NOT EXISTS scheduled_messages (
    id            BIGSERIAL PRIMARY KEY,
    owner_id      BIGINT NOT NULL,
    peer_type     SMALLINT NOT NULL,
    peer_id       BIGINT NOT NULL,
    msg_id        INT NOT NULL,
    message       TEXT NOT NULL,
    media_json    JSONB NOT NULL DEFAULT '{}'::jsonb,
    schedule_date TIMESTAMPTZ NOT NULL,
    sent          BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS secret_chats (
    id              INT PRIMARY KEY,
    access_hash     BIGINT NOT NULL,
    admin_id        BIGINT NOT NULL,
    participant_id  BIGINT NOT NULL,
    g_a             BYTEA,
    g_a_or_b        BYTEA,
    key_fingerprint BIGINT NOT NULL DEFAULT 0,
    state           TEXT NOT NULL DEFAULT 'requested',
    date            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_kv (
    user_id    BIGINT NOT NULL,
    namespace  TEXT NOT NULL,
    key        TEXT NOT NULL,
    value_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, namespace, key)
);

CREATE TABLE IF NOT EXISTS account_devices (
    user_id     BIGINT NOT NULL,
    token_type  INT NOT NULL,
    token       TEXT NOT NULL,
    app_sandbox BOOLEAN NOT NULL DEFAULT FALSE,
    secret      BYTEA,
    other_uids  BIGINT[] NOT NULL DEFAULT '{}',
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, token_type, token)
);

CREATE TABLE IF NOT EXISTS phone_calls (
    id                   BIGINT PRIMARY KEY,
    access_hash          BIGINT NOT NULL,
    admin_id             BIGINT NOT NULL,
    participant_id       BIGINT NOT NULL,
    video                BOOLEAN NOT NULL DEFAULT FALSE,
    state                TEXT NOT NULL DEFAULT 'requested',
    g_a_hash             BYTEA,
    g_a_or_b             BYTEA,
    key_fingerprint      BIGINT NOT NULL DEFAULT 0,
    peer_tag_admin       BYTEA,
    peer_tag_participant BYTEA,
    date                 TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS group_calls (
    id                 BIGINT PRIMARY KEY,
    access_hash        BIGINT NOT NULL,
    peer_type          SMALLINT NOT NULL,
    peer_id            BIGINT NOT NULL,
    title              TEXT NOT NULL DEFAULT '',
    active             BOOLEAN NOT NULL DEFAULT TRUE,
    record_active      BOOLEAN NOT NULL DEFAULT FALSE,
    rtmp_stream        BOOLEAN NOT NULL DEFAULT FALSE,
    stream_key         TEXT NOT NULL DEFAULT '',
    participants_count INT NOT NULL DEFAULT 0,
    version            INT NOT NULL DEFAULT 1,
    date               TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS group_call_participants (
    call_id           BIGINT NOT NULL,
    peer_type         SMALLINT NOT NULL,
    peer_id           BIGINT NOT NULL,
    source            INT NOT NULL,
    muted             BOOLEAN NOT NULL DEFAULT FALSE,
    volume            INT NOT NULL DEFAULT 10000,
    raise_hand_rating BIGINT NOT NULL DEFAULT 0,
    joined_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (call_id, peer_type, peer_id)
);

CREATE TABLE IF NOT EXISTS stars_accounts (
    user_id    BIGINT PRIMARY KEY,
    balance    BIGINT NOT NULL DEFAULT 10000,
    nanos      INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS stars_transactions (
    id          TEXT PRIMARY KEY,
    user_id     BIGINT NOT NULL,
    peer_type   SMALLINT NOT NULL DEFAULT 0,
    peer_id     BIGINT NOT NULL DEFAULT 0,
    amount      BIGINT NOT NULL,
    title       TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    date        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS star_gifts (
    id             BIGINT PRIMARY KEY,
    title          TEXT NOT NULL,
    stars          BIGINT NOT NULL,
    limited        BOOLEAN NOT NULL DEFAULT FALSE,
    total          INT NOT NULL DEFAULT 0,
    remains        INT NOT NULL DEFAULT 0,
    sticker_doc_id BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS user_star_gifts (
    id           BIGSERIAL PRIMARY KEY,
    gift_id      BIGINT NOT NULL,
    from_user_id BIGINT NOT NULL,
    to_user_id   BIGINT NOT NULL,
    message      TEXT NOT NULL DEFAULT '',
    saved        BOOLEAN NOT NULL DEFAULT TRUE,
    converted    BOOLEAN NOT NULL DEFAULT FALSE,
    date         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS wallets (
    user_id        BIGINT PRIMARY KEY,
    address        TEXT NOT NULL,
    public_key     BYTEA,
    balance_nano   BIGINT NOT NULL DEFAULT 100000000000,
    backup_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    state_json     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS wallet_transactions (
    id          TEXT PRIMARY KEY,
    user_id     BIGINT NOT NULL,
    to_address  TEXT NOT NULL,
    amount_nano BIGINT NOT NULL,
    comment     TEXT NOT NULL DEFAULT '',
    msg_hash    TEXT NOT NULL DEFAULT '',
    date        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ai_tones (
    id         BIGINT PRIMARY KEY,
    user_id    BIGINT NOT NULL,
    title      TEXT NOT NULL,
    prompt     TEXT NOT NULL,
    saved      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS bots (
    user_id       BIGINT PRIMARY KEY,
    owner_id      BIGINT NOT NULL,
    token         TEXT UNIQUE NOT NULL,
    description   TEXT NOT NULL DEFAULT '',
    about         TEXT NOT NULL DEFAULT '',
    commands_json JSONB NOT NULL DEFAULT '[]'::jsonb,
    webhook_url   TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS bot_updates (
    update_id    BIGSERIAL PRIMARY KEY,
    bot_user_id  BIGINT NOT NULL,
    payload_json JSONB NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sms_jobs (
    job_id     TEXT PRIMARY KEY,
    user_id    BIGINT NOT NULL,
    phone      TEXT NOT NULL,
    text       TEXT NOT NULL,
    status     TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO id_sequences (name, next_val) VALUES
    ('channel_id', 1000000000),
    ('stickerset_id', 2000000000),
    ('community_id', 3000000000),
    ('call_id', 4000000000),
    ('poll_id', 6000000000),
    ('tone_id', 1000),
    ('secret_chat_id', 100)
ON CONFLICT (name) DO NOTHING;
