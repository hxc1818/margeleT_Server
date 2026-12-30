-- Seed @wallet, @BotFather, and @Stickers so clicking built-in @username links resolves cleanly
INSERT INTO users (id, access_hash, phone, username, first_name, last_name, bio, is_bot, is_verified, is_premium)
VALUES
    (1985737506, 198573750601, '42779', 'wallet', 'Wallet', '', 'Official GRAM Wallet on margeleT Server', TRUE, TRUE, TRUE),
    (93372553, 9337255301, '42780', 'BotFather', 'BotFather', '', 'Create and manage bots on margeleT Server', TRUE, TRUE, FALSE),
    (429000, 42900001, '42781', 'Stickers', 'Stickers', '', 'Manage sticker packs on margeleT Server', TRUE, TRUE, FALSE)
ON CONFLICT DO NOTHING;

-- Persist client lang_pack alongside lang_code across session reconnects
ALTER TABLE auth_keys ADD COLUMN IF NOT EXISTS lang_pack TEXT NOT NULL DEFAULT '';
