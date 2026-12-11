# sotto. — Backend API

**「ことばで探せて、気負わず出せる。」AIがそっと寄り添うフリマアプリ `sotto.` のバックエンド API リポジトリです。**

Frontend のレポジトリは[コチラ](https://github.com/caspicalex/uttc-hackathon-frontend)

商品名が曖昧なままでも自然な言葉で探せる **AI自然文検索（Structured Outputs）** や、出品時の **価格相場ヒストグラム・AI説明文生成・出品相談チャット・マルチモーダル安全チェック**、さらに **300件以上の多角的な FAQ JSONL による軽量 RAG 案内チャットボット** を Go 標準ライブラリ + Vertex AI (Gemini) + Cloud SQL + GCS で実装しています。

---

## 主な機能

- **認証・ユーザー管理**: bcrypt パスワードハッシュ化、SHA-256 セッショントークン（Bearer 認証）、アバター画像・お届け先住所・既読プライバシー設定の永続化
- **商品出品・検索・価格相場**: 9大カテゴリ×43サブカテゴリ管理、GCS への複数画像アップロード（最大5枚）、サブカテゴリ優先（5件未満で大カテゴリ自動フォールバック）の価格相場ヒストグラム
- **購入・お気に入り・ソーシャル**: 在庫ロック＋UNIQUE制約による二重購入防止、DB永続化お気に入り（`likes`）、公開コメント、出品者公開プロフィール＆フォロー
- **非公開 DM**: 商品ごとの会話スレッド、6種の LINE 風リアクション、プライバシー配慮の既読表示 ON/OFF
- **Vertex AI (Gemini) 連携 5 機能**:
  1. **自然文 AI 検索** (`POST /api/ai/search`): 厳密なホワイトリスト制約付き Structured Outputs（生 SQL を生成させないことでSQLインジェクション・ハルシネーションを防止）＋ 追加絞り込み質問
  2. **商品説明文の自動生成** (`POST /api/ai/description`): 雰囲気3種 × 文字数3段階
  3. **出品 AI 相談チャット** (`POST /api/ai/listing-chat`): 値付け・説明文の対話サポート
  4. **マルチモーダル安全チェック** (`POST /api/ai/moderate-product`): テキスト＋アップロード画像による禁止商品検出
  5. **サイト案内チャットボット** (`POST /api/chat`): `docs/knowledge/faq.jsonl` のバイグラム ＋ キーワード軽量 RAG と `site-guide.md` の `//go:embed` 参照

---

## アーキテクチャ / 技術スタック

```mermaid
flowchart LR
    FE("<b>Frontend</b><br>(React 19 + Vite / Vercel)") -->|"REST API<br>(HTTPS / Bearer)"| BE("<b>Backend API</b><br>(Go net/http / Cloud Run)")
    BE --> DB[("<b>MySQL 8</b><br>(Cloud SQL / ULID)")]
    BE --> GCS("<b>Google Cloud Storage</b><br>(商品画像)")
    BE --> AI("<b>Vertex AI</b><br>(Gemini)")

    classDef frontend fill:#eff6ff,stroke:#3b82f6,stroke-width:2px,color:#1e3a8a
    classDef backend  fill:#ecfeff,stroke:#0891b2,stroke-width:2px,color:#164e63
    classDef db       fill:#fffbeb,stroke:#d97706,stroke-width:2px,color:#78350f
    classDef storage  fill:#f0fdf4,stroke:#16a34a,stroke-width:2px,color:#14532d
    classDef ai       fill:#faf5ff,stroke:#9333ea,stroke-width:2px,color:#581c87

    class FE frontend
    class BE backend
    class DB db
    class GCS storage
    class AI ai

    linkStyle default stroke:#64748b,stroke-width:1.5px
```

| レイヤー | 技術 |
| --- | --- |
| 言語 / HTTP | Go 1.27 (`net/http` 標準ルータ、Clean Architecture 指向) |
| DB | MySQL (Google Cloud SQL)、主キー ULID (`CHAR(26)`) |
| ストレージ | Google Cloud Storage |
| 生成 AI | Google Cloud Vertex AI (Gemini REST API + ADC) |
| デプロイ / CI | Google Cloud Run (Docker distroless) / GitHub Actions (`.github/workflows/ci.yml`) |

---

## ドキュメント

要件とソースファイルの対応表・詳細な仕様書は [`docs/README.md`](./docs/README.md) から確認できます。

- **評価者向けインデックス（要件↔実装コード対応表）**: [`docs/README.md`](./docs/README.md)
- **REST API 仕様書（全34エンドポイント）**: [`docs/engineering/api_spec.md`](./docs/engineering/api_spec.md)
- **バックエンド詳細設計書**: [`docs/engineering/backend_spec.md`](./docs/engineering/backend_spec.md)
- **DB 設計書（ER図・制約・インデックス）**: [`docs/engineering/db_spec.md`](./docs/engineering/db_spec.md)
- **AI 機能仕様書（Structured Outputs・軽量 RAG）**: [`docs/engineering/ai_spec.md`](./docs/engineering/ai_spec.md)
