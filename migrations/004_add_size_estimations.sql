ALTER TABLE items
    ADD COLUMN length_mm DECIMAL(8,2) NULL,
    ADD COLUMN width_mm DECIMAL(8,2) NULL;

CREATE TABLE size_estimations (
    id CHAR(26) PRIMARY KEY,
    user_id CHAR(26) NOT NULL,
    item_id CHAR(26) NULL,
    image_path VARCHAR(2048) NOT NULL,
    length_mm DECIMAL(8, 2) NOT NULL,
    width_mm DECIMAL(8, 2) NOT NULL,
    confidence DECIMAL(5, 4) NULL,
    model_name VARCHAR(100) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_size_estimations_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_size_estimations_item FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE SET NULL,
    CONSTRAINT chk_size_estimations_length CHECK (length_mm > 0),
    CONSTRAINT chk_size_estimations_width CHECK (width_mm > 0),
    CONSTRAINT chk_size_estimations_confidence CHECK (confidence IS NULL OR (confidence >= 0 AND confidence <= 1)),
    INDEX idx_size_estimations_item_created (item_id, created_at),
    INDEX idx_size_estimations_user_created (user_id, created_at)
);
