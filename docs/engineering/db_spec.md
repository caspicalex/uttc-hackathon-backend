# Docs for DB

本ドキュメントには SQL マイグレーションから自明でない設計意図・制約・インデックス戦略を記録する。

- **Source of Truth**: `migrations/001_initial_schema.sql` 〜 `011_add_uploaded_images.sql`, `internal/db/mysql.go`, `internal/dao/*.go`
- **関連ドキュメント**: [インデックス](../README.md) / [API仕様](api_spec.md) / [バックエンド設計](backend_spec.md) / [AI機能仕様](ai_spec.md)

---

## ER 図

```mermaid
erDiagram
    users ||--o{ sessions : "has"
    users ||--o| user_addresses : "has"
    users ||--o{ user_follows : "follower"
    users ||--o{ user_follows : "followee"
    users ||--o{ items : "sells"
    users ||--o{ item_comments : "writes"
    users ||--o{ likes : "likes"
    users ||--o{ purchases : "buys"
    users ||--o{ conversations : "buyer_or_seller"
    users ||--o{ messages : "sends_or_receives"
    users ||--o{ message_reactions : "reacts"

    items ||--o{ item_images : "has"
    items ||--o{ item_comments : "has"
    items ||--o{ likes : "liked_by"
    items ||--o| purchases : "sold_as"
    items ||--o{ conversations : "discussed_in"
    items ||--o{ messages : "related_to"
    items |o--o{ size_estimations : "measured_by"

    conversations ||--o{ messages : "contains"
    messages ||--o{ message_reactions : "has"
```

---

## 共通設計方針

- **主キーに ULID (`CHAR(26)`) を採用**：単調増加性があるため InnoDB のクラスタインデックス断片化を防ぎつつ、推測不可能な URL 安全 ID を実現。
- **金額は `INT`（円単位）**：`CHECK (price > 0)` で不正値を DB レベルでも防御。
- **時刻は UTC 保存**：MySQL ドライバー側で `ParseTime=true`, `Loc=time.UTC` を強制し、タイムゾーン差異を排除。

---

## テーブル一覧と設計意図

| テーブル | PK / 主要制約 | 役割・設計上の注意点 |
| --- | --- | --- |
| `users` | `PK(id)`, `UNIQUE(email)` | ユーザー基本情報。`password_hash` は bcrypt、`avatar_data` は Data URL (`MEDIUMTEXT`)、`send_read_receipts` で既読送信設定、プロフィールバッジ（`no_pets`, `non_smoker`, `instant_buy_policy`, `price_negotiation_policy`）、DM AI自動応答設定（`ai_auto_reply_enabled`, `ai_share_schedule_enabled`, `ai_schedule_note`, `ai_faq_note`、公開プロフィールには非公開）、およびオンライン判定用 `last_active_at` を保持。 |
| `sessions` | `PK(token_hash)` | セッショントークンの SHA-256 ハッシュ (`CHAR(64)`) と有効期限 `expires_at` を管理。 |
| `user_addresses` | `PK(user_id)` | ユーザーあたり 1 件のお届け先住所。 |
| `user_follows` | `PK(follower_id, followee_id)` | 出品者フォロー関係。自己フォロー禁止制約 (`CHECK (follower_id <> followee_id)`) および複合 PK で重複防止。 |
| `items` | `PK(id)`, `CHECK(sold_status IN ...)` | 出品商品。`sold_status` は `available` / `in_transaction` / `sold` / `paused` の 4 状態。`category` + `subcategory` の 2 階層で分類。 |
| `item_images` | `PK(id)`, `FK(item_id)` | 商品の複数画像（最大 5 枚）。`display_order` で表示順を制御。 |
| `item_comments` | `PK(id)`, `FK(item_id, user_id)` | 商品詳細ページの公開コメント。DM とは明確に分離。 |
| `likes` | `PK(user_id, item_id)` | お気に入り（いいね）。複合 PK により二重登録を防止し、`ON DELETE CASCADE` で整合性を維持。 |
| `purchases` | `PK(id)`, `UNIQUE(item_id)` | 購入履歴。`item_id` の UNIQUE 制約＋トランザクション内 `UPDATE items ... WHERE sold_status = 'available'` で同時購入レースコンディションを防止。`purchase_price` に購入時点価格のスナップショットを保持。 |
| `conversations` | `PK(id)`, `UNIQUE(item_id, buyer_id)` | 商品 × 購入検討者で一意の DM スレッド。購入前の相談から購入後の取引連絡まで同一スレッドを継続利用。 |
| `messages` | `PK(id)`, `FK(conversation_id)` | DM メッセージ本文。`read_at` で既読時刻を記録（受信者が `send_read_receipts=true` の場合のみ更新）。`is_ai_generated` で AI 自動応答（離席時返信・購入直後お礼）と本人送信を区別。 |
| `message_reactions` | `PK(message_id, user_id)` | LINE 風リアクション。1 ユーザー 1 メッセージ 1 件に制約。 |
| `size_estimations` | `PK(id)` | 将来拡張用（画像からのサイズ推定ログ保存領域）。 |
| `uploaded_images` | `PK(id)` | アップロードされた商品画像バイナリ（`MEDIUMBLOB`、最大5MB/枚）と MIME タイプ（JPEG / PNG / WebP）を MySQL に直接保存し、`GET /api/uploads/images/{id}` で配信。 |

---

## インデックス戦略

| テーブル | インデックス名 | カラム | 用途 |
| --- | --- | --- | --- |
| `items` | `idx_items_status_created` | `(sold_status, created_at)` | トップ・カタログの販売中商品新着順取得 |
| `items` | `idx_items_seller_created` | `(seller_id, created_at)` | 出品者の出品一覧・公開プロフィール取得 |
| `items` | `idx_items_category_subcategory` | `(category, subcategory)` | 価格相場ヒストグラム集計・2段階カテゴリ絞り込み |
| `purchases` | `idx_purchases_buyer_created` | `(buyer_id, created_at)` | マイページ購入履歴取得 |
| `conversations` | `idx_conversations_buyer`, `idx_conversations_seller` | `(buyer_id, created_at)`, `(seller_id, created_at)` | メッセージ一覧のロール別取得 |
| `messages` | `idx_messages_conversation_created` | `(conversation_id, created_at)` | スレッド内メッセージ時系列取得 |

---

## マイグレーション履歴

| ファイル | 内容 |
| --- | --- |
| `001_initial_schema.sql` | `users`, `items`, `purchases`, `conversations`, `messages`, `likes` |
| `002_add_sessions.sql` | `sessions` テーブル追加 |
| `003_add_item_images.sql` | `item_images` テーブル追加（複数画像対応） |
| `004_add_size_estimations.sql` | `size_estimations` および `items.length_mm / width_mm` 追加 |
| `005_add_user_avatar.sql` | `users.avatar_data` 追加 |
| `006_add_user_shipping_addresses.sql` | `user_addresses` テーブル追加 |
| `007_add_item_subcategory.sql` | `items.subcategory` + `idx_items_category_subcategory` 追加 |
| `008_add_item_comments_and_follows.sql` | `item_comments`, `user_follows` テーブル追加 |
| `009_add_message_reactions_and_read_receipts.sql` | `message_reactions`, `messages.read_at`, `users.send_read_receipts` 追加 |
| `010_add_dm_ai_and_profile_badges.sql` | `users` に DM AI自動応答設定・日程/FAQメモ・プロフィールバッジ（ペット/喫煙/即購入/値下げ）・`last_active_at`、`messages.is_ai_generated` 追加 |
| `011_add_uploaded_images.sql` | `uploaded_images` テーブル追加（商品画像の MySQL DB 保存対応） |
