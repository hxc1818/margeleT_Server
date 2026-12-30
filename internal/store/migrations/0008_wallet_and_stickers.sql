ALTER TABLE wallets ALTER COLUMN backup_enabled SET DEFAULT TRUE;
UPDATE wallets SET backup_enabled = TRUE WHERE backup_enabled = FALSE AND mnemonic <> '';

CREATE TABLE IF NOT EXISTS remote_sticker_files (
    doc_id          BIGINT PRIMARY KEY,
    set_id          BIGINT NOT NULL DEFAULT 0,
    remote_file_id  TEXT NOT NULL,
    thumb_file_id   TEXT NOT NULL DEFAULT '',
    mime_type       TEXT NOT NULL DEFAULT 'image/webp',
    width           INT NOT NULL DEFAULT 512,
    height          INT NOT NULL DEFAULT 512,
    emoticon        TEXT NOT NULL DEFAULT '',
    is_animated     BOOLEAN NOT NULL DEFAULT FALSE,
    is_video        BOOLEAN NOT NULL DEFAULT FALSE,
    is_emoji        BOOLEAN NOT NULL DEFAULT FALSE,
    cached_blob_key TEXT NOT NULL DEFAULT '',
    file_size       BIGINT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_remote_sticker_files_set ON remote_sticker_files (set_id);
