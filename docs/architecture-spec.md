# nook アプリケーション全体仕様書（開発・スライド資料用）

本書は、フリマアプリ **nook** のプロダクト概要、システムアーキテクチャ、機能一覧、API・DB設計、UI/UXの工夫をまとめた全体仕様書です（発表用スライド作成や設計共有のベース資料）。

---

## 1. プロダクト概要

- **アプリ名**: `nook`（ヌーク）
- **コンセプト**: 「好きなものを、次の誰かへ。」—— ものと人をやさしくつなぐフリマアプリ
- **主な価値提供**:
  1. **かんたん・安心なフリマ体験**: 検索・カテゴリ絞り込み・お気に入り・購入・購入前〜取引完了まで一貫したメッセージスレッド。
  2. **AI（Gemini）による出品サポート**:
     - 価格相場ヒストグラムによる値付け支援
     - 商品情報からの説明文自動生成（雰囲気・文字数指定）
     - 出品画面に統合された専用 AI 相談チャット
     - 出品時のテキスト＋画像マルチモーダル安全チェック（禁止物・倫理違反の検出）
  3. **サイト案内チャットボット（実装予定）**: ユーザー向けガイドを知識ベースとし、回答と同時に目的ページへの遷移ボタンを提示するナビゲーション支援。

---

## 2. 技術スタック・インフラ構成

| レイヤー | 採用技術 | 役割 |
| --- | --- | --- |
| Frontend | React 19, TypeScript, Vite, React Router v7 | SPA・レスポンシブUI・クライアント状態管理 |
| Frontend Hosting | Vercel | フロントエンド配信 |
| Backend | Go (`net/http`), Clean Architecture風レイヤー構成 (`controller` / `usecase` / `dao` / `model`) | REST API・認証・ビジネスロジック |
| Backend Hosting | Google Cloud Run (Docker) | コンテナ実行環境 |
| Database | MySQL (Google Cloud SQL) | ユーザー・商品・画像・購入・会話・メッセージ・住所・セッション永続化 |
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
| `/` , `/browse` | `BrowsePage` | ヒーロー、カテゴリチップ、キーワード検索、並び替え、商品グリッド、お気に入り、クイックチャット／出品モーダル |
| `/products/:id` , `/purchase/:id` | `ProductPage` | 複数画像ギャラリー、購入ボタン、購入者向け「出品者にメッセージする」／出品者向け「この商品へのメッセージを見る」 |
| `/purchase/complete/:id` | `PurchaseCompletePage` | 購入完了画面・取引メッセージ開始導線 |
| `/sell` | `SellPage` | 2ステップ出品フォーム（情報登録→内容確認）、価格相場ヒストグラム、AI説明文生成、出品AI相談ペイン、AIモデレーション警告モーダル |
| `/sell/complete/:id` | `ListingCompletePage` | 出品完了画面 |
| `/messages` | `MessagesPage` | 会話一覧（すべて／出品商品／購入・相談タブ、商品別絞り込み対応）、チャット送受信、5分自動更新＋フォーカス更新＋手動更新 |
| `/profile/:tab?` | `ProfilePage` | マイページトップ、お気に入り、出品中、取引中、閲覧履歴、プロフィール（アバター変更）、お届け先住所、支払い方法（準備中）、各種設定 |
| `/login` , `/register` | `AuthPage` | ログイン・新規会員登録 |

---

## 4. バックエンド API 一覧

| Method & Path | 認証 | 機能 |
| --- | --- | --- |
| `GET /health` | 不要 | ヘルスチェック |
| `POST /api/auth/register` | 不要 | ユーザー登録（bcrypt ハッシュ化＋セッション発行） |
| `POST /api/auth/login` | 不要 | ログイン（セッション発行） |
| `GET /api/products` | 不要 | 商品一覧取得 |
| `GET /api/products/{id}` | 不要 | 商品詳細取得 |
| `GET /api/products/price-histogram` | 不要 | カテゴリ別価格相場ヒストグラム取得 |
| `POST /api/products` | 必要 | 商品出品 |
| `POST /api/uploads/images` | 必要 | 商品画像アップロード（GCS、JPEG/PNG/WebP、最大5枚・各5MB・合計15MB） |
| `POST /api/products/{id}/purchase` | 必要 | 商品購入（在庫更新＋購入履歴作成＋取引スレッド作成） |
| `GET /api/me/products` | 必要 | 自分の出品商品一覧 |
| `GET /api/me/purchases` | 必要 | 自分の購入履歴一覧 |
| `PUT /api/me/avatar` | 必要 | プロフィール画像（JPEG Data URL）更新 |
| `GET /api/me/address` | 必要 | お届け先住所取得 |
| `PUT /api/me/address` | 必要 | お届け先住所保存 |
| `POST /api/conversations` | 必要 | 商品に対する会話スレッド作成／取得 |
| `GET /api/conversations` | 必要 | 自分が関与する会話一覧（購入者・出品者両方） |
| `GET /api/conversations/{id}/messages` | 必要 | 会話内メッセージ一覧取得 |
| `POST /api/conversations/{id}/messages` | 必要 | メッセージ送信 |
| `POST /api/ai/description` | 必要 | Gemini による商品説明文自動生成 |
| `POST /api/ai/listing-chat` | 必要 | Gemini による出品相談チャット |
| `POST /api/ai/moderate-product` | 必要 | Gemini によるマルチモーダル禁止商品チェック |

---

## 5. データベース設計概要

ID には時系列ソート可能な **ULID（`CHAR(26)`）** を採用しています。

- **`users`**: ユーザー基本情報、`password_hash`（bcrypt）、`avatar_data`
- **`sessions`**: セッショントークンの SHA-256 ハッシュ、有効期限（7日間）
- **`user_shipping_addresses`**: ユーザーごとのお届け先住所
- **`items`**: 商品情報（`seller_id`, `title`, `price`, `details`, `category`, `quality`, `sold_status`: `available` / `in_transaction` / `sold` / `paused`）
- **`item_images`**: 商品に紐づく複数画像（`display_order` 順）
- **`purchases`**: 購入履歴（`item_id` にユニーク制約で二重購入を防止）
- **`conversations`**: 商品×購入者で一意（`UNIQUE(item_id, buyer_id)`）の会話スレッド
- **`messages`**: 会話内メッセージ（`conversation_id`, `sender_id`, `receiver_id`, `content`）

---

## 6. UI/UX・エンジニアリング上の工夫ポイント（スライド向け）

1. **出品体験の徹底サポート（AI × データ可視化）**
   - カテゴリ選択と同時に過去の価格分布をヒストグラム表示し、値付けの迷いを軽減。
   - Gemini で「雰囲気 × 文字数」を指定した説明文をワンクリック生成でき、隣に出品相談チャットを並べて対話しながらブラッシュアップ可能。
   - 出品直前にテキスト＋アップロード画像をマルチモーダル判定。危険物（薬品・武器等）には三角警告アイコン、動物など倫理違反には泣き顔（ぴえん）アイコンを表示し、直感的に注意喚起。
2. **出品者・購入者双方のスムーズなメッセージ導線**
   - 購入前の質問から購入後の取引連絡まで、同一スレッドでシームレスに継続。
   - 商品詳細・商品一覧・マイページ（出品中／閲覧履歴）のどこからでも、自分の出品商品なら「問い合わせを見る（出品者ビュー）」、他人の商品なら「メッセージする（購入者スレッド）」へ自動分岐。
   - ポーリング間隔を5分＋タブ復帰時自動更新＋手動「今すぐ更新」ボタンに最適化し、サーバー負荷と操作性を両立。
3. **認証・セッションとデモのしやすさ**
   - `sessionStorage` によるタブ独立セッション設計により、複数ウィンドウで出品者・購入者の2アカウント同時デモが可能。
4. **一貫したデザインシステムとSVGアイコン設計**
   - 役割別（商品カテゴリ／マイページメニュー／ボトムナビ／汎用UI）に整理された統一タッチのSVGアイコン体系と、中央アクセント付きの5タブボトムナビ（未読バッジ対応）。

---

## 7. 今後の拡張・ロードマップ

- **サイト案内チャットボット（次フェーズ実装）**: [site-guide.md](./site-guide.md) を `systemInstruction` に組み込み、Gemini Structured Outputs（JSON）で回答テキスト＋遷移ボタン（`action: { label, path }`）を返す案内アシスタント。
- **決済サービス連携**: Stripe 等の外部決済事業者連携による実決済・支払い方法登録。
- **取引フロー拡充**: 発送通知・受取評価・出品商品の編集／削除・ライト／ダークテーマ切替。
