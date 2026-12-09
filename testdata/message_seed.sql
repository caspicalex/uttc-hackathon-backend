-- Seeded conversation remains available on an available demo item so it can be
-- opened from the product list. Safe to rerun after the user and product seeds.
SET NAMES utf8mb4;
START TRANSACTION;

INSERT INTO conversations (id, item_id, buyer_id, seller_id) VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FB0', '01ARZ3NDEKTSV4RRFFQ69G5FAY',
    '01ARZ3NDEKTSV4RRFFQ69G5FAV', '01ARZ3NDEKTSV4RRFFQ69G5FAW'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB2', '01ARZ3NDEKTSV4RRFFQ69G5FAX',
    '01ARZ3NDEKTSV4RRFFQ69G5FAV', '01ARZ3NDEKTSV4RRFFQ69G5FAW')
ON DUPLICATE KEY UPDATE id = id;

SET @seed_conversation_id = (
    SELECT id FROM conversations
    WHERE item_id = '01ARZ3NDEKTSV4RRFFQ69G5FAX'
      AND buyer_id = '01ARZ3NDEKTSV4RRFFQ69G5FAV'
);

INSERT INTO messages
    (id, conversation_id, item_id, sender_id, receiver_id, content)
VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FB3', @seed_conversation_id,
    '01ARZ3NDEKTSV4RRFFQ69G5FAX', '01ARZ3NDEKTSV4RRFFQ69G5FAV',
    '01ARZ3NDEKTSV4RRFFQ69G5FAW', 'こんにちは。こちらの商品はまだ購入できますか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB4', @seed_conversation_id,
    '01ARZ3NDEKTSV4RRFFQ69G5FAX', '01ARZ3NDEKTSV4RRFFQ69G5FAW',
    '01ARZ3NDEKTSV4RRFFQ69G5FAV', 'はい、購入いただけます。ご検討ください。')
ON DUPLICATE KEY UPDATE id = id;

COMMIT;
