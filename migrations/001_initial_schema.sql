CREATE TABLE users (
    id CHAR(26) PRIMARY KEY,
    username VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE items (
    id CHAR(26) PRIMARY KEY,
    seller_id CHAR(26) NOT NULL,
    title VARCHAR(255) NOT NULL,
    price INT NOT NULL,
    details TEXT NOT NULL,
    category VARCHAR(100) NOT NULL,
    quality VARCHAR(30) NOT NULL,
    sold_status VARCHAR(20) NOT NULL DEFAULT 'available',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_items_seller FOREIGN KEY (seller_id) REFERENCES users(id),
    CONSTRAINT chk_items_price CHECK (price > 0),
    CONSTRAINT chk_items_sold_status CHECK (sold_status IN ('available', 'in_transaction', 'sold', 'paused')),
    INDEX idx_items_status_created (sold_status, created_at),
    INDEX idx_items_seller_created (seller_id, created_at)
);

CREATE TABLE purchases (
    id CHAR(26) PRIMARY KEY,
    buyer_id CHAR(26) NOT NULL,
    item_id CHAR(26) NOT NULL UNIQUE,
    purchase_price INT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_purchases_buyer FOREIGN KEY (buyer_id) REFERENCES users(id),
    CONSTRAINT fk_purchases_item FOREIGN KEY (item_id) REFERENCES items(id),
    CONSTRAINT chk_purchases_price CHECK (purchase_price > 0),
    INDEX idx_purchases_buyer_created (buyer_id, created_at)
);

CREATE TABLE conversations (
    id CHAR(26) PRIMARY KEY,
    item_id CHAR(26) NOT NULL,
    buyer_id CHAR(26) NOT NULL,
    seller_id CHAR(26) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_conversations_item FOREIGN KEY (item_id) REFERENCES items(id),
    CONSTRAINT fk_conversations_buyer FOREIGN KEY (buyer_id) REFERENCES users(id),
    CONSTRAINT fk_conversations_seller FOREIGN KEY (seller_id) REFERENCES users(id),
    CONSTRAINT uq_conversations_item_buyer UNIQUE (item_id, buyer_id),
    INDEX idx_conversations_buyer (buyer_id, created_at),
    INDEX idx_conversations_seller (seller_id, created_at)
);

CREATE TABLE messages (
    id CHAR(26) PRIMARY KEY,
    conversation_id CHAR(26) NOT NULL,
    item_id CHAR(26) NOT NULL,
    sender_id CHAR(26) NOT NULL,
    receiver_id CHAR(26) NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_messages_conversation FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE CASCADE,
    CONSTRAINT fk_messages_item FOREIGN KEY (item_id) REFERENCES items(id),
    CONSTRAINT fk_messages_sender FOREIGN KEY (sender_id) REFERENCES users(id),
    CONSTRAINT fk_messages_receiver FOREIGN KEY (receiver_id) REFERENCES users(id),
    INDEX idx_messages_conversation_created (conversation_id, created_at),
    INDEX idx_messages_sender_created (sender_id, created_at),
    INDEX idx_messages_receiver_created (receiver_id, created_at)
);

CREATE TABLE likes (
    user_id CHAR(26) NOT NULL,
    item_id CHAR(26) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, item_id),
    CONSTRAINT fk_likes_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_likes_item FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE
);
