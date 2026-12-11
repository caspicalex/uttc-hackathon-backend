# sotto. アプリケーション全体仕様書（開発・スライド資料用）

本書は、フリマアプリ **sotto.** のプロダクト概要、システムアーキテクチャ、機能一覧、API・DB設計、UI/UXの工夫をまとめた全体仕様書です（発表用スライド作成や設計共有のベース資料）。

---

## 1. プロダクト概要

- **アプリ名**: `sotto.``sotto.`（ソット）
- **コンセプト**: 「ことばで探せて、気負わず出せる。」—— AIがそっと寄り添うフリマアプリ
- **主な価値提供**:
  1. **次世代AI検索 & かんたん・安心なフリマ体験**:
     - Gemini Structured Outputs（厳密なホワイトリスト制約付き）による**自然文AI検索**（同義語・カテゴリ・予算展開＋関連度スコア順ソート）
     - 9大カテゴリ×43サブカテゴリの2段階絞り込み、商品情報テーブル・公開コメント・出品者プロフィール＆フォロー、LINE風リアクション＆既読プライバシー設定付きDM。
  2. **AI（Gemini）による出品サポート**:
     - サブカテゴリ優先＋5件未満大カテゴリフォールバックの**価格相場ヒストグラム**による値付け支援
     - 商品情報からの説明文自動生成（雰囲気・文字数指定）
     - 出品画面に統合された専用 AI 相談チャット
     - 出品時のテキスト＋画像マルチモーダル安全チェック（禁止物・倫理違反の検出）
  3. **サイト案内チャットボット**: [knowledge/faq.jsonl](./knowledge/faq.jsonl)（312件の多角的FAQによる軽量RAG検索）と [knowledge/site-guide.md](./knowledge/site-guide.md) を `//go:embed` で知識ベースとして組み込み、回答と同時に目的ページへの遷移ボタンを提示するナビゲーション支援。

---

## 2. 技術スタック・インフラ構成

| レイヤー | 採用技術 | 役割 |
| --- | --- | --- |
| Frontend | React 19, TypeScript, Vite (Lightning CSS), React Router v7 | SPA・レスポンシブUI・ライト/ダーク対応デザインシステム |
| Frontend Hosting | Vercel | フロントエンド配信・静的商品画像配信 |
| Backend | Go (`net/http`), Clean Architecture風レイヤー構成 (`controller` / `usecase` / `dao` / `model`) | REST API・認証・ビジネスロジック |
| Backend Hosting | Google Cloud Run (Docker) | コンテナ実行環境 |
| Database | MySQL (Google Cloud SQL) | ユーザー・商品・画像・コメント・フォロー・購入・会話・メッセージ・リアクション・住所・セッション永続化 |
| Object Storage | Google Cloud Storage (GCS) | 出品画像の保存・公開URL配信 |
| Generative AI | Google Cloud Vertex AI (Gemini) | 説明文生成、出品相談チャット、マルチモーダル商品モデレーション、案内チャットボット |

### システム構成図

```mermaid
flowchart LR
    User["ユーザー (Browser)"] --> FE["Frontend (React + Vite / Vercel)"]
    FE -->|"REST API (HTTPS / Bearer Token)"| BE["Backend API (Go / Cloud Run)"]
    BE --> DB["MySQL (Cloud SQL)"]
    BE --> GCS["Google Cloud Storage (商品画像)"]
    BE --> AI["Vertex AI (Gemini)"]
```

---

## 3. 画面構成・ルーティング一覧

| パス | コンポーネント | 概要 |
| --- | --- | --- |
| `/` , `/browse` | `BrowsePage` | ヒーロー、9大カテゴリ＋サブカテゴリピル2段階絞り込み、上部検索窓（`⌘K`→`/items`遷移）、新着アイテム（最大20件）、「すべて見る」導線 |
| `/items` | `ItemsCatalogPage` | **AI自然文検索 / 通常検索 切替**（`POST /api/ai/search` による関連度スコア順表示＋検索中アニメーション＋解釈バナー）、2段階カテゴリ絞り込み、並び替え、24件ページネーション |
| `/products/:id` , `/purchase/:id` | `ProductPage` | 複数画像ギャラリー、購入ボタン、非公開DMボタン、商品情報テーブル（カテゴリパンくず付き）、出品者カード、公開コメント欄 |
| `/users/:id` | `PublicProfilePage` | 公開出品者プロフィール（評価・出品数・フォロワー数・フォローボタン・販売中のみ表示＆カテゴリ絞り込み付き出品一覧） |
| `/purchase/complete/:id` | `PurchaseCompletePage` | 購入完了画面・取引メッセージ開始導線 |
| `/sell` | `SellPage` | 2ステップ出品フォーム（大カテゴリ×サブカテゴリ連動）、価格相場ヒストグラム、AI説明文生成、出品AI相談ペイン、AIモデレーション警告モーダル |
| `/sell/complete/:id` | `ListingCompletePage` | 出品完了画面 |
| `/messages` | `MessagesPage` | 会話一覧（すべて／出品商品／購入・相談タブ、商品別絞り込み）、チャット送受信、LINE風リアクション（6種）、既読表示、5分自動更新＋手動更新 |
| `/profile/:tab?` | `ProfilePage` | マイページトップ、お気に入り、出品中、取引中、閲覧履歴、プロフィール（アバター変更）、お届け先住所、支払い方法（準備中）、各種設定（テーマ・既読通知ON/OFF・通知） |
| `/login` , `/register` | `AuthPage` | ログイン・新規会員登録 |
| `/403` , `/404` , `/500` | `ErrorPage` | 各種エラー画面 |

---

## 4. バックエンド API 一覧

| Method & Path | 認証 | 機能 |
| --- | --- | --- |
| `GET /health` | 不要 | ヘルスチェック |
| `POST /api/auth/register` | 不要 | ユーザー登録（bcrypt ハッシュ化＋セッション発行） |
| `POST /api/auth/login` | 不要 | ログイン（セッション発行） |
| `GET /api/products` | 不要 | 商品一覧取得（`category` / `subcategory` 含む） |
| `GET /api/products/{id}` | 不要 | 商品詳細取得 |
| `GET /api/products/price-histogram` | 不要 | 価格相場ヒストグラム取得（`subcategory` 優先、5件未満なら `category` 全体へフォールバック） |
| `GET /api/products/{id}/comments` | 不要 | 商品の公開コメント一覧取得 |
| `POST /api/products/{id}/comments` | 必要 | 商品の公開コメント投稿 |
| `POST /api/products` | 必要 | 商品出品 |
| `POST /api/uploads/images` | 必要 | 商品画像アップロード（GCS、JPEG/PNG/WebP、最大5枚・各5MB・合計15MB） |
| `POST /api/products/{id}/purchase` | 必要 | 商品購入（在庫ロック更新＋購入履歴作成＋取引スレッド作成） |
| `POST /api/products/{id}/like` | 必要 | 商品をお気に入り（いいね）登録 |
| `DELETE /api/products/{id}/like` | 必要 | 商品のお気に入り（いいね）解除 |
| `GET /api/users/{id}` | 任意 | 公開出品者プロフィール・評価・フォロー数・出品商品一覧取得 |
| `POST /api/users/{id}/follow` | 必要 | 出品者フォロー |
| `DELETE /api/users/{id}/follow` | 必要 | 出品者フォロー解除 |
| `GET /api/me/products` | 必要 | 自分の出品商品一覧 |
| `GET /api/me/purchases` | 必要 | 自分の購入履歴一覧 |
| `GET /api/me/likes` | 必要 | 自分のお気に入り（いいね）商品一覧 |
| `PUT /api/me/avatar` | 必要 | プロフィール画像更新 |
| `GET /api/me/address` | 必要 | お届け先住所取得 |
| `PUT /api/me/address` | 必要 | お届け先住所保存 |
| `GET /api/me/preferences` | 必要 | ユーザー設定取得（`sendReadReceipts`） |
| `PUT /api/me/preferences` | 必要 | ユーザー設定更新（既読通知 ON/OFF） |
| `POST /api/conversations` | 必要 | 商品に対する会話スレッド作成／取得 |
| `GET /api/conversations` | 必要 | 自分が関与する会話一覧（購入者・出品者両方） |
| `GET /api/conversations/{id}/messages` | 必要 | 会話内メッセージ一覧取得（リアクション・既読情報付き、`sendReadReceipts=true` なら既読記録） |
| `POST /api/conversations/{id}/messages` | 必要 | メッセージ送信 |
| `PUT /api/messages/{id}/reaction` | 必要 | メッセージへのLINE風リアクション追加・変更・取消 |
| `POST /api/ai/description` | 必要 | Gemini による商品説明文自動生成 |
| `POST /api/ai/listing-chat` | 必要 | Gemini による出品相談チャット |
| `POST /api/ai/moderate-product` | 必要 | Gemini によるマルチモーダル禁止商品チェック |
| `POST /api/ai/search` | 不要 | Gemini Structured Outputs による検索意図解析（厳密なカテゴリ/サブカテゴリ制約＋同義語・価格帯抽出） |
| `POST /api/chat` | 不要 | サイト案内チャットボット（`knowledge/faq.jsonl` 312件軽量RAG＋`knowledge/site-guide.md` 参照＋遷移アクション提案） |

---

## 5. データベース設計概要

ID には時系列ソート可能な **ULID（`CHAR(26)`）** を採用しています。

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
    users ||--o{ size_estimations : "requests"

    items ||--o{ item_images : "has"
    items ||--o{ item_comments : "has"
    items ||--o{ likes : "liked_by"
    items ||--o| purchases : "sold_as"
    items ||--o{ conversations : "discussed_in"
    items ||--o{ messages : "related_to"
    items ||--o{ size_estimations : "measured_by"

    conversations ||--o{ messages : "contains"
    messages ||--o{ message_reactions : "has"

    users {
        CHAR_26 id PK
        VARCHAR_100 username
        VARCHAR_255 email UK
        VARCHAR_255 password_hash
        MEDIUMTEXT avatar_data
        BOOLEAN send_read_receipts
        DATETIME created_at
    }
    sessions {
        CHAR_64 token_hash PK
        CHAR_26 user_id FK
        DATETIME expires_at
    }
    user_addresses {
        CHAR_26 user_id PK
        VARCHAR_100 recipient_name
        VARCHAR_8 postal_code
        VARCHAR_20 prefecture
        VARCHAR_100 city
        VARCHAR_255 address_line1
        VARCHAR_20 phone_number
    }
    user_follows {
        CHAR_26 follower_id PK
        CHAR_26 followee_id PK
        DATETIME created_at
    }
    items {
        CHAR_26 id PK
        CHAR_26 seller_id FK
        VARCHAR_255 title
        INT price
        TEXT details
        VARCHAR_100 category
        VARCHAR_100 subcategory
        VARCHAR_30 quality
        VARCHAR_20 sold_status
        DATETIME created_at
    }
    item_images {
        CHAR_26 id PK
        CHAR_26 item_id FK
        VARCHAR_2048 image_path
        INT display_order
    }
    item_comments {
        CHAR_26 id PK
        CHAR_26 item_id FK
        CHAR_26 user_id FK
        TEXT content
        DATETIME created_at
    }
    likes {
        CHAR_26 user_id PK
        CHAR_26 item_id PK
    }
    purchases {
        CHAR_26 id PK
        CHAR_26 buyer_id FK
        CHAR_26 item_id UK
        INT purchase_price
        DATETIME created_at
    }
    conversations {
        CHAR_26 id PK
        CHAR_26 item_id FK
        CHAR_26 buyer_id FK
        CHAR_26 seller_id FK
        DATETIME created_at
    }
    messages {
        CHAR_26 id PK
        CHAR_26 conversation_id FK
        CHAR_26 item_id FK
        CHAR_26 sender_id FK
        CHAR_26 receiver_id FK
        TEXT content
        DATETIME read_at
        DATETIME created_at
    }
    message_reactions {
        CHAR_26 message_id PK
        CHAR_26 user_id PK
        VARCHAR_16 emoji
    }
    size_estimations {
        CHAR_26 id PK
        CHAR_26 user_id FK
        CHAR_26 item_id FK
        DECIMAL length_mm
        DECIMAL width_mm
        DECIMAL confidence
    }
```

- **`users`**: ユーザー基本情報、`password_hash`（bcrypt）、`avatar_data`、`send_read_receipts`（既読通知 ON/OFF）
- **`sessions`**: セッショントークンの SHA-256 ハッシュ、有効期限（7日間）
- **`user_addresses`**: ユーザーごとのお届け先住所
- **`user_follows`**: フォロー関係（`PRIMARY KEY(follower_id, followee_id)`、自己フォロー禁止制約）
- **`items`**: 商品情報（`seller_id`, `title`, `price`, `details`, `category`, `subcategory`, `quality`, `sold_status`、`idx_items_category_subcategory` 複合インデックス）
- **`item_images`**: 商品に紐づく複数画像（`display_order` 順）
- **`item_comments`**: 商品詳細ページの公開コメント（`item_id`, `user_id`, `content`, `created_at`）
- **`likes`**: お気に入り（いいね）登録（`PRIMARY KEY(user_id, item_id)`、DB永続化・別端末同期対応）
- **`purchases`**: 購入履歴（`item_id` にユニーク制約で二重購入を防止）
- **`conversations`**: 商品×購入者で一意（`UNIQUE(item_id, buyer_id)`）の会話スレッド
- **`messages`**: 会話内メッセージ（`conversation_id`, `sender_id`, `receiver_id`, `content`, `read_at`）
- **`message_reactions`**: メッセージへのリアクション（`PRIMARY KEY(message_id, user_id)`, `emoji`）

---

## 6. UI/UX・エンジニアリング上の工夫ポイント（スライド向け）

1. **出品体験の徹底サポート（AI × データ可視化）**
   - 9大カテゴリ×43サブカテゴリの2段階選択と連動し、サブカテゴリ5件以上ならサブカテゴリ単位・5件未満なら大カテゴリ全体へ自動フォールバックする価格相場ヒストグラムを表示。
   - Gemini で「雰囲気 × 文字数」を指定した説明文をワンクリック生成でき、隣に出品相談チャットを並べて対話しながらブラッシュアップ可能。
   - 出品直前にテキスト＋アップロード画像をマルチモーダル判定。危険物・倫理違反を直感的に注意喚起。
2. **メルカリに学んだ情報密度と公開／非公開コミュニケーション分離**
   - 商品詳細ページに「商品情報テーブル（カテゴリパンくず連動）」「出品者カード（評価・出品数・フォロワー数）」「公開コメント欄」を配置し、1対1の「非公開DM」と明確に分離。
   - `/users/:id` の公開出品者プロフィール画面からフォローや販売中商品の絞り込みが可能。
3. **LINE風メッセージ体験とプライバシー配慮**
   - 6種類のリアクションアイコン（👍 ❤️ 😊 😂 😮 🙏）による手軽な応答と、送信側への「既読」表示。
   - `/profile/settings` から「既読を相手に伝える」ON/OFF を DB 永続化で切り替え可能。
4. **安全なAI検索アーキテクチャと一貫したデザインシステム**
   - AI に生 SQL を書かせず、厳密なホワイトリスト制約付きの JSON 構造化出力（`POST /api/ai/search`）→ スコアリング検索にすることで、SQLインジェクション・ハルシネーションを完全防止しつつ「服」→「ドレス・パンツ・シャツ」等の自然文検索を実現。
   - 7段階の余白トークン（`--space-1`〜`--space-7`）・5段階の文字サイズ・純黒／純白を避けたグリーン系ニュートラル配色でライト／ダーク両モードを統一。
   - 異常系（ローディング・エラー・空状態・404/500ページ・アクションエラーの画面下部トースト通知）を全画面で網羅。

---

## 7. 今後の拡張・ロードマップ

- **決済サービス連携**: Stripe 等の外部決済事業者連携による実決済・支払い方法登録。
- **取引フロー拡充**: 発送通知・配送追跡・受取評価（レビュー投稿）・出品商品の編集／削除。
- **リアルタイム通信**: WebSocket / SSE によるメッセージ・既読・リアクションの即時反映。
