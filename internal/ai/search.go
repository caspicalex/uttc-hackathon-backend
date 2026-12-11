package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type SearchRefinement struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type SearchFollowUp struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

type SearchIntent struct {
	Categories    []string        `json:"categories"`
	Subcategories []string        `json:"subcategories"`
	Keywords      []string        `json:"keywords"`
	MinPrice      *int            `json:"minPrice,omitempty"`
	MaxPrice      *int            `json:"maxPrice,omitempty"`
	Summary       string          `json:"summary"`
	FollowUp      *SearchFollowUp `json:"followUp,omitempty"`
}

var allowedSearchCategories = map[string]struct{}{
	"ファッション":       {},
	"本・音楽・ゲーム":     {},
	"おもちゃ・ホビー":     {},
	"家電・スマホ・カメラ":   {},
	"コスメ・美容":       {},
	"インテリア・日用品":    {},
	"スポーツ・アウトドア":   {},
	"食品・飲料":        {},
	"その他":          {},
}

var allowedSearchSubcategories = map[string]struct{}{
	"トップス": {}, "アウター": {}, "ボトムス": {}, "靴・バッグ": {}, "アクセサリー・小物": {},
	"本・参考書": {}, "漫画": {}, "CD・DVD・Blu-ray": {}, "テレビゲーム": {}, "ボードゲーム": {},
	"フィギュア・ぬいぐるみ": {}, "トレーディングカード": {}, "プラモデル・模型": {}, "楽器・器材": {}, "キャラクターグッズ": {},
	"スマホ・タブレット": {}, "PC・周辺機器": {}, "オーディオ・イヤホン": {}, "カメラ": {}, "生活家電": {},
	"スキンケア": {}, "メイクアップ": {}, "香水": {}, "ヘアケア": {}, "美容家電・ツール": {},
	"家具・照明": {}, "キッチン・食器": {}, "雑貨・小物": {}, "文房具": {}, "寝具・ファブリック": {},
	"キャンプ・登山": {}, "フィットネス・トレーニング": {}, "ウェア・シューズ": {}, "自転車・パーツ": {}, "球技・その他スポーツ": {},
	"菓子・スイーツ": {}, "コーヒー・お茶・飲料": {}, "調味料・加工食品": {}, "健康食品・プロテイン": {},
	"ハンドメイド": {}, "チケット・クーポン": {}, "ペット用品": {}, "その他": {},
}

const searchSystemInstruction = `あなたはフリマアプリ「nook」の検索意図解析AIです。
ユーザーの自然な検索クエリ（例: 「服」「3000円以下のプレゼント」「雨の日のキャンプ」「楽器」）を解析し、以下のJSON形式のみを返してください。

許可された categories（これ以外は絶対に出力しない）:
["ファッション", "本・音楽・ゲーム", "おもちゃ・ホビー", "家電・スマホ・カメラ", "コスメ・美容", "インテリア・日用品", "スポーツ・アウトドア", "食品・飲料", "その他"]

許可された subcategories（これ以外は絶対に出力しない）:
- ファッション: ["トップス", "アウター", "ボトムス", "靴・バッグ", "アクセサリー・小物"]
- 本・音楽・ゲーム: ["本・参考書", "漫画", "CD・DVD・Blu-ray", "テレビゲーム", "ボードゲーム"]
- おもちゃ・ホビー: ["フィギュア・ぬいぐるみ", "トレーディングカード", "プラモデル・模型", "楽器・器材", "キャラクターグッズ"]
- 家電・スマホ・カメラ: ["スマホ・タブレット", "PC・周辺機器", "オーディオ・イヤホン", "カメラ", "生活家電"]
- コスメ・美容: ["スキンケア", "メイクアップ", "香水", "ヘアケア", "美容家電・ツール"]
- インテリア・日用品: ["家具・照明", "キッチン・食器", "雑貨・小物", "文房具", "寝具・ファブリック"]
- スポーツ・アウトドア: ["キャンプ・登山", "フィットネス・トレーニング", "ウェア・シューズ", "自転車・パーツ", "球技・その他スポーツ"]
- 食品・飲料: ["菓子・スイーツ", "コーヒー・お茶・飲料", "調味料・加工食品", "健康食品・プロテイン"]
- その他: ["ハンドメイド", "チケット・クーポン", "ペット用品", "その他"]

出力JSON形式:
{
  "categories": ["関連する大カテゴリ（最大2件、不要なら空配列）"],
  "subcategories": ["関連するサブカテゴリ（最大4件、不要なら空配列）"],
  "keywords": ["元の語句や同義語・具体的な商品名キーワード（最大10件、日本語中心）"],
  "minPrice": 数値またはnull,
  "maxPrice": 数値またはnull,
  "summary": "検索意図を1文（40文字以内）で要約した日本語",
  "followUp": {
    "question": "検索が抽象的・広い場合のみ、絞り込むための短い追加質問（1文・35文字以内）",
    "options": ["選択肢1", "選択肢2", "選択肢3", "選択肢4"]
  } または null
}

followUpのルール:
- 「服」「プレゼント」「好きな人への贈り物」「何か面白いもの」など抽象的・候補が広いクエリの場合は、相手の好み・用途・予算・スタイルなどを尋ねる自然な追加質問と3〜4個の簡潔な選択肢（各15文字以内）を必ず返す。
- すでに追加回答（refinements）がある場合は、その回答を反映して絞り込みつつ、さらに具体化できるなら次の角度から追加質問を1つだけ提案する（十分に絞り込めたら followUp は null）。
- 「PS5」「パナマハット」「トロンボーン」など最初から具体的な商品名のときは followUp を null にする。

例:
入力「服」→ categories: ["ファッション"], subcategories: ["トップス", "アウター", "ボトムス"], keywords: ["服", "ドレス", "シャツ", "パンツ", "スカート", "ジャケット", "ニット", "パーカー", "ワンピース"], summary: "ファッションの衣類（トップス・アウター・ボトムス）を中心に検索しました", followUp: {"question": "どのようなタイプの服をお探しですか？", "options": ["トップス・シャツ", "アウター・羽織り", "ボトムス・スカート", "きれいめ・ドレス"]}`

func (g *VertexGenerator) GenerateSearchIntent(ctx context.Context, query string, refinements []SearchRefinement) (SearchIntent, error) {
	var promptBuilder strings.Builder
	fmt.Fprintf(&promptBuilder, "ユーザーの検索クエリ: %s", strings.TrimSpace(query))
	if len(refinements) > 0 {
		promptBuilder.WriteString("\n\nこれまでの追加質問とユーザーの選択:")
		for i, ref := range refinements {
			fmt.Fprintf(&promptBuilder, "\n%d. Q: %s / A: %s", i+1, ref.Question, ref.Answer)
		}
		if len(refinements) >= 2 {
			promptBuilder.WriteString("\n\n※ すでに十分絞り込まれているため、followUp は null にしてください。")
		}
	}
	text, blocked, err := g.generateTextWithStatus(ctx, searchSystemInstruction, promptBuilder.String(), nil, "application/json")
	if err != nil {
		return SearchIntent{}, err
	}
	if blocked {
		return SearchIntent{}, errors.New("Vertex AI blocked search intent request")
	}
	return parseSearchIntent(text, query, len(refinements))
}

func parseSearchIntent(raw, originalQuery string, refinementCount int) (SearchIntent, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var parsed SearchIntent
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return SearchIntent{}, fmt.Errorf("decode search intent: %w", err)
	}

	validCats := make([]string, 0, len(parsed.Categories))
	for _, cat := range parsed.Categories {
		cat = strings.TrimSpace(cat)
		if _, ok := allowedSearchCategories[cat]; ok {
			validCats = append(validCats, cat)
		}
	}
	validSubs := make([]string, 0, len(parsed.Subcategories))
	for _, sub := range parsed.Subcategories {
		sub = strings.TrimSpace(sub)
		if _, ok := allowedSearchSubcategories[sub]; ok {
			validSubs = append(validSubs, sub)
		}
	}
	validKeywords := make([]string, 0, len(parsed.Keywords))
	seen := make(map[string]struct{})
	for _, kw := range parsed.Keywords {
		kw = strings.TrimSpace(kw)
		if kw == "" || len([]rune(kw)) > 40 {
			continue
		}
		if _, exists := seen[kw]; !exists {
			seen[kw] = struct{}{}
			validKeywords = append(validKeywords, kw)
			if len(validKeywords) >= 12 {
				break
			}
		}
	}
	if parsed.MinPrice != nil && *parsed.MinPrice < 0 {
		parsed.MinPrice = nil
	}
	if parsed.MaxPrice != nil && *parsed.MaxPrice <= 0 {
		parsed.MaxPrice = nil
	}
	summary := strings.TrimSpace(parsed.Summary)
	if summary == "" {
		summary = fmt.Sprintf("「%s」に関連する商品を検索しました", strings.TrimSpace(originalQuery))
	}

	var validFollowUp *SearchFollowUp
	if refinementCount < 3 && parsed.FollowUp != nil {
		q := strings.TrimSpace(parsed.FollowUp.Question)
		opts := make([]string, 0, len(parsed.FollowUp.Options))
		optSeen := make(map[string]struct{})
		for _, opt := range parsed.FollowUp.Options {
			opt = strings.TrimSpace(opt)
			if opt == "" || len([]rune(opt)) > 30 {
				continue
			}
			if _, ok := optSeen[opt]; !ok {
				optSeen[opt] = struct{}{}
				opts = append(opts, opt)
				if len(opts) >= 4 {
					break
				}
			}
		}
		if q != "" && len(opts) >= 2 {
			validFollowUp = &SearchFollowUp{Question: q, Options: opts}
		}
	}

	return SearchIntent{
		Categories:    validCats,
		Subcategories: validSubs,
		Keywords:      validKeywords,
		MinPrice:      parsed.MinPrice,
		MaxPrice:      parsed.MaxPrice,
		Summary:       summary,
		FollowUp:      validFollowUp,
	}, nil
}
