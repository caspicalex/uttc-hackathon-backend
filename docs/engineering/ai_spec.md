# Docs for Vertex AI / Gemini

本ドキュメントは `internal/ai/` における Vertex AI (Gemini) 連携のアーキテクチャ、プロンプト設計、安全性担保、および JSONL 知識ベース検索（軽量 RAG）を定義する。

- **Source of Truth**: `internal/ai/vertex.go`, `internal/ai/search.go`, `internal/ai/knowledge.go`, `internal/ai/knowledge_test.go`, `docs/docs.go`, `docs/knowledge/faq.jsonl`, `docs/knowledge/site-guide.md`
- **関連ドキュメント**: [インデックス](../README.md) / [API仕様](api_spec.md) / [バックエンド設計](backend_spec.md) / [DB設計](db_spec.md)

---

## 共通接続仕様

- **エンドポイント**：`https://aiplatform.googleapis.com/v1/projects/{GOOGLE_CLOUD_PROJECT}/locations/global/publishers/google/models/{GEMINI_MODEL}:generateContent`
- **認証**：ADC (`golang.org/x/oauth2/google`、スコープ `cloud-platform`)
- **タイムアウト**：リクエスト単位 30 秒
- **安全フィルタ対応**：`promptFeedback.blockReason` または `candidates[0].finishReason == "SAFETY"` を検知した場合、機能に応じた安全なフォールバック応答を返す。

---

## 実装済み 5 機能

| 機能 | エンドポイント | 入力 | 出力形式 | 主な工夫・制約 |
| --- | --- | --- | --- | --- |
| **1. 自然文AI検索** | `POST /api/ai/search` | 自然文クエリ + 任意の絞り込み回答履歴 | Structured Outputs (`application/json` + `responseSchema`) | 9大カテゴリ・43サブカテゴリを厳密なホワイトリスト制約下に置き、同義語展開・価格帯抽出・追加質問 (`followUp`) を生成。**生 SQL は生成させず**、フロント側の決定論的スコアリングへ渡すことで SQLインジェクション・ハルシネーションを防止。 |
| **2. 商品説明文生成** | `POST /api/ai/description` | タイトル・カテゴリ・状態・口調 (`friendly`/`simple`/`polite`)・文字数上限 (`100`/`200`/`300`) | プレーンテキスト | 入力にない仕様・状態の推測をプロンプトで禁止。 |
| **3. 出品相談チャット** | `POST /api/ai/listing-chat` | 入力中の商品情報 + 会話履歴 + 質問 | プレーンテキスト | 値付けや説明文改善の伴走アシスタント。推測を避け、不足情報は確認質問を返す設計。 |
| **4. マルチモーダル安全チェック** | `POST /api/ai/moderate-product` | 商品名・説明文 + アップロード画像（最大5枚、inlineData Base64） | JSON (`is_appropriate`, `violation_category`, `reason`, `confidence`) | 禁止カテゴリ（武器・薬物・成人/暴力・現金/個人情報・偽造品・生き物・開封済/手作り食品）をテキスト＋画像で総合判定。画像単体での真贋断定は禁止。 |
| **5. サイト案内チャットボット** | `POST /api/chat` | 会話履歴 + 質問 | JSON (`reply`, `action: {label, path} \| null`) | `docs/knowledge/faq.jsonl` から質問に一致する上位 5 件を軽量検索（`RetrieveRelevantFAQ`）し、`docs/knowledge/site-guide.md` と併せて `systemInstruction` に注入。遷移先 `action.path` は `allowedSiteChatPaths` ホワイトリストで検証。 |

---

## AI フレンドリーな知識ベース設計（ファインチューニング不要アプローチ）

ファインチューニングを行わず、**構造化 JSONL（`docs/knowledge/faq.jsonl`）＋軽量検索＋プロンプトグラウンディング** を採用している。

- **即時更新性**：機能追加・仕様変更時に JSONL を 1 行更新するだけで即座に最新仕様を回答へ反映可能。
- **CI による品質保証**：`internal/ai/knowledge_test.go` が全行の JSON 構文、ID 一意性、必須フィールド、`action.path` が `allowedSiteChatPaths` に含まれることを自動テストする。
- **役割分離**：設計者向け仕様（`docs/engineering/`）とチャットボット用知識（`docs/knowledge/`）を分離し、内部実装用語が一般ユーザーへ漏れない構成としている。
