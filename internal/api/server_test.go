package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterPublishPurchaseAndMessage(t *testing.T) {
	server := NewServer(nil)
	handler := server.Handler()

	ownerToken := registerTestUser(t, handler, "owner@example.com")
	created := performJSONRequest(t, handler, http.MethodPost, "/api/products", ownerToken, map[string]any{
		"title":       "手作りの花瓶",
		"description": "小さな花瓶です",
		"price":       1800,
		"category":    "インテリア",
		"condition":   "未使用に近い",
	})
	if created.Code != http.StatusCreated {
		t.Fatalf("create product: status %d, body %s", created.Code, created.Body)
	}
	var item product
	if err := json.Unmarshal(created.Body.Bytes(), &item); err != nil {
		t.Fatalf("decode created product: %v", err)
	}
	detail := performJSONRequest(t, handler, http.MethodGet, "/api/products/"+item.ID, "", nil)
	if detail.Code != http.StatusOK {
		t.Fatalf("get product detail: status %d, body %s", detail.Code, detail.Body)
	}
	listed := performJSONRequest(t, handler, http.MethodGet, "/api/me/products", ownerToken, nil)
	if listed.Code != http.StatusOK {
		t.Fatalf("list own products: status %d, body %s", listed.Code, listed.Body)
	}

	buyerToken := registerTestUser(t, handler, "buyer@example.com")
	purchased := performJSONRequest(t, handler, http.MethodPost, "/api/products/"+item.ID+"/purchase", buyerToken, nil)
	if purchased.Code != http.StatusOK {
		t.Fatalf("purchase product: status %d, body %s", purchased.Code, purchased.Body)
	}
	purchases := performJSONRequest(t, handler, http.MethodGet, "/api/me/purchases", buyerToken, nil)
	if purchases.Code != http.StatusOK {
		t.Fatalf("list purchases: status %d, body %s", purchases.Code, purchases.Body)
	}
	var purchasedItems []product
	if err := json.Unmarshal(purchases.Body.Bytes(), &purchasedItems); err != nil {
		t.Fatalf("decode purchases: %v", err)
	}
	if len(purchasedItems) != 1 || purchasedItems[0].ID != item.ID {
		t.Fatalf("unexpected purchase history: %+v", purchasedItems)
	}

	threadResponse := performJSONRequest(t, handler, http.MethodPost, "/api/conversations", buyerToken, map[string]string{
		"productId": item.ID,
	})
	if threadResponse.Code != http.StatusOK {
		t.Fatalf("create conversation: status %d, body %s", threadResponse.Code, threadResponse.Body)
	}
	var thread conversation
	if err := json.Unmarshal(threadResponse.Body.Bytes(), &thread); err != nil {
		t.Fatalf("decode conversation: %v", err)
	}

	messageResponse := performJSONRequest(t, handler, http.MethodPost, "/api/conversations/"+thread.ID+"/messages", buyerToken, map[string]string{
		"text": "発送について教えてください",
	})
	if messageResponse.Code != http.StatusCreated {
		t.Fatalf("send message: status %d, body %s", messageResponse.Code, messageResponse.Body)
	}

	messagesResponse := performJSONRequest(t, handler, http.MethodGet, "/api/conversations/"+thread.ID+"/messages", buyerToken, nil)
	if messagesResponse.Code != http.StatusOK {
		t.Fatalf("list messages: status %d, body %s", messagesResponse.Code, messagesResponse.Body)
	}
	var messages []message
	if err := json.Unmarshal(messagesResponse.Body.Bytes(), &messages); err != nil {
		t.Fatalf("decode messages: %v", err)
	}
	if len(messages) != 1 || messages[0].Text != "発送について教えてください" {
		t.Fatalf("unexpected messages: %+v", messages)
	}
	outsiderToken := registerTestUser(t, handler, "outsider@example.com")
	forbidden := performJSONRequest(t, handler, http.MethodGet, "/api/conversations/"+thread.ID+"/messages", outsiderToken, nil)
	if forbidden.Code != http.StatusForbidden {
		t.Fatalf("expected outsider to be forbidden, got %d: %s", forbidden.Code, forbidden.Body)
	}
}

func TestProtectedRoutesRequireAuthentication(t *testing.T) {
	server := NewServer(nil)
	response := performJSONRequest(t, server.Handler(), http.MethodPost, "/api/products", "", map[string]any{
		"title": "商品",
	})
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized response, got %d: %s", response.Code, response.Body)
	}
}

func registerTestUser(t *testing.T, handler http.Handler, email string) string {
	t.Helper()
	response := performJSONRequest(t, handler, http.MethodPost, "/api/auth/register", "", map[string]string{
		"name":     "テストユーザー",
		"email":    email,
		"password": "test-password-123",
	})
	if response.Code != http.StatusCreated {
		t.Fatalf("register user: status %d, body %s", response.Code, response.Body)
	}
	var result struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode registration: %v", err)
	}
	return result.Token
}

func performJSONRequest(t *testing.T, handler http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var encoded bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&encoded).Encode(body); err != nil {
			t.Fatalf("encode request: %v", err)
		}
	}
	request := httptest.NewRequest(method, path, &encoded)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
