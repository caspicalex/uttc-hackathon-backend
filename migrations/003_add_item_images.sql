CREATE TABLE item_images (
    id CHAR(26) PRIMARY KEY,
    item_id CHAR(26) NOT NULL,
    image_path VARCHAR(2048) NOT NULL,
    display_order INT NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_item_images_item FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE,
    INDEX idx_item_images_order (item_id, display_order)
);