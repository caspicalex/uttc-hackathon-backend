ALTER TABLE users
    ADD COLUMN ai_auto_reply_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN ai_share_schedule_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN ai_schedule_note TEXT NULL,
    ADD COLUMN ai_faq_note TEXT NULL,
    ADD COLUMN no_pets BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN non_smoker BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN instant_buy_policy ENUM('unset', 'ok', 'ng') NOT NULL DEFAULT 'unset',
    ADD COLUMN price_negotiation_policy ENUM('unset', 'ok', 'ng') NOT NULL DEFAULT 'unset',
    ADD COLUMN last_active_at DATETIME NULL DEFAULT NULL;

ALTER TABLE messages
    ADD COLUMN is_ai_generated BOOLEAN NOT NULL DEFAULT FALSE;
