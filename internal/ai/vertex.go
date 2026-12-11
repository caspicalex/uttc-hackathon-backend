package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"uttc/hackathon/docs"
)

type VertexGenerator struct {
	project string
	model   string
	client  *http.Client
}

var allowedSiteChatPaths = map[string]struct{}{
	"/browse":               {},
	"/items":                {},
	"/sell":                 {},
	"/messages":             {},
	"/profile":              {},
	"/profile/favorites":    {},
	"/profile/listings":     {},
	"/profile/transactions": {},
	"/profile/history":      {},
	"/profile/profile":      {},
	"/profile/address":      {},
	"/profile/payment":      {},
	"/profile/settings":     {},
	"/login":                {},
	"/register":             {},
}

func GenerateDescription(ctx context.Context, title, category, quality string) (string, error) {
	return NewVertexGenerator().GenerateDescription(ctx, title, category, quality, DescriptionOptions{
		Style:          "friendly",
		CharacterLimit: 100,
	})
}

func NewVertexGenerator() *VertexGenerator {
	return &VertexGenerator{
		project: os.Getenv("GOOGLE_CLOUD_PROJECT"),
		model:   os.Getenv("GEMINI_MODEL"),
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (g *VertexGenerator) GenerateDescription(
	ctx context.Context,
	title, category, quality string,
	options DescriptionOptions,
) (string, error) {
	if options.Style == "structured" || len(options.Details) > 0 || len(options.SellerNotes) > 0 || options.CharacterLimit == 0 {
		return g.generateStructuredDescription(ctx, title, category, quality, options)
	}
	tone, ok := map[string]string{
		"friendly": "親しみやすく自然な口調",
		"simple":   "簡潔で要点が伝わる口調",
		"polite":   "丁寧で落ち着いた口調",
	}[options.Style]
	if !ok {
		return "", errors.New("unsupported description style")
	}
	if options.CharacterLimit != 100 && options.CharacterLimit != 200 && options.CharacterLimit != 300 {
		return "", errors.New("unsupported description character limit")
	}

	prompt := fmt.Sprintf(
		`あなたはフリマアプリの商品説明ライターです。
商品情報に書かれていない仕様や状態を推測せず、%sで、%d文字以内の商品説明を作成してください。
商品情報:
タイトル: %q
カテゴリ: %q
状態: %q`,
		tone, options.CharacterLimit, title, category, quality,
	)
	return g.generateText(ctx, prompt, nil, "")
}

func (g *VertexGenerator) generateStructuredDescription(
	ctx context.Context,
	title, category, quality string,
	options DescriptionOptions,
) (string, error) {
	detailsJSON, err := json.Marshal(options.Details)
	if err != nil {
		return "", fmt.Errorf("encode description details: %w", err)
	}
	notesJSON, err := json.Marshal(options.SellerNotes)
	if err != nil {
		return "", fmt.Errorf("encode seller notes: %w", err)
	}
	prompt := fmt.Sprintf(`あなたは日本のフリマアプリ（メルカリ等）の出品説明文ライターです。
以下の入力情報のみを使って、購入者が安心して検討できる見やすい構造化の商品説明文を日本語で作成してください。

ルール:
- 出力は【商品名】【ブランド】【カラー】【サイズ】【素材】【状態】【実寸】（該当項目がある場合）【付属品】（該当項目がある場合）【その他】のような見出し形式にすること
- ただし、カテゴリが「本・音楽・ゲーム」（本・参考書や漫画など）で著者や定価が入力されている場合は、冒頭を「（書名）」／著者：◯◯／定価：￥◯◯ のように書籍向けの見やすい書式にし、続けて【状態】【その他】を記載すること
- 入力されていない項目（数値・ブランド・素材・サイズ・実寸・定価など）は絶対に推測や創作せず、その見出しごと省略すること
- 実寸が1つ以上入力されている場合は「【実寸】（平置き）」として箇条書きにし、末尾に「※素人採寸のため、多少の誤差はご了承ください。」を添えること
- 出品者メモ（ペット・喫煙者・即購入・値下げ方針など）が与えられている場合は【その他】に箇条書きで丁寧に記載すること
- 全体の文字数は1500文字以内に収めること
- マークダウンの太字(**)やコードブロックは使わず、フリマアプリにそのまま貼り付けられるプレーンテキストで出力すること

入力情報:
- 商品名: %q
- カテゴリ: %q
- サブカテゴリ: %q
- 商品の状態: %q
- カテゴリ別詳細項目（JSON）: %s
- 出品者メモ（JSON）: %s`,
		title, category, options.Subcategory, quality, detailsJSON, notesJSON,
	)
	return g.generateText(ctx, prompt, nil, "")
}

func (g *VertexGenerator) GenerateDMAutoReply(
	ctx context.Context,
	input DMAutoReplyInput,
) (string, error) {
	historyJSON, err := json.Marshal(input.History)
	if err != nil {
		return "", fmt.Errorf("encode dm history: %w", err)
	}
	var policies []string
	if input.NoPets {
		policies = append(policies, "ペットなし")
	}
	if input.NonSmoker {
		policies = append(policies, "喫煙者なし")
	}
	switch input.InstantBuyPolicy {
	case "ok":
		policies = append(policies, "即購入OK")
	case "ng":
		policies = append(policies, "即購入NG（購入前にコメント必要）")
	}
	switch input.PriceNegotiationPolicy {
	case "ok":
		policies = append(policies, "値下げ相談OK")
	case "ng":
		policies = append(policies, "値下げNG")
	}
	policySummary := "特記事項なし"
	if len(policies) > 0 {
		policySummary = strings.Join(policies, " / ")
	}

	scheduleSection := "発信不可（本人の日程・発送予定・FAQメモは一切案内せず、本人が確認次第返信する旨のみ丁寧に伝えてください）"
	if input.ShareScheduleEnabled {
		scheduleText := strings.TrimSpace(input.ScheduleNote)
		if scheduleText == "" {
			scheduleText = "登録なし"
		}
		faqText := strings.TrimSpace(input.FAQNote)
		if faqText == "" {
			faqText = "登録なし"
		}
		scheduleSection = fmt.Sprintf("発信許可あり\n- 日程・発送スケジュール: %q\n- よくある質問メモ: %q", scheduleText, faqText)
	}

	prompt := fmt.Sprintf(`あなたはフリマアプリ「sotto.」で、ユーザー「%s」の代わりに一次応答を行うAI自動応答アシスタントです。
以下の情報だけを根拠に、相手からのメッセージに対して丁寧かつ簡潔（2〜4文程度）に日本語で返信してください。

厳守事項:
- 冒頭または文中で、AIによる自動応答であることが自然に伝わる丁寧な表現にすること
- 記載のない価格変更の確約・発送日時の断定・商品仕様の推測は絶対にしないこと
- 日程・対応情報の発信が「発信不可」のときは、スケジュールや発送予定日を推測・言及しないこと
- 値下げや即購入・ペット/喫煙環境・発送日程に関する質問には、下記の公開ポリシーおよび許可済み情報から正確に回答すること
- プレーンテキストのみを出力すること

対象商品:
- 商品名: %q
- 価格: %d円
- 商品説明: %q

出品者の公開ポリシー: %s
日程・FAQ情報: %s

直近の会話履歴（JSON）: %s
今回届いたメッセージ: %q`,
		input.ReceiverUsername,
		input.ProductTitle,
		input.ProductPrice,
		input.ProductDetails,
		policySummary,
		scheduleSection,
		historyJSON,
		input.IncomingMessage,
	)
	return g.generateText(ctx, prompt, nil, "")
}

func BuildFallbackDMAutoReply(input DMAutoReplyInput) string {
	parts := []string{"メッセージありがとうございます！こちらはAIによる自動応答です。"}
	if input.ShareScheduleEnabled {
		if note := strings.TrimSpace(input.ScheduleNote); note != "" {
			parts = append(parts, fmt.Sprintf("【対応・発送日程】%s", note))
		}
		if faq := strings.TrimSpace(input.FAQNote); faq != "" {
			parts = append(parts, fmt.Sprintf("【ご案内】%s", faq))
		}
	}
	var policyNotes []string
	if input.InstantBuyPolicy == "ok" {
		policyNotes = append(policyNotes, "即購入OK")
	} else if input.InstantBuyPolicy == "ng" {
		policyNotes = append(policyNotes, "購入前にコメントをお願いしています")
	}
	if input.PriceNegotiationPolicy == "ok" {
		policyNotes = append(policyNotes, "値下げ相談OK")
	} else if input.PriceNegotiationPolicy == "ng" {
		policyNotes = append(policyNotes, "お値下げはご遠慮いただいています")
	}
	if len(policyNotes) > 0 {
		parts = append(parts, "（"+strings.Join(policyNotes, " / ")+"）")
	}
	parts = append(parts, fmt.Sprintf("詳細につきましては%s本人が確認次第、改めてお返事いたします。", input.ReceiverUsername))
	return strings.Join(parts, "\n")
}

func (g *VertexGenerator) GenerateListingChat(
	ctx context.Context,
	title, category, quality, description string,
	history []ChatMessage,
	message string,
) (string, error) {
	conversation, err := json.Marshal(history)
	if err != nil {
		return "", fmt.Errorf("encode listing chat history: %w", err)
	}
	prompt := fmt.Sprintf(
		`あなたは出品者向けのフリマアプリ相談アシスタントです。
商品情報の範囲で、具体的かつ簡潔に日本語で回答してください。分からない情報は推測せず、必要なら確認事項を尋ねてください。
商品情報:
タイトル: %q
カテゴリ: %q
状態: %q
現在の説明文: %q
これまでの会話（JSON）: %s
今回の質問: %q`,
		title, category, quality, description, conversation, message,
	)
	return g.generateText(ctx, prompt, nil, "")
}

func (g *VertexGenerator) ModerateProduct(
	ctx context.Context,
	title, description string,
	images []Image,
) (ModerationResult, error) {
	prompt := fmt.Sprintf(
		`フリマアプリの商品出品内容を安全ポリシーに照らして確認してください。
以下の禁止・要確認カテゴリに該当する可能性を、商品名・説明文・添付画像から判定します:
武器や危険物、違法薬物・処方薬、成人向け・暴力的な内容、現金・身分証・個人情報・不正転売品、偽造品・海賊版、生き物、開封済み食品・手作り食品。
明確な根拠がない場合は適切と判定し、画像だけから真贋を断定しないでください。
次のJSONだけを返してください: {"is_appropriate":boolean,"violation_category":string,"reason":string,"confidence":number}
適切な場合は violation_category を "なし"、reason を空文字にしてください。
不適切な場合の reason は「〜の出品は禁止されています。」「〜に該当する可能性があります。」のように、「〜ため。」や体言止めで終わらせず、ユーザー向けの丁寧な完全文（です・ます調）で1文で書いてください。
商品名: %q
商品説明: %q`,
		title, description,
	)
	text, blocked, err := g.generateTextWithStatus(ctx, "", prompt, images, "application/json")
	if err != nil {
		return ModerationResult{}, err
	}
	if blocked {
		return ModerationResult{
			IsAppropriate:     false,
			ViolationCategory: "要確認",
			Reason:            "AIの安全フィルタにより内容を判定できませんでした。商品情報を見直してください。",
			Confidence:        1,
		}, nil
	}

	text = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(text, "```json"), "```"))
	var result ModerationResult
	if err := json.Unmarshal([]byte(text), &result); err != nil {
		return ModerationResult{}, fmt.Errorf("decode product moderation result: %w", err)
	}
	if result.Confidence < 0 || result.Confidence > 1 {
		return ModerationResult{}, errors.New("Vertex AI returned invalid moderation confidence")
	}
	if result.IsAppropriate {
		result.ViolationCategory = "なし"
		result.Reason = ""
	}
	return result, nil
}

func (g *VertexGenerator) GenerateSiteChat(
	ctx context.Context,
	history []ChatMessage,
	message string,
) (SiteChatReply, error) {
	conversation, err := json.Marshal(history)
	if err != nil {
		return SiteChatReply{}, fmt.Errorf("encode site chat history: %w", err)
	}
	matchedFAQ := FormatFAQContext(RetrieveRelevantFAQ(embeddedFAQEntries(), message, 5))
	faqSection := ""
	if matchedFAQ != "" {
		faqSection = "\n\n【関連FAQ（JSONL検索結果・優先参照）】\n" + matchedFAQ
	}

	systemInstruction := fmt.Sprintf(`あなたはフリマアプリ「sotto.（ソット）」の案内アシスタントです。
以下の関連FAQおよびサイトガイドのみを根拠に、一般ユーザーにわかりやすく丁寧に日本語で回答してください。
- ソースコード・API・データベースなどの内部仕様や開発者向けの専門用語は絶対に使わないこと
- ガイドに記載がない機能や未対応の機能については「現在対応していません」と正直に答えること
- 回答は簡潔（2〜4文程度）にまとめること
- 関連するページがある場合は action に遷移先を含め、不要な場合は action を null にすること
- action.path に指定できる値は次のいずれかのみ: /browse, /items, /sell, /messages, /profile, /profile/favorites, /profile/listings, /profile/transactions, /profile/history, /profile/profile, /profile/address, /profile/payment, /profile/settings, /login, /register
- 出力は必ず次のJSON形式のみ返すこと: {"reply":"回答テキスト","action":{"label":"ボタンラベル","path":"/sell"}} または {"reply":"回答テキスト","action":null}%s

【サイトガイド】
%s`, faqSection, docs.SiteGuide)

	prompt := fmt.Sprintf(
		"これまでの会話（JSON）: %s\n今回の質問: %q",
		conversation,
		message,
	)

	text, blocked, err := g.generateTextWithStatus(ctx, systemInstruction, prompt, nil, "application/json")
	if err != nil {
		return SiteChatReply{}, err
	}
	if blocked {
		return SiteChatReply{
			Reply: "申し訳ありませんが、その内容にはお答えできません。sotto.の使い方や機能についてご質問ください。",
		}, nil
	}

	return parseSiteChatReply(text)
}

func parseSiteChatReply(raw string) (SiteChatReply, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var result SiteChatReply
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		return SiteChatReply{}, fmt.Errorf("decode site chat reply: %w", err)
	}
	result.Reply = strings.TrimSpace(result.Reply)
	if result.Reply == "" {
		return SiteChatReply{}, errors.New("Vertex AI returned empty site chat reply")
	}
	if result.Action != nil {
		result.Action.Label = strings.TrimSpace(result.Action.Label)
		result.Action.Path = strings.TrimSpace(result.Action.Path)
		if _, ok := allowedSiteChatPaths[result.Action.Path]; !ok || result.Action.Label == "" {
			result.Action = nil
		}
	}
	return result, nil
}

func (g *VertexGenerator) generateText(
	ctx context.Context,
	prompt string,
	images []Image,
	responseMIMEType string,
) (string, error) {
	text, blocked, err := g.generateTextWithStatus(ctx, "", prompt, images, responseMIMEType)
	if err != nil {
		return "", err
	}
	if blocked {
		return "", errors.New("Vertex AI blocked the request")
	}
	return text, nil
}

func (g *VertexGenerator) generateTextWithStatus(
	ctx context.Context,
	systemInstruction string,
	prompt string,
	images []Image,
	responseMIMEType string,
) (string, bool, error) {
	if g.project == "" || g.model == "" {
		return "", false, errors.New("GOOGLE_CLOUD_PROJECT and GEMINI_MODEL must be configured")
	}
	for _, image := range images {
		if len(image.Data) == 0 || (image.MIMEType != "image/jpeg" && image.MIMEType != "image/png" && image.MIMEType != "image/webp") {
			return "", false, errors.New("unsupported image supplied to Vertex AI")
		}
	}

	tokenSource, err := google.DefaultTokenSource(ctx, "https://www.googleapis.com/auth/cloud-platform")
	if err != nil {
		return "", false, fmt.Errorf("load Google Cloud credentials: %w", err)
	}

	endpoint := fmt.Sprintf(
		"https://aiplatform.googleapis.com/v1/projects/%s/locations/global/publishers/google/models/%s:generateContent",
		url.PathEscape(g.project),
		url.PathEscape(g.model),
	)
	parts := make([]any, 0, len(images)+1)
	parts = append(parts, map[string]string{"text": prompt})
	for _, image := range images {
		parts = append(parts, map[string]any{
			"inlineData": map[string]string{
				"mimeType": image.MIMEType,
				"data":     base64.StdEncoding.EncodeToString(image.Data),
			},
		})
	}
	payload := map[string]any{
		"contents": []any{
			map[string]any{"role": "user", "parts": parts},
		},
	}
	if strings.TrimSpace(systemInstruction) != "" {
		payload["systemInstruction"] = map[string]any{
			"parts": []any{map[string]string{"text": systemInstruction}},
		}
	}
	if responseMIMEType != "" {
		payload["generationConfig"] = map[string]string{"responseMimeType": responseMIMEType}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", false, fmt.Errorf("encode Gemini request: %w", err)
	}

	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(requestCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", false, fmt.Errorf("create Gemini request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")

	client := oauth2.NewClient(requestCtx, tokenSource)
	client.Timeout = g.client.Timeout
	response, err := client.Do(request)
	if err != nil {
		return "", false, fmt.Errorf("call Vertex AI: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		errorBody, readErr := io.ReadAll(io.LimitReader(response.Body, 4096))
		if readErr != nil {
			return "", false, fmt.Errorf("read Vertex AI error response: %w", readErr)
		}
		return "", false, fmt.Errorf("Vertex AI returned status %d: %s", response.StatusCode, strings.TrimSpace(string(errorBody)))
	}

	var result struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
			FinishReason string `json:"finishReason"`
		} `json:"candidates"`
		PromptFeedback struct {
			BlockReason string `json:"blockReason"`
		} `json:"promptFeedback"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return "", false, fmt.Errorf("decode Gemini response: %w", err)
	}
	if result.PromptFeedback.BlockReason != "" {
		return "", true, nil
	}
	if len(result.Candidates) == 0 {
		return "", false, errors.New("Vertex AI returned no content")
	}
	if result.Candidates[0].FinishReason == "SAFETY" {
		return "", true, nil
	}
	if len(result.Candidates[0].Content.Parts) == 0 {
		return "", false, errors.New("Vertex AI returned no text")
	}
	text := strings.TrimSpace(result.Candidates[0].Content.Parts[0].Text)
	if text == "" {
		return "", false, errors.New("Vertex AI returned empty text")
	}
	return text, false, nil
}
