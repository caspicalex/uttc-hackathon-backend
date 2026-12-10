package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type SearchIntent struct {
	Categories    []string `json:"categories"`
	Subcategories []string `json:"subcategories"`
	Keywords      []string `json:"keywords"`
	MinPrice      *int     `json:"minPrice,omitempty"`
	MaxPrice      *int     `json:"maxPrice,omitempty"`
	Summary       string   `json:"summary"`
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
  "summary": "検索意図を1文（40文字以内）で要約した日本語"
}

例:
入力「服」→ categories: ["ファッション"], subcategories: ["トップス", "アウター", "ボトムス"], keywords: ["服", "ドレス", "シャツ", "パンツ", "スカート", "ジャケット", "ニット", "パーカー", "ワンピース"], summary: "ファッションの衣類（トップス・アウター・ボトムス）を中心に検索しました"`

func (g *VertexGenerator) GenerateSearchIntent(ctx context.Context, query string) (SearchIntent, error) {
	prompt := fmt.Sprintf("ユーザーの検索クエリ: %s", strings.TrimSpace(query))
	text, blocked, err := g.generateTextWithStatus(ctx, searchSystemInstruction, prompt, nil, "application/json")
	if err != nil {
		return SearchIntent{}, err
	}
	if blocked {
		return SearchIntent{}, errors.New("Vertex AI blocked search intent request")
	}
	return parseSearchIntent(text, query)
}

func parseSearchIntent(raw, originalQuery string) (SearchIntent, error) {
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

	return SearchIntent{
		Categories:    validCats,
		Subcategories: validSubs,
		Keywords:      validKeywords,
		MinPrice:      parsed.MinPrice,
		MaxPrice:      parsed.MaxPrice,
		Summary:       summary,
	}, nil
}
