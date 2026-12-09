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

type Image struct {
	Data     []byte
	MIMEType string
}

type DescriptionOptions struct {
	Style          string
	CharacterLimit int
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ModerationResult struct {
	IsAppropriate     bool    `json:"is_appropriate"`
	ViolationCategory string  `json:"violation_category"`
	Reason            string  `json:"reason"`
	Confidence        float64 `json:"confidence"`
}

type SiteChatAction struct {
	Label string `json:"label"`
	Path  string `json:"path"`
}

type SiteChatReply struct {
	Reply  string          `json:"reply"`
	Action *SiteChatAction `json:"action,omitempty"`
}

var allowedSiteChatPaths = map[string]struct{}{
	"/browse":               {},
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
	tone, ok := map[string]string{
		"friendly": "親しみやすく自然な口調",
		"simple":   "簡潔で要点が伝わる口調",
		"polite":   "丁寧で落ち着いた口調",
	}[options.Style]
	if !ok {
		return "", errors.New("unsupported description style")
	}
	if options.CharacterLimit == 0 {
		options.CharacterLimit = 100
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
	systemInstruction := fmt.Sprintf(`あなたはフリマアプリ「nook」の案内アシスタントです。
以下のサイトガイドのみを根拠に、一般ユーザーにわかりやすく丁寧に日本語で回答してください。
- ソースコード・API・データベースなどの内部仕様や開発者向けの専門用語は絶対に使わないこと
- ガイドに記載がない機能や未対応の機能については「現在対応していません」と正直に答えること
- 回答は簡潔（2〜4文程度）にまとめること
- 関連するページがある場合は action に遷移先を含め、不要な場合は action を null にすること
- action.path に指定できる値は次のいずれかのみ: /browse, /sell, /messages, /profile, /profile/favorites, /profile/listings, /profile/transactions, /profile/history, /profile/profile, /profile/address, /profile/payment, /profile/settings, /login, /register
- 出力は必ず次のJSON形式のみ返すこと: {"reply":"回答テキスト","action":{"label":"ボタンラベル","path":"/sell"}} または {"reply":"回答テキスト","action":null}

【サイトガイド】
%s`, docs.SiteGuide)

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
			Reply: "申し訳ありませんが、その内容にはお答えできません。nookの使い方や機能についてご質問ください。",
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
