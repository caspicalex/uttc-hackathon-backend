/*
- This test file is made by GitHub Copilot.
- Development/test fixtures only. Apply once to a dedicated local/test database.
- Both seeded users can log in with the password: password
*/

START TRANSACTION;

INSERT INTO users (id, username, email, password_hash) VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FAV', 'Seed Buyer', 'buyer@example.test',
    '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FAW', 'Seed Seller', 'seller@example.test',
    '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy');

INSERT INTO items
    (id, seller_id, title, price, details, category, quality, sold_status)
VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FAX', '01ARZ3NDEKTSV4RRFFQ69G5FAW',
    'Seed available item', 1200, 'Available item for local API testing.',
    'sample', 'good', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FAY', '01ARZ3NDEKTSV4RRFFQ69G5FAW',
    'Seed sold item', 800, 'Sold item for purchase-history testing.',
    'sample', 'used', 'sold');

INSERT INTO purchases (id, buyer_id, item_id, purchase_price) VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FAZ', '01ARZ3NDEKTSV4RRFFQ69G5FAV',
    '01ARZ3NDEKTSV4RRFFQ69G5FAY', 800);

INSERT INTO conversations (id, item_id, buyer_id, seller_id) VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FB0', '01ARZ3NDEKTSV4RRFFQ69G5FAY',
    '01ARZ3NDEKTSV4RRFFQ69G5FAV', '01ARZ3NDEKTSV4RRFFQ69G5FAW');

INSERT INTO messages
    (id, conversation_id, item_id, sender_id, receiver_id, content)
VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FB1', '01ARZ3NDEKTSV4RRFFQ69G5FB0',
    '01ARZ3NDEKTSV4RRFFQ69G5FAY', '01ARZ3NDEKTSV4RRFFQ69G5FAV',
    '01ARZ3NDEKTSV4RRFFQ69G5FAW', 'Hello from the seed conversation.');

COMMIT;
