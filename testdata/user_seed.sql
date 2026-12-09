-- Demo accounts for isolated development/verification databases.
-- Both accounts use the local-only password: password
START TRANSACTION;

INSERT INTO users (id, username, email, password_hash) VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FAV', 'Seed Buyer', 'buyer@example.test',
    '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FAW', 'Seed Seller', 'seller@example.test',
    '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy')
ON DUPLICATE KEY UPDATE id = id;

COMMIT;
