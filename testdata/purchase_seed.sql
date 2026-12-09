-- A demo purchase for isolated development/verification databases.
START TRANSACTION;

INSERT INTO purchases (id, buyer_id, item_id, purchase_price) VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FAZ', '01ARZ3NDEKTSV4RRFFQ69G5FAV',
    '01ARZ3NDEKTSV4RRFFQ69G5FAY', 800)
ON DUPLICATE KEY UPDATE id = id;

COMMIT;
