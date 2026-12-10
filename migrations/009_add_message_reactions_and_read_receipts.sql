ALTER TABLE users
    ADD COLUMN send_read_receipts BOOLEAN NOT NULL DEFAULT TRUE;

ALTER TABLE messages
    ADD COLUMN read_at DATETIME NULL DEFAULT NULL;

CREATE TABLE message_reactions (
    message_id CHAR(26) NOT NULL,
    user_id CHAR(26) NOT NULL,
    emoji VARCHAR(16) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (message_id, user_id),
    CONSTRAINT fk_message_reactions_message FOREIGN KEY (message_id) REFERENCES messages(id) ON DELETE CASCADE,
    CONSTRAINT fk_message_reactions_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_message_reactions_message (message_id)
);
