# sotto. ドキュメント案内（評価者・設計者向け）

本ディレクトリは **「設計・実装の確認（`engineering/`）」** と **「ユーザー／AIチャットボット向け知識ベース（`knowledge/`）」** を対象者別に分離して管理しています。  
ハッカソン評価・コードレビュー時に最短で全体像と根拠コードを確認できるよう、以下にドキュメント一覧と**要件↔ソースファイル対応表**をまとめています。

---

## ディレクトリ構成

```text
backend/docs/
  README.md                  # 本ファイル（評価者・開発者向けトップインデックス）
  docs.go                    # knowledge/ 配下を //go:embed でバイナリへ組み込む定義
  engineering/               # プロ設計者・評価者向け技術仕様
    api_spec.md              # REST API 仕様（全34エンドポイント・認証・エラー定義）
    backend_spec.md          # レイヤー設計・認可方針・環境変数・セキュリティ・Cloud Run
    db_spec.md               # ER図・ULID・テーブル設計意図・インデックス・マイグレーション
    ai_spec.md               # Vertex AI (Gemini) 5機能・構造化出力・JSONL RAG 設計
  knowledge/                 # 一般ユーザー向けガイド & チャットボット知識ベース
    site-guide.md            # サービス全体のユーザー向け操作ガイド（//go:embed 対象）
    faq.jsonl                # AIフレンドリーな構造化 FAQ（312件・CI で自動検証）
  architecture-spec.md       # 発表スライド作成用の全体概要サマリー
```

※ フロントエンドの技術仕様は別リポジトリの `frontend/docs/frontend_spec.md` に分離しています。

---

## 課題要件 ↔ 実装ソースコード対応表（レビュー時短マップ）

| 評価項目 | 実装概要 | 主なソースファイル（Source of Truth） |
| --- | --- | --- |
| **ユーザー登録・認証** | bcrypt ハッシュ化、SHA-256 セッション、Bearer 認証ミドルウェア | `internal/middleware/auth.go`, `internal/controller/auth_controller.go`, `internal/usecase/user_usecase.go`, `internal/dao/user_dao.go` |
| **商品出品・画像保存** | 2階層カテゴリ、GCS 画像アップロード、価格相場ヒストグラム | `internal/controller/product_controller.go`, `internal/controller/image_controller.go`, `internal/storage/gcs_image_storage.go`, `internal/usecase/product_usecase.go` |
| **商品購入** | 在庫ロック更新、`purchases.item_id` UNIQUE 制約で二重購入防止、取引スレッド自動生成 | `internal/usecase/purchase_usecase.go`, `internal/dao/purchase_dao.go`, `migrations/001_initial_schema.sql` |
| **DM・公開コメント・リアクション** | スレッド管理、6種LINE風リアクション、既読プライバシー設定、公開コメント分離 | `internal/controller/message_controller.go`, `internal/usecase/message_usecase.go`, `internal/dao/message_dao.go`, `internal/controller/comment_controller.go` |
| **いいね（お気に入り）永続化** | DB `likes` テーブルによる登録・解除・一覧取得（別端末同期対応） | `cmd/server/server.go`, `internal/controller/product_controller.go`, `internal/dao/product_dao.go` |
| **Gemini (Vertex AI) 連携** | 自然文AI検索（Structured Outputs）、説明文生成、出品相談、マルチモーダル安全チェック、JSONL FAQ 検索付き案内チャットボット | `internal/ai/vertex.go`, `internal/ai/search.go`, `internal/ai/knowledge.go`, `docs/knowledge/faq.jsonl` |
| **DB 最適化・スキーマ** | ULID 主キー、複合インデックス、CHECK / UNIQUE / FK 制約 | `migrations/001_initial_schema.sql` 〜 `009_add_message_reactions_and_read_receipts.sql`, `internal/db/mysql.go` |
| **テスト・CI・デプロイ** | Go 単体テスト（`-race`）、FAQ JSONL 自動検証、GitHub Actions CI、Cloud Run + Cloud SQL | `.github/workflows/ci.yml`, `Dockerfile`, `deploy.sh`, `internal/**/*_test.go` |
