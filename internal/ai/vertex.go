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

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type Generator interface {
	GenerateDescription(ctx context.Context, title, category, condition string) (string, error)
}

type VertexGenerator struct {
	project  string
	location string
	model    string
	client   *http.Client
}

func NewVertexGenerator() *VertexGenerator {
	project := os.Getenv("GOOGLE_CLOUD_PROJECT")
	location := os.Getenv("GOOGLE_CLOUD_LOCATION")
	if location == "" {
		location = "us-central1"
	}
	model := os.Getenv("GEMINI_MODEL")
	if model == "" {
		model = "gemini-2.5-flash"
	}

	return &VertexGenerator{
		project:  project,
		location: location,
		model:    model,
		client:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (g *VertexGenerator) GenerateDescription(ctx context.Context, title, category, condition string) (string, error) {
	if g.project == "" {
		return "", errors.New("GOOGLE_CLOUD_PROJECT is not configured")
	}
	if g.location == "" || g.model == "" {
		return "", errors.New("Vertex AI location or Gemini model is not configured")
	}

	tokenSource, err := google.DefaultTokenSource(ctx, "https://www.googleapis.com/auth/cloud-platform")
	if err != nil {
		return "", fmt.Errorf("load Google Cloud credentials: %w", err)
	}

	endpoint := fmt.Sprintf(
		"https://%s-aiplatform.googleapis.com/v1/projects/%s/locations/%s/publishers/google/models/%s:generateContent",
		url.PathEscape(g.location),
		url.PathEscape(g.project),
		url.PathEscape(g.location),
		url.PathEscape(g.model),
	)
	payload := struct {
		Contents []struct {
			Role  string `json:"role"`
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"contents"`
	}{
		Contents: []struct {
			Role  string `json:"role"`
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		}{{
			Role: "user",
			Parts: []struct {
				Text string `json:"text"`
			}{{Text: fmt.Sprintf(
				"あなたはフリマアプリの商品説明ライターです。与えられた情報だけを使い、購入者に伝わる自然な日本語の商品説明を120文字以内で作成してください。情報を推測して追加しないでください。\n商品名: %s\nカテゴリ: %s\n商品の状態: %s",
				title, category, condition,
			)}},
		}},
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
		return "", fmt.Errorf("Vertex AI returned status %d", response.StatusCode)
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
