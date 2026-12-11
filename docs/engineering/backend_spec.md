# Docs for backend

本ドキュメントは Go バックエンドにおけるレイヤー構成・設計判断・環境変数・外部連携・セキュリティ要件を記録する。

- **Source of Truth**: `cmd/api/main.go`, `cmd/server/server.go`, `internal/config/config.go`, `internal/middleware/*.go`, `Dockerfile`, `deploy.sh`
- **関連ドキュメント**: [インデックス](../README.md) / [API仕様](api_spec.md) / [DB設計](db_spec.md) / [AI機能仕様](ai_spec.md) / フロントエンド設計（別リポジトリ `frontend/docs/README.md`）

---

## レイヤー構成（Clean Architecture 指向）

依存方向は常に外側 → 内側（`controller` → `usecase` → `dao` / `ai` / `storage` → `model`）に統一し、`usecase` はインターフェース越しに `dao` を参照することで DB なしの単体テストを可能にしている。

```text
cmd/
  api/main.go          # エントリポイント（Config読込・MySQL接続・Graceful Shutdown）
  server/server.go     # DI配線・ルーティング登録・ミドルウェア適用
internal/
  config/              # 環境変数ロード・デフォルト値解決
  db/                  # MySQL コネクションプール初期化（TCP / Cloud SQL Unix Socket両対応）
  middleware/          # CORS / RequireAuth / OptionalAuth
  controller/          # HTTP デコード・認可コンテキスト抽出・JSONレスポンス変換
  usecase/             # ビジネスロジック・入力バリデーション・ID採番
  dao/                 # SQLクエリ・トランザクション制御
  model/               # ドメインモデル・バリデータ・sentinel errors
  ai/                  # Vertex AI (Gemini) REST クライアント・プロンプト・構造化出力パーサ
  storage/             # 商品画像ストレージ（MySQL DB保存: DBImageStorage / GCS実装）
docs/                  # 設計仕様書 + //go:embed されるサイトガイド
migrations/            # MySQL DDL マイグレーション（001〜011）
```

---

## ルーティング・認証・認可方針

- Go 標準ライブラリ `net/http` の `http.ServeMux`（メソッド＋パスパラメータ構文）を採用し、外部 Web フレームワーク依存を排除。
- **認証（Authentication）**：`middleware.RequireAuth` / `middleware.OptionalAuth` が `Authorization: Bearer <token>` を検証し、`context.Context` に `model.User` を格納する。
- **認可（Authorization）**：リソース所有者・会話参加者・購入可否（自己購入禁止等）の判定は **Usecase / DAO 層** で実施する。ミドルウェアでの二重クエリを防ぎ、業務ルールを Usecase に集約するため。
- **テスト配置**：Go の標準規約に従い、単体テスト (`*_test.go`) は対象パッケージと同一ディレクトリ（`internal/` 内を含む）に配置する。`go build` 時は自動除外され、GitHub Actions (`.github/workflows/ci.yml`) で `go vet` / `go test -race -v ./...` / `go build` を自動実行する。

---

## 環境変数一覧

| 変数名 | 必須 | デフォルト | 説明 |
| --- | :---: | --- | --- |
| `PORT` / `HTTP_ADDR` | — | `:8080` | 待受ポート（Cloud Run は `PORT` を自動注入） |
| `FRONTEND_ORIGIN` | 推奨 | `http://localhost:5173` | CORS 許可オリジン。加えて自プロジェクトの Vercel プレビュー URL も正規表現で許可 |
| `MYSQL_USER` | 必須 | — | MySQL ユーザー名 |
| `MYSQL_PWD` | 任意 | — | MySQL パスワード |
| `MYSQL_DATABASE` | 必須 | — | データベース名 |
| `MYSQL_SOCKET` | Cloud SQL時 | — | Unix ソケットパス（設定時は TCP より優先） |
| `MYSQL_HOST` / `MYSQL_PORT` | ローカル時 | `127.0.0.1:3306` | TCP 接続先 |
| `GOOGLE_CLOUD_PROJECT` | AI時必須 | — | GCP プロジェクト ID（Vertex AI 用） |
| `GEMINI_MODEL` | AI時必須 | — | 使用する Gemini モデル名 |
| `GCS_BUCKET` | 任意 | — | 外部 GCS 利用時のみ使用（デフォルトは MySQL `uploaded_images` に保存） |

Google Cloud サービス（Vertex AI / Cloud Storage）は ADC（Application Default Credentials）で認証する。ローカルは `gcloud auth application-default login`、Cloud Run はサービスアカウントの ADC を利用。

---

## 外部サービス連携・タイムアウト

| サービス | クライアント実装 | タイムアウト | エラー時挙動 |
| --- | --- | --- | --- |
| MySQL (Cloud SQL) | `database/sql` + `go-sql-driver/mysql` | Pool: MaxOpen=10, MaxIdle=5, Lifetime=5m | `500`（制約違反等は `409` / `404` へ変換） |
| Vertex AI (Gemini) | `net/http` + `golang.org/x/oauth2/google` | 30 秒 | `502 Bad Gateway`（安全ブロック時は適切にフォールバック） |
| Cloud Storage (GCS) | `net/http` + `golang.org/x/oauth2/google` | 30 秒 | 未設定 `503` / 通信失敗 `502` |

---

## セキュリティ設計要件

1. **パスワード管理**：`golang.org/x/crypto/bcrypt` によるソルト付きハッシュ化。平文は一切保存・ログ出力しない。
2. **セッション管理**：32 バイト暗号論的乱数トークンを発行し、DB には SHA-256 ハッシュのみ保存（7 日間失効）。
3. **厳格な JSON デコード**：1 MiB サイズ制限 + `DisallowUnknownFields()` により、マスアサインメントや過大ペイロードを遮断。
4. **画像・アバター検証**：実バイナリの MIME 判定（JPEG / PNG / WebP のみ許可）、サイズ・解像度上限チェックを実施。URL パスは `http` / `https` のみ許可（`javascript:` 等を拒否）。
5. **SQL インジェクション対策**：全クエリでプレースホルダ (`?`) を使用し、AI 検索でも LLM に生 SQL を生成させない。

---

## デプロイ構成（Cloud Run）

- `Dockerfile`：マルチステージビルド（`golang:1.27-alpine` → `gcr.io/distroless/static-debian12:nonroot`、`CGO_ENABLED=0` 静的バイナリ）。
- `deploy.sh`：`gcloud run deploy --add-cloudsql-instances` で Cloud SQL Unix ソケットをマウントし、`env.prod.yaml` から環境変数を注入。
