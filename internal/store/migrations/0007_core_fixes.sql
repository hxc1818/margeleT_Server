-- Seed @PremiumBot so clients can open PremiumBot and receive interactive GRAM invoices
INSERT INTO users (id, access_hash, phone, username, first_name, last_name, bio, is_bot, is_verified, is_premium)
VALUES (5314653481, 531465348101, '42778', 'PremiumBot', 'Premium Bot', '', 'Official Telegram Premium checkout using GRAM', TRUE, TRUE, TRUE)
ON CONFLICT (id) DO NOTHING;

-- Persistent secret chat QTS queue so offline encrypted messages survive updates.getDifference
CREATE TABLE IF NOT EXISTS secret_qts_updates (
    user_id   BIGINT NOT NULL,
    qts       INT NOT NULL,
    update_tl BYTEA NOT NULL,
    date      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, qts)
);

CREATE INDEX IF NOT EXISTS idx_secret_qts_user_qts ON secret_qts_updates (user_id, qts);

-- Separate caller/callee DH keys and protocol negotiation JSON for 1:1 VoIP calls
ALTER TABLE phone_calls ADD COLUMN IF NOT EXISTS g_b BYTEA;
ALTER TABLE phone_calls ADD COLUMN IF NOT EXISTS admin_protocol_json JSONB NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE phone_calls ADD COLUMN IF NOT EXISTS participant_protocol_json JSONB NOT NULL DEFAULT '{}'::jsonb;
