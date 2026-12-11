# Docs for API

本ドキュメントは `sotto.` バックエンド REST API のエンドポイント・認証・リクエスト/レスポンス形式・エラー仕様を定義する。

- **Source of Truth**: `cmd/server/server.go`, `internal/controller/*.go`, `internal/middleware/auth.go`, `internal/model/errors.go`
- **関連ドキュメント**: [インデックス](../README.md) / [バックエンド設計](backend_spec.md) / [DB設計](db_spec.md) / [AI機能仕様](ai_spec.md)

---

## エンドポイント一覧

| Method | Path | 認証 | 概要 |
| --- | --- | --- | --- |
| `GET` | `/health` | 不要 | ヘルスチェック |
| `POST` | `/api/auth/register` | 不要 | ユーザー登録・セッション発行 |
| `POST` | `/api/auth/login` | 不要 | ログイン・セッション発行 |
| `GET` | `/api/products` | 不要 | 販売中（`available`）商品一覧取得 |
| `GET` | `/api/products/price-histogram` | 不要 | カテゴリ/サブカテゴリ別価格相場ヒストグラム取得 |
| `GET` | `/api/products/{id}` | 不要 | 商品詳細取得（複数画像含む） |
| `POST` | `/api/products` | 必要 | 商品出品 |
| `POST` | `/api/products/{id}/purchase` | 必要 | 商品購入（在庫ロック・購入履歴・取引スレッド生成。出品者のAI自動応答ON時はお礼メッセージを自動送信） |
| `POST` | `/api/products/{id}/like` | 必要 | お気に入り（いいね）登録（冪等） |
| `DELETE` | `/api/products/{id}/like` | 必要 | お気に入り（いいね）解除（冪等） |
| `GET` | `/api/products/{id}/comments` | 不要 | 公開コメント一覧取得 |
| `POST` | `/api/products/{id}/comments` | 必要 | 公開コメント投稿 |
| `POST` | `/api/uploads/images` | 必要 | 商品画像アップロード（MySQL `uploaded_images` へ保存し配信URLを返却） |
| `GET` | `/api/uploads/images/{id}` | 不要 | DB保存された商品画像のバイナリ配信（キャッシュヘッダー付き） |
| `GET` | `/api/users/{id}` | 任意 | 公開出品者プロフィール・公開バッジ（ペット/喫煙/即購入/値下げ）・出品一覧取得（AI自動応答ON/OFFは非公開） |
| `POST` | `/api/users/{id}/follow` | 必要 | 出品者フォロー（冪等） |
| `DELETE` | `/api/users/{id}/follow` | 必要 | 出品者フォロー解除（冪等） |
| `GET` | `/api/me/products` | 必要 | 自分の出品商品一覧 |
| `GET` | `/api/me/purchases` | 必要 | 自分の購入履歴一覧 |
| `GET` | `/api/me/likes` | 必要 | 自分のお気に入り（いいね）商品一覧 |
| `PUT` | `/api/me/avatar` | 必要 | プロフィール画像（Data URL）更新・削除 |
| `GET` | `/api/me/address` | 必要 | お届け先住所取得 |
| `PUT` | `/api/me/address` | 必要 | お届け先住所登録・更新 |
| `GET` | `/api/me/preferences` | 必要 | ユーザー設定取得（既読通知・プロフィールバッジ・DM AI自動応答設定/日程メモ/FAQメモ） |
| `PUT` | `/api/me/preferences` | 必要 | ユーザー設定更新（部分更新対応） |
| `POST` | `/api/conversations` | 必要 | 商品に対する会話スレッド作成／既存取得 |
| `GET` | `/api/conversations` | 必要 | 関与する会話一覧（相手のオンライン／離席状態・離席時AI案内フラグ付き） |
| `GET` | `/api/conversations/{id}/messages` | 必要 | 会話内メッセージ一覧（既読記録・リアクション・`isAiGenerated`付き） |
| `POST` | `/api/conversations/{id}/messages` | 必要 | メッセージ送信（受信者のAI自動応答ON時は `autoReply` を即座に生成・返却） |
| `PUT` | `/api/messages/{id}/reaction` | 必要 | メッセージリアクション追加・変更・取消 |
| `POST` | `/api/ai/description` | 必要 | Gemini による9カテゴリ別構造化商品説明文生成（見出し形式・書籍フォーマット対応） |
| `POST` | `/api/ai/listing-chat` | 必要 | Gemini による出品相談チャット |
| `POST` | `/api/ai/moderate-product` | 必要 | Gemini によるマルチモーダル禁止商品判定 |
| `POST` | `/api/ai/search` | 不要 | Gemini Structured Outputs による自然文検索意図解析 |
| `POST` | `/api/chat` | 不要 | サイト案内チャットボット |

---

## 共通仕様

### 認証方式
DB セッションベースの Bearer 認証。ログイン／登録時に発行されたトークンを `Authorization` ヘッダーに付与する（サーバー側は SHA-256 ハッシュのみ保持、有効期限 7 日間）。

```http
Authorization: Bearer <session_token>
```

- **必須認証 (`RequireAuth`)**: 未付与・無効・期限切れ時は `401 Unauthorized`。
- **任意認証 (`OptionalAuth`)**: トークンが有効な場合のみコンテキストへユーザーを注入（`GET /api/users/{id}` の `isFollowing` 判定などに使用）。

### リクエスト制約
- JSON ボディ上限は **1 MiB**（`http.MaxBytesReader`）。
- `json.Decoder.DisallowUnknownFields()` を有効化しており、未定義フィールドや複数 JSON オブジェクト送信時は `400 Bad Request`。
- 画像アップロード (`POST /api/uploads/images`) およびマルチモーダル判定 (`POST /api/ai/moderate-product`) は `multipart/form-data`（JPEG / PNG / WebP、1枚 5MB・合計 15MB・最大 5 枚）。

### エラーレスポンス形式
```json
{
  "error": "エラーメッセージ（日本語）"
}
```

| HTTP Status | 内部 sentinel error | 発生条件 |
| --- | --- | --- |
| `400` | `model.ErrInvalid` | バリデーション違反、JSON 構文エラー、未定義フィールド |
| `401` | `model.ErrUnauthorized` | 未認証、セッション無効／期限切れ、ログイン認証失敗 |
| `403` | `model.ErrForbidden` | 会話非参加者などリソース操作権限なし |
| `404` | `model.ErrNotFound` | 対象商品・ユーザー・会話が存在しない |
| `409` | `model.ErrConflict` | メール重複、売切商品の購入、自己商品の購入、自己フォロー |
| `413` | `model.ErrPayloadTooLarge` | 画像容量上限超過 |
| `502` | `model.ErrUpstream` | Vertex AI / GCS 等の外部サービスエラー |
| `503` | `model.ErrUnavailable` | `GCS_BUCKET` 等の必須設定未構成 |
| `500` | その他 | 予期しない DB / サーバー内部エラー |

---

## 主要リソース定義

### Product
```json
{
  "id": "01J...",
  "title": "スニーカー",
  "description": "試着のみです。",
  "price": 5800,
  "category": "ファッション",
  "subcategory": "靴・スニーカー",
  "quality": "未使用に近い",
  "soldStatus": "available",
  "imagePath": "https://storage.googleapis.com/<bucket>/items/01J....jpg",
  "imagePaths": ["https://storage.googleapis.com/<bucket>/items/01J....jpg"],
  "sellerId": "01J...",
  "sellerUsername": "yuki",
  "createdAt": "2026-12-11T09:00:00Z"
}
```
- `soldStatus`: `available` | `in_transaction` | `sold` | `paused`

### LikeStatus (`POST/DELETE /api/products/{id}/like`)
```json
{
  "liked": true,
  "likeCount": 3
}
```

### PriceHistogram (`GET /api/products/price-histogram?category=...&subcategory=...`)
- `subcategory` 指定時、該当件数が **5 件未満** の場合は自動で `category` 全体へフォールバックし `fallbackToCategory: true` を返す。
```json
{
  "category": "ファッション",
  "subcategory": "靴・スニーカー",
  "fallbackToCategory": false,
  "sampleSize": 18,
  "minPrice": 1200,
  "maxPrice": 14800,
  "buckets": [
    { "minPrice": 0, "maxPrice": 2999, "count": 4 }
  ]
}
```

### Message & Reaction (`PUT /api/messages/{id}/reaction`)
- 許可絵文字ホワイトリスト：`👍`, `❤️`, `😊`, `😂`, `😮`, `🙏`（空文字 `""` 送信でリアクション取消）。
- 1 ユーザー 1 メッセージにつき最大 1 リアクション（上書き更新）。
