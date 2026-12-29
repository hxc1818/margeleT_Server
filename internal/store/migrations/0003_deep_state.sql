CREATE TABLE IF NOT EXISTS user_saved_gifs (
    user_id    BIGINT NOT NULL,
    doc_id     BIGINT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    saved_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, doc_id)
);

CREATE TABLE IF NOT EXISTS user_stickers_state (
    user_id    BIGINT NOT NULL,
    kind       TEXT NOT NULL,
    doc_id     BIGINT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, kind, doc_id)
);

CREATE TABLE IF NOT EXISTS quick_replies (
    user_id     BIGINT NOT NULL,
    shortcut_id INT NOT NULL,
    shortcut    TEXT NOT NULL,
    sort_order  INT NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, shortcut_id)
);

CREATE TABLE IF NOT EXISTS quick_reply_messages (
    user_id     BIGINT NOT NULL,
    shortcut_id INT NOT NULL,
    msg_id      INT NOT NULL,
    message     TEXT NOT NULL DEFAULT '',
    date        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, shortcut_id, msg_id)
);

CREATE TABLE IF NOT EXISTS saved_dialogs (
    user_id    BIGINT NOT NULL,
    peer_type  SMALLINT NOT NULL,
    peer_id    BIGINT NOT NULL,
    top_msg_id INT NOT NULL DEFAULT 0,
    pinned     BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INT NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, peer_type, peer_id)
);

CREATE TABLE IF NOT EXISTS saved_reaction_tags (
    user_id  BIGINT NOT NULL,
    reaction TEXT NOT NULL,
    title    TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (user_id, reaction)
);

CREATE TABLE IF NOT EXISTS chat_join_requests (
    peer_type SMALLINT NOT NULL,
    peer_id   BIGINT NOT NULL,
    user_id   BIGINT NOT NULL,
    link      TEXT NOT NULL DEFAULT '',
    about     TEXT NOT NULL DEFAULT '',
    status    TEXT NOT NULL DEFAULT 'pending',
    date      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (peer_type, peer_id, user_id)
);

CREATE TABLE IF NOT EXISTS fact_checks (
    peer_type SMALLINT NOT NULL,
    peer_id   BIGINT NOT NULL,
    msg_id    INT NOT NULL,
    country   TEXT NOT NULL DEFAULT '',
    text      TEXT NOT NULL DEFAULT '',
    hash      BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_type, peer_id, msg_id)
);

CREATE TABLE IF NOT EXISTS todo_items (
    peer_type    SMALLINT NOT NULL,
    peer_id      BIGINT NOT NULL,
    msg_id       INT NOT NULL,
    item_id      INT NOT NULL,
    text         TEXT NOT NULL DEFAULT '',
    completed    BOOLEAN NOT NULL DEFAULT FALSE,
    completed_by BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_type, peer_id, msg_id, item_id)
);

CREATE TABLE IF NOT EXISTS message_reads (
    peer_type SMALLINT NOT NULL,
    peer_id   BIGINT NOT NULL,
    msg_id    INT NOT NULL,
    user_id   BIGINT NOT NULL,
    read_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (peer_type, peer_id, msg_id, user_id)
);

CREATE TABLE IF NOT EXISTS message_view_counts (
    peer_type SMALLINT NOT NULL,
    peer_id   BIGINT NOT NULL,
    msg_id    INT NOT NULL,
    views     INT NOT NULL DEFAULT 1,
    forwards  INT NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_type, peer_id, msg_id)
);

CREATE TABLE IF NOT EXISTS chat_settings (
    peer_type           SMALLINT NOT NULL,
    peer_id             BIGINT NOT NULL,
    history_ttl         INT NOT NULL DEFAULT 0,
    noforwards          BOOLEAN NOT NULL DEFAULT FALSE,
    theme               TEXT NOT NULL DEFAULT '',
    wallpaper           TEXT NOT NULL DEFAULT '',
    available_reactions TEXT NOT NULL DEFAULT 'all',
    banned_rights_json  JSONB NOT NULL DEFAULT '{}'::jsonb,
    send_as_peer_type   SMALLINT NOT NULL DEFAULT 0,
    send_as_peer_id     BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_type, peer_id)
);

CREATE TABLE IF NOT EXISTS pinned_messages (
    peer_type SMALLINT NOT NULL,
    peer_id   BIGINT NOT NULL,
    msg_id    INT NOT NULL,
    pinned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (peer_type, peer_id, msg_id)
);

CREATE TABLE IF NOT EXISTS boosts (
    id         TEXT PRIMARY KEY,
    peer_type  SMALLINT NOT NULL,
    peer_id    BIGINT NOT NULL,
    user_id    BIGINT NOT NULL,
    slot       INT NOT NULL DEFAULT 0,
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '30 days'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS star_gift_collections (
    peer_type     SMALLINT NOT NULL,
    peer_id       BIGINT NOT NULL,
    collection_id INT NOT NULL,
    title         TEXT NOT NULL,
    gift_ids_json JSONB NOT NULL DEFAULT '[]'::jsonb,
    sort_order    INT NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_type, peer_id, collection_id)
);

CREATE TABLE IF NOT EXISTS star_gift_resale (
    user_gift_id BIGINT PRIMARY KEY,
    owner_id     BIGINT NOT NULL,
    slug         TEXT NOT NULL DEFAULT '',
    num          INT NOT NULL DEFAULT 1,
    resell_stars BIGINT NOT NULL DEFAULT 0,
    upgraded     BOOLEAN NOT NULL DEFAULT FALSE,
    listed       BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS tonconnect_sessions (
    id           BIGINT PRIMARY KEY,
    user_id      BIGINT NOT NULL,
    dapp_client_id TEXT NOT NULL,
    client_id    TEXT NOT NULL DEFAULT '',
    manifest_url TEXT NOT NULL DEFAULT '',
    nonce        BYTEA NOT NULL DEFAULT ''::bytea,
    event_seq    BIGINT NOT NULL DEFAULT 1,
    closed       BOOLEAN NOT NULL DEFAULT FALSE,
    date         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tonconnect_requests (
    id             BIGSERIAL PRIMARY KEY,
    session_id     BIGINT NOT NULL,
    msg_id         INT NOT NULL,
    app_request_id TEXT NOT NULL DEFAULT '',
    body           BYTEA NOT NULL DEFAULT ''::bytea,
    response_body  BYTEA NOT NULL DEFAULT ''::bytea,
    claimed        BOOLEAN NOT NULL DEFAULT FALSE,
    declined       BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS wallet_staking (
    user_id      BIGINT PRIMARY KEY,
    staked_nano  BIGINT NOT NULL DEFAULT 0,
    pending_nano BIGINT NOT NULL DEFAULT 0,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS bot_inline_cache (
    query_id    BIGINT PRIMARY KEY,
    bot_id      BIGINT NOT NULL DEFAULT 0,
    user_id     BIGINT NOT NULL DEFAULT 0,
    results_json JSONB NOT NULL DEFAULT '[]'::jsonb,
    next_offset TEXT NOT NULL DEFAULT '',
    cache_time  INT NOT NULL DEFAULT 60,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS bot_prepared_messages (
    id          TEXT PRIMARY KEY,
    bot_id      BIGINT NOT NULL DEFAULT 0,
    user_id     BIGINT NOT NULL DEFAULT 0,
    result_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    expire_date INT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS bot_callback_answers (
    query_id   BIGINT PRIMARY KEY,
    message    TEXT NOT NULL DEFAULT '',
    url        TEXT NOT NULL DEFAULT '',
    alert      BOOLEAN NOT NULL DEFAULT FALSE,
    cache_time INT NOT NULL DEFAULT 10
);

CREATE TABLE IF NOT EXISTS bot_preview_media (
    bot_id     BIGINT NOT NULL,
    lang_code  TEXT NOT NULL,
    media_key  TEXT NOT NULL,
    media_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    sort_order INT NOT NULL DEFAULT 0,
    date       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (bot_id, lang_code, media_key)
);

CREATE TABLE IF NOT EXISTS bot_widgets (
    widget_id   BIGINT PRIMARY KEY,
    bot_id      BIGINT NOT NULL DEFAULT 0,
    peer_type   SMALLINT NOT NULL DEFAULT 0,
    peer_id     BIGINT NOT NULL DEFAULT 0,
    msg_id      INT NOT NULL DEFAULT 0,
    public_data TEXT NOT NULL DEFAULT '',
    chat_data   TEXT NOT NULL DEFAULT '',
    hash        BIGINT NOT NULL DEFAULT 0,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
