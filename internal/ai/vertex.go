package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"io"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type VertexGenerator struct {
	project  string
	location string
	model    string
	client   *http.Client
}

func GenerateDescription(ctx context.Context, title, category, quality string) (string, error) {
	return NewVertexGenerator().GenerateDescription(ctx, title, category, quality)
}

func NewVertexGenerator() *VertexGenerator {
	location := os.Getenv("GOOGLE_CLOUD_LOCATION")
	model := os.Getenv("GEMINI_MODEL")
	return &VertexGenerator{
		project:  os.Getenv("GOOGLE_CLOUD_PROJECT"),
		location: location,
		model:    model,
		client:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (g *VertexGenerator) GenerateDescription(ctx context.Context, title, category, quality string) (string, error) {
	if g.project == "" {
		return "", errors.New("GOOGLE_CLOUD_PROJECT is not configured")
	}

	tokenSource, err := google.DefaultTokenSource(ctx, "https://www.googleapis.com/auth/cloud-platform")
	if err != nil {
		return "", fmt.Errorf("load Google Cloud credentials: %w", err)
	}

	endpoint := fmt.Sprintf(
		"https://aiplatform.googleapis.com/v1/projects/%s/locations/global/publishers/google/models/%s:generateContent",
		url.PathEscape(g.project),
		url.PathEscape(g.model),
	)
	prompt := fmt.Sprintf(
		`あなたはフリマアプリの商品説明ライターです。以下の商品情報をもとに、
		100文字以内で商品説明を生成してください。情報を推測して追加しないでください。
		商品情報:
		{
			"title": %q,
			"category": %q,
			"quality": %q
		}`,
		title,
		category,
		quality,
	)
	payload := map[string]any{
		"contents": []any{
			map[string]any{
				"role": "user",
				"parts": []any{
					map[string]string{"text": prompt},
				},
			},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode Gemini request: %w", err)
	}

	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(requestCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create Gemini request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")

	client := oauth2.NewClient(requestCtx, tokenSource)
	client.Timeout = g.client.Timeout
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("call Vertex AI: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		// return "", fmt.Errorf("Vertex AI returned status %d", response.StatusCode)
		body, _ := io.ReadAll(response.Body)
		return "", fmt.Errorf("Vertex AI returned status %d (url=%s): %s", response.StatusCode, endpoint, string(body))
	}

	var result struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode Gemini response: %w", err)
	}
	if len(result.Candidates) == 0 || len(result.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("Vertex AI returned no description")
	}

	description := strings.TrimSpace(result.Candidates[0].Content.Parts[0].Text)
	if description == "" {
		return "", errors.New("Vertex AI returned an empty description")
	}
	return description, nil
}
