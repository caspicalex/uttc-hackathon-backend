package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type DescriptionGenerator interface {
	GenerateDescription(ctx context.Context, title, category, condition string) (string, error)
}

type user struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash []byte `json:"-"`
}

type product struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	Category    string    `json:"category"`
	Condition   string    `json:"condition"`
	ImageURL    string    `json:"imageUrl"`
	SellerID    string    `json:"sellerId"`
	SellerName  string    `json:"sellerName"`
	BuyerID     string    `json:"-"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

type message struct {
	ID         string    `json:"id"`
	SenderID   string    `json:"senderId"`
	SenderName string    `json:"senderName"`
	Text       string    `json:"text"`
	CreatedAt  time.Time `json:"createdAt"`
}

type conversation struct {
	ID         string    `json:"id"`
	ProductID  string    `json:"productId"`
	BuyerID    string    `json:"buyerId"`
	BuyerName  string    `json:"buyerName"`
	SellerID   string    `json:"sellerId"`
	SellerName string    `json:"sellerName"`
	Messages   []message `json:"messages"`
}

type Server struct {
	mu             sync.RWMutex
	users          map[string]user
	userByEmail    map[string]string
	sessions       map[string]string
	products       map[string]product
	conversations  map[string]conversation
	generator      DescriptionGenerator
	frontendOrigin string
}

func NewServer(generator DescriptionGenerator) *Server {
	origin := os.Getenv("FRONTEND_ORIGIN")
	if origin == "" {
		origin = "http://localhost:5173"
	}

	server := &Server{
		users:          make(map[string]user),
		userByEmail:    make(map[string]string),
		sessions:       make(map[string]string),
		products:       make(map[string]product),
		conversations:  make(map[string]conversation),
		generator:      generator,
		frontendOrigin: origin,
	}
	server.seedProducts()
	return server
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /api/products", s.listProducts)
	mux.HandleFunc("GET /api/products/{id}", s.getProduct)
	mux.HandleFunc("POST /api/products", s.createProduct)
	mux.HandleFunc("POST /api/products/{id}/purchase", s.purchaseProduct)
	mux.HandleFunc("POST /api/auth/register", s.register)
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("GET /api/me/products", s.listMyProducts)
	mux.HandleFunc("GET /api/me/purchases", s.listMyPurchases)
	mux.HandleFunc("POST /api/conversations", s.createConversation)
	mux.HandleFunc("GET /api/conversations", s.listConversations)
	mux.HandleFunc("GET /api/conversations/{id}/messages", s.listMessages)
	mux.HandleFunc("POST /api/conversations/{id}/messages", s.sendMessage)
	mux.HandleFunc("POST /api/ai/description", s.generateDescription)
	return s.cors(mux)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) listProducts(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	products := make([]product, 0, len(s.products))
	for _, item := range s.products {
		products = append(products, item)
	}
	sort.Slice(products, func(i, j int) bool {
		return products[i].CreatedAt.After(products[j].CreatedAt)
	})
	writeJSON(w, http.StatusOK, products)
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, exists := s.products[r.PathValue("id")]
	if !exists {
		writeError(w, http.StatusNotFound, "商品が見つかりません")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) listMyProducts(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]product, 0)
	for _, item := range s.products {
		if item.SellerID == currentUser.ID {
			items = append(items, item)
		}
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) listMyPurchases(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]product, 0)
	for _, item := range s.products {
		if item.BuyerID == currentUser.ID {
			items = append(items, item)
		}
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	seller, ok := s.authenticate(w, r)
	if !ok {
		return
	}

	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Price       int    `json:"price"`
		Category    string `json:"category"`
		Condition   string `json:"condition"`
		ImageURL    string `json:"imageUrl"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.Category = strings.TrimSpace(input.Category)
	if input.Title == "" || input.Description == "" || input.Category == "" || input.Price <= 0 {
		writeError(w, http.StatusBadRequest, "商品名・説明・カテゴリ・正の価格を入力してください")
		return
	}

	item := product{
		ID:          newID(),
		Title:       input.Title,
		Description: input.Description,
		Price:       input.Price,
		Category:    input.Category,
		Condition:   input.Condition,
		ImageURL:    input.ImageURL,
		SellerID:    seller.ID,
		SellerName:  seller.Name,
		Status:      "available",
		CreatedAt:   time.Now().UTC(),
	}
	s.mu.Lock()
	s.products[item.ID] = item
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) purchaseProduct(w http.ResponseWriter, r *http.Request) {
	buyer, ok := s.authenticate(w, r)
	if !ok {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	item, exists := s.products[r.PathValue("id")]
	if !exists {
		writeError(w, http.StatusNotFound, "商品が見つかりません")
		return
	}
	if item.Status != "available" {
		writeError(w, http.StatusConflict, "この商品は購入できません")
		return
	}
	if item.SellerID == buyer.ID {
		writeError(w, http.StatusBadRequest, "自分が出品した商品は購入できません")
		return
	}
	item.Status = "sold"
	item.BuyerID = buyer.ID
	s.products[item.ID] = item
	s.ensureConversationLocked(item, buyer)
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if input.Name == "" || !strings.Contains(input.Email, "@") || len(input.Password) < 8 || len(input.Password) > 72 {
		writeError(w, http.StatusBadRequest, "名前・有効なメールアドレス・8〜72文字のパスワードを入力してください")
		return
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "パスワードを処理できませんでした")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.userByEmail[input.Email]; exists {
		writeError(w, http.StatusConflict, "このメールアドレスは登録済みです")
		return
	}
	newUser := user{ID: newID(), Name: input.Name, Email: input.Email, PasswordHash: passwordHash}
	token := newID() + newID()
	s.users[newUser.ID] = newUser
	s.userByEmail[newUser.Email] = newUser.ID
	s.sessions[token] = newUser.ID
	writeJSON(w, http.StatusCreated, map[string]any{"token": token, "user": publicUser(newUser)})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	s.mu.Lock()
	defer s.mu.Unlock()
	id, exists := s.userByEmail[email]
	if !exists || bcrypt.CompareHashAndPassword(s.users[id].PasswordHash, []byte(input.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "メールアドレスまたはパスワードが違います")
		return
	}
	token := newID() + newID()
	s.sessions[token] = id
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": publicUser(s.users[id])})
}

func (s *Server) createConversation(w http.ResponseWriter, r *http.Request) {
	buyer, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	var input struct {
		ProductID string `json:"productId"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	item, exists := s.products[input.ProductID]
	if !exists {
		writeError(w, http.StatusNotFound, "商品が見つかりません")
		return
	}
	if item.SellerID == buyer.ID {
		writeError(w, http.StatusBadRequest, "自分の商品には問い合わせできません")
		return
	}
	thread, created := s.ensureConversationLocked(item, buyer)
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, thread)
}

func (s *Server) ensureConversationLocked(item product, buyer user) (conversation, bool) {
	for _, thread := range s.conversations {
		if thread.ProductID == item.ID && thread.BuyerID == buyer.ID {
			return thread, false
		}
	}
	thread := conversation{
		ID:         newID(),
		ProductID:  item.ID,
		BuyerID:    buyer.ID,
		BuyerName:  buyer.Name,
		SellerID:   item.SellerID,
		SellerName: item.SellerName,
		Messages:   []message{},
	}
	s.conversations[thread.ID] = thread
	return thread, true
}

func (s *Server) listConversations(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	threads := make([]conversation, 0)
	for _, thread := range s.conversations {
		if thread.BuyerID == currentUser.ID || thread.SellerID == currentUser.ID {
			threads = append(threads, thread)
		}
	}
	writeJSON(w, http.StatusOK, threads)
}

func (s *Server) listMessages(w http.ResponseWriter, r *http.Request) {
	s.withConversation(w, r, func(thread conversation) {
		writeJSON(w, http.StatusOK, thread.Messages)
	})
}

func (s *Server) sendMessage(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	var input struct {
		Text string `json:"text"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Text = strings.TrimSpace(input.Text)
	if input.Text == "" || len(input.Text) > 2000 {
		writeError(w, http.StatusBadRequest, "メッセージは1〜2000文字で入力してください")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	thread, exists := s.conversations[r.PathValue("id")]
	if !exists {
		writeError(w, http.StatusNotFound, "会話が見つかりません")
		return
	}
	if thread.BuyerID != currentUser.ID && thread.SellerID != currentUser.ID {
		writeError(w, http.StatusForbidden, "この会話にアクセスできません")
		return
	}
	thread.Messages = append(thread.Messages, message{
		ID:         newID(),
		SenderID:   currentUser.ID,
		SenderName: currentUser.Name,
		Text:       input.Text,
		CreatedAt:  time.Now().UTC(),
	})
	s.conversations[thread.ID] = thread
	writeJSON(w, http.StatusCreated, thread.Messages[len(thread.Messages)-1])
}

func (s *Server) withConversation(w http.ResponseWriter, r *http.Request, action func(conversation)) {
	currentUser, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	thread, exists := s.conversations[r.PathValue("id")]
	if !exists {
		writeError(w, http.StatusNotFound, "会話が見つかりません")
		return
	}
	if thread.BuyerID != currentUser.ID && thread.SellerID != currentUser.ID {
		writeError(w, http.StatusForbidden, "この会話にアクセスできません")
		return
	}
	action(thread)
}

func (s *Server) generateDescription(w http.ResponseWriter, r *http.Request) {
	if s.generator == nil {
		writeError(w, http.StatusServiceUnavailable, "Gemini APIが設定されていません")
		return
	}
	var input struct {
		Title     string `json:"title"`
		Category  string `json:"category"`
		Condition string `json:"condition"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	input.Category = strings.TrimSpace(input.Category)
	if input.Title == "" || input.Category == "" {
		writeError(w, http.StatusBadRequest, "商品名とカテゴリを入力してください")
		return
	}
	description, err := s.generator.GenerateDescription(r.Context(), input.Title, input.Category, input.Condition)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Gemini APIの呼び出しに失敗しました: %v", err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"description": description})
}

func (s *Server) authenticate(w http.ResponseWriter, r *http.Request) (user, bool) {
	const prefix = "Bearer "
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, prefix) {
		writeError(w, http.StatusUnauthorized, "ログインが必要です")
		return user{}, false
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, exists := s.sessions[token]
	if !exists {
		writeError(w, http.StatusUnauthorized, "ログインが必要です")
		return user{}, false
	}
	return s.users[id], true
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin == s.frontendOrigin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) seedProducts() {
	items := []product{
		{ID: "item-001", Title: "レザーショルダーバッグ", Description: "やわらかな本革のショルダーバッグ。使用感少なめです。", Price: 4800, Category: "ファッション", Condition: "目立った傷や汚れなし", ImageURL: "https://images.unsplash.com/photo-1548036328-c9fa89d128fa?auto=format&fit=crop&w=900&q=85", SellerID: "seller-1", SellerName: "mii", Status: "available", CreatedAt: time.Now().Add(-2 * time.Hour).UTC()},
		{ID: "item-002", Title: "フィルムカメラ OLYMPUS", Description: "動作確認済み。レトロな写真が撮れます。", Price: 7600, Category: "家電・カメラ", Condition: "やや傷や汚れあり", ImageURL: "https://images.unsplash.com/photo-1516035069371-29a1b244cc32?auto=format&fit=crop&w=900&q=85", SellerID: "seller-2", SellerName: "haru", Status: "available", CreatedAt: time.Now().Add(-4 * time.Hour).UTC()},
		{ID: "item-003", Title: "ハンドメイド フラワーベース", Description: "一点ものの小さな花瓶。デスクにもぴったり。", Price: 2200, Category: "インテリア", Condition: "未使用に近い", ImageURL: "https://images.unsplash.com/photo-1578500494198-246f612d3b3d?auto=format&fit=crop&w=900&q=85", SellerID: "seller-3", SellerName: "ao", Status: "available", CreatedAt: time.Now().Add(-8 * time.Hour).UTC()},
		{ID: "item-004", Title: "北欧デザインの腕時計", Description: "シンプルで合わせやすいデザインです。電池交換済み。", Price: 5900, Category: "ファッション", Condition: "目立った傷や汚れなし", ImageURL: "https://images.unsplash.com/photo-1523275335684-37898b6baf30?auto=format&fit=crop&w=900&q=85", SellerID: "seller-4", SellerName: "yuki", Status: "available", CreatedAt: time.Now().Add(-12 * time.Hour).UTC()},
		{ID: "item-005", Title: "暮らしのうつわ 2枚セット", Description: "作家さんの器です。食卓が明るくなります。", Price: 3400, Category: "キッチン", Condition: "目立った傷や汚れなし", ImageURL: "https://images.unsplash.com/photo-1578749556568-bc2c40e68b61?auto=format&fit=crop&w=900&q=85", SellerID: "seller-5", SellerName: "nana", Status: "available", CreatedAt: time.Now().Add(-1 * 24 * time.Hour).UTC()},
		{ID: "item-006", Title: "キャンバススニーカー", Description: "春色のスニーカー。数回着用しました。", Price: 2800, Category: "ファッション", Condition: "やや傷や汚れあり", ImageURL: "https://images.unsplash.com/photo-1542291026-7eec264c27ff?auto=format&fit=crop&w=900&q=85", SellerID: "seller-6", SellerName: "kei", Status: "available", CreatedAt: time.Now().Add(-2 * 24 * time.Hour).UTC()},
	}
	for _, item := range items {
		s.products[item.ID] = item
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "リクエスト形式が正しくありません")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "リクエスト本文には1つのJSONオブジェクトを指定してください")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		fmt.Fprintf(os.Stderr, "encode response: %v\n", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func newID() string {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		panic(fmt.Errorf("generate ID: %w", err))
	}
	return hex.EncodeToString(value[:])
}

func publicUser(value user) map[string]string {
	return map[string]string{"id": value.ID, "name": value.Name, "email": value.Email}
}
