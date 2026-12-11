package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"uttc/hackathon/internal/ai"
)

type testImageStorage struct {
	calls       int
	contentType string
}

func (s *testImageStorage) Upload(_ context.Context, _ []byte, contentType string) (string, error) {
	s.calls++
	s.contentType = contentType
	return "https://images.example.test/item.png", nil
}

type testAIService struct {
	title       string
	description string
	images      []ai.Image
}

func (*testAIService) GenerateDescriptionUsecase(context.Context, string, string, string, ai.DescriptionOptions) (string, error) {
	return "商品説明", nil
}

func (*testAIService) GenerateListingChatUsecase(context.Context, string, string, string, string, []ai.ChatMessage, string) (string, error) {
	return "回答", nil
}

func (s *testAIService) ModerateProductUsecase(_ context.Context, title, description string, images []ai.Image) (ai.ModerationResult, error) {
	s.title = title
	s.description = description
	s.images = images
	return ai.ModerationResult{IsAppropriate: true, ViolationCategory: "なし", Confidence: 0.99}, nil
}

func (*testAIService) GenerateSiteChatUsecase(context.Context, []ai.ChatMessage, string) (ai.SiteChatReply, error) {
	return ai.SiteChatReply{
		Reply:  "出品ページから出品できます。",
		Action: &ai.SiteChatAction{Label: "出品ページを開く", Path: "/sell"},
	}, nil
}

func (*testAIService) GenerateSearchIntentUsecase(context.Context, string, []ai.SearchRefinement) (ai.SearchIntent, error) {
	return ai.SearchIntent{
		Categories:    []string{"ファッション"},
		Subcategories: []string{"トップス"},
		Keywords:      []string{"服", "シャツ"},
		Summary:       "ファッションの衣類を検索しました",
	}, nil
}

func TestImageUploadValidatesAndStoresImage(t *testing.T) {
	body, contentType := imageMultipart(t, false)
	request := httptest.NewRequest(http.MethodPost, "/api/uploads/images", body)
	request.Header.Set("Content-Type", contentType)
	response := httptest.NewRecorder()
	storage := &testImageStorage{}

	NewImageHandler(storage).Upload(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if storage.calls != 1 || storage.contentType != "image/png" {
		t.Fatalf("storage calls/type = %d/%q, want 1/image/png", storage.calls, storage.contentType)
	}
	var result map[string][]string
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(result["imagePaths"]) != 1 || result["imagePaths"][0] != "https://images.example.test/item.png" {
		t.Fatalf("imagePaths = %#v", result["imagePaths"])
	}
}

func TestImageUploadRejectsNonImage(t *testing.T) {
	body, contentType := imageMultipart(t, true)
	request := httptest.NewRequest(http.MethodPost, "/api/uploads/images", body)
	request.Header.Set("Content-Type", contentType)
	response := httptest.NewRecorder()
	storage := &testImageStorage{}

	NewImageHandler(storage).Upload(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if storage.calls != 0 {
		t.Fatalf("storage calls = %d, want 0", storage.calls)
	}
}

func TestModerateProductPassesImageAndTextToAI(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("title", "バッグ"); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("description", "本革のバッグです"); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("images", "image.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte{137, 80, 78, 71, 13, 10, 26, 10}); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/ai/moderate-product", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	service := &testAIService{}

	NewAIHandler(service).ModerateProduct(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if service.title != "バッグ" || service.description != "本革のバッグです" ||
		len(service.images) != 1 || service.images[0].MIMEType != "image/png" {
		t.Fatalf("AI received title=%q description=%q images=%d", service.title, service.description, len(service.images))
	}
}

func imageMultipart(t *testing.T, textFile bool) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("images", "image.png")
	if err != nil {
		t.Fatal(err)
	}
	data := []byte{137, 80, 78, 71, 13, 10, 26, 10}
	if textFile {
		data = []byte("not an image")
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return &body, writer.FormDataContentType()
}
