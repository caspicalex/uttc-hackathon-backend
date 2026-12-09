-- Demo items for isolated development/verification databases.
START TRANSACTION;

INSERT INTO items
    (id, seller_id, title, price, details, category, quality, sold_status)
VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FAX', '01ARZ3NDEKTSV4RRFFQ69G5FAW',
    'Seed available item', 1200, 'Available item for local API testing.',
    'sample', 'good', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FAY', '01ARZ3NDEKTSV4RRFFQ69G5FAW',
    'Seed sold item', 800, 'Sold item for purchase-history testing.',
    'sample', 'used', 'sold')
ON DUPLICATE KEY UPDATE id = id;

COMMIT;
