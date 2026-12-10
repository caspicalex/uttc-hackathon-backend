ALTER TABLE items
    ADD COLUMN subcategory VARCHAR(100) NOT NULL DEFAULT '' AFTER category,
    ADD INDEX idx_items_category_subcategory (category, subcategory);
