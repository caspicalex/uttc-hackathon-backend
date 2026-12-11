package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"uttc/hackathon/internal/model"
)

type testProductRepository struct {
	created           bool
	item              model.Product
	prices            []int
	subcategoryPrices []int
	likedIDs          map[string]bool
	likedProducts     []model.Product
}

func (r *testProductRepository) CreateDAO(_ context.Context, item model.Product) error {
	r.created = true
	r.item = item
	return nil
}

func (*testProductRepository) ListDAO(context.Context) ([]model.Product, error) {
	return nil, nil
}

func (*testProductRepository) FindByIDDAO(context.Context, string) (model.Product, error) {
	return model.Product{}, nil
}

func (*testProductRepository) ListBySellerDAO(context.Context, string) ([]model.Product, error) {
	return nil, nil
}

func (*testProductRepository) ListPurchasesByBuyerDAO(context.Context, string) ([]model.Product, error) {
	return nil, nil
}

func (r *testProductRepository) ListLikedByUserDAO(context.Context, string) ([]model.Product, error) {
	return r.likedProducts, nil
}

func (r *testProductRepository) LikeProductDAO(_ context.Context, _, productID string) (int, error) {
	if r.likedIDs == nil {
		r.likedIDs = map[string]bool{}
	}
	r.likedIDs[productID] = true
	return len(r.likedIDs), nil
}

func (r *testProductRepository) UnlikeProductDAO(_ context.Context, _, productID string) (int, error) {
	delete(r.likedIDs, productID)
	return len(r.likedIDs), nil
}

func (*testProductRepository) ListImagePathsDAO(context.Context, string) ([]string, error) {
	return nil, nil
}

func (r *testProductRepository) ListPricesByCategoryDAO(context.Context, string) ([]int, error) {
	return r.prices, nil
}

func (r *testProductRepository) ListPricesBySubcategoryDAO(context.Context, string, string) ([]int, error) {
	return r.subcategoryPrices, nil
}

type testMessageRepository struct {
	created bool
}

func (*testMessageRepository) CreateOrGetConversationDAO(context.Context, string, string, string) (model.Conversation, bool, error) {
	return model.Conversation{}, false, nil
}

func (*testMessageRepository) FindConversationDAO(context.Context, string, string, string) (model.Conversation, error) {
	return model.Conversation{
		ID: "conversation", ProductID: "product",
		BuyerID: "sender", BuyerUsername: "buyer",
		SellerID: "seller", SellerUsername: "seller",
	}, nil
}

func (*testMessageRepository) ListConversationsDAO(context.Context, string) ([]model.Conversation, error) {
	return nil, nil
}

func (*testMessageRepository) ListMessagesDAO(context.Context, string) ([]model.Message, error) {
	return nil, nil
}

func (r *testMessageRepository) CreateMessageDAO(context.Context, model.Message) error {
	r.created = true
	return nil
}

func (*testMessageRepository) MarkMessagesReadDAO(context.Context, string, string) error {
	return nil
}

func (*testMessageRepository) ToggleReactionDAO(_ context.Context, _, userID, emoji string) ([]model.MessageReaction, error) {
	if emoji == "" {
		return []model.MessageReaction{}, nil
	}
	return []model.MessageReaction{{UserID: userID, Emoji: emoji}}, nil
}

func (*testMessageRepository) GetDMAutoReplyContextDAO(context.Context, string, string, string) (model.DMAutoReplyContext, error) {
	return model.DMAutoReplyContext{}, nil
}

func TestToggleReactionValidatesEmoji(t *testing.T) {
	service := NewMessageService(&testMessageRepository{})
	if _, err := service.ToggleReactionUsecase(context.Background(), "msg-1", "user-1", "invalid"); !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("expected ErrInvalid for unsupported emoji, got %v", err)
	}
	reactions, err := service.ToggleReactionUsecase(context.Background(), "msg-1", "user-1", "😊")
	if err != nil || len(reactions) != 1 || reactions[0].Emoji != "😊" {
		t.Fatalf("unexpected reactions: %+v, err=%v", reactions, err)
	}
}

func TestRegisterUserRejectsInvalidInputBeforeDatabaseAccess(t *testing.T) {
	_, err := NewUserService(nil).RegisterUserUsecase(context.Background(), model.User{})
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("RegisterUserUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}

func TestUpdateAvatarRejectsInvalidDataBeforeDatabaseAccess(t *testing.T) {
	err := NewUserService(nil).UpdateAvatarUsecase(context.Background(), "user", "data:image/png;base64,AAAA")
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("UpdateAvatarUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}

func TestCreateProductRejectsInvalidInputBeforeDatabaseAccess(t *testing.T) {
	_, err := NewProductService(nil).CreateProductUsecase(context.Background(), model.Product{})
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("CreateProductUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}

func TestSendMessageRejectsEmptyTextBeforeDatabaseAccess(t *testing.T) {
	_, err := NewMessageService(nil).SendMessageUsecase(context.Background(), "conversation", "sender", "  ")
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("SendMessageUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}

func TestCreateProductRejectsUnknownStatusBeforeDatabaseAccess(t *testing.T) {
	item := model.Product{
		Title:       "Item",
		Description: "Description",
		Price:       100,
		Category:    "sample",
		SoldStatus:  model.ItemStatus("unknown"),
	}
	_, err := NewProductService(nil).CreateProductUsecase(context.Background(), item)
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("CreateProductUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}

func TestCreateProductCountsUnicodeCharacters(t *testing.T) {
	repository := &testProductRepository{}
	item := model.Product{
		Title:       strings.Repeat("品", 100),
		Description: strings.Repeat("説", 1000),
		Price:       100,
		Category:    "インテリア",
		Quality:     "目立った傷や汚れなし",
	}

	if _, err := NewProductService(repository).CreateProductUsecase(context.Background(), item); err != nil {
		t.Fatalf("CreateProductUsecase rejected valid Japanese text: %v", err)
	}
	if !repository.created {
		t.Fatal("CreateDAO was not called")
	}
}

func TestGetPriceHistogramIncludesAllCategoryPrices(t *testing.T) {
	repository := &testProductRepository{prices: []int{900, 100, 500, 300}}

	histogram, err := NewProductService(repository).GetPriceHistogramUsecase(context.Background(), " ファッション ", "")
	if err != nil {
		t.Fatalf("GetPriceHistogramUsecase returned an error: %v", err)
	}
	if histogram.Category != "ファッション" || histogram.SampleSize != 4 ||
		histogram.MinPrice != 100 || histogram.MaxPrice != 900 || histogram.FallbackToCategory {
		t.Fatalf("unexpected histogram summary: %+v", histogram)
	}
	counted := 0
	for _, bucket := range histogram.Buckets {
		counted += bucket.Count
	}
	if counted != histogram.SampleSize {
		t.Fatalf("bucket counts = %d, want sample size %d", counted, histogram.SampleSize)
	}
}

func TestGetPriceHistogramUsesSubcategoryWhenAtLeastFiveSamples(t *testing.T) {
	repository := &testProductRepository{
		prices:            []int{1000, 2000, 3000, 4000, 5000, 9000},
		subcategoryPrices: []int{1500, 2000, 2500, 3000, 3500},
	}

	histogram, err := NewProductService(repository).GetPriceHistogramUsecase(context.Background(), "ファッション", "トップス")
	if err != nil {
		t.Fatalf("GetPriceHistogramUsecase returned an error: %v", err)
	}
	if histogram.Subcategory != "トップス" || histogram.FallbackToCategory ||
		histogram.SampleSize != 5 || histogram.MinPrice != 1500 || histogram.MaxPrice != 3500 {
		t.Fatalf("unexpected subcategory histogram: %+v", histogram)
	}
}

func TestGetPriceHistogramFallsBackToCategoryWhenSubcategoryHasFewerThanFiveSamples(t *testing.T) {
	repository := &testProductRepository{
		prices:            []int{1000, 2000, 3000, 4000, 5000, 9000},
		subcategoryPrices: []int{1500, 2000, 2500, 3000},
	}

	histogram, err := NewProductService(repository).GetPriceHistogramUsecase(context.Background(), "ファッション", "ボトムス")
	if err != nil {
		t.Fatalf("GetPriceHistogramUsecase returned an error: %v", err)
	}
	if histogram.Subcategory != "ボトムス" || !histogram.FallbackToCategory ||
		histogram.SampleSize != 6 || histogram.MinPrice != 1000 || histogram.MaxPrice != 9000 {
		t.Fatalf("unexpected fallback histogram: %+v", histogram)
	}
}

func TestCreateProductStoresMultipleImagePathsAndKeepsFirstPath(t *testing.T) {
	repository := &testProductRepository{}
	item := model.Product{
		Title:       "Item",
		Description: "Description",
		Price:       100,
		Category:    "ファッション",
		ImagePaths:  []string{"https://example.test/one.jpg", "https://example.test/two.jpg"},
	}

	created, err := NewProductService(repository).CreateProductUsecase(context.Background(), item)
	if err != nil {
		t.Fatalf("CreateProductUsecase returned an error: %v", err)
	}
	if len(repository.item.ImagePaths) != 2 || repository.item.ImagePath != item.ImagePaths[0] ||
		created.ImagePath != item.ImagePaths[0] {
		t.Fatalf("created image fields = %+v, want both paths and first path %q", repository.item, item.ImagePaths[0])
	}
}

func TestCreateProductRejectsNonHTTPImagePath(t *testing.T) {
	item := model.Product{
		Title:       "Item",
		Description: "Description",
		Price:       100,
		Category:    "ファッション",
		ImagePaths:  []string{"javascript:alert(1)"},
	}
	if _, err := NewProductService(nil).CreateProductUsecase(context.Background(), item); !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("CreateProductUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}

func TestSendMessageCountsUnicodeCharacters(t *testing.T) {
	repository := &testMessageRepository{}
	text := strings.Repeat("日", 1000)

	if _, err := NewMessageService(repository).SendMessageUsecase(context.Background(), "conversation", "sender", text); err != nil {
		t.Fatalf("SendMessageUsecase rejected a message within the character limit: %v", err)
	}
	if !repository.created {
		t.Fatal("CreateMessageDAO was not called")
	}
}

func TestLikeAndUnlikeProductUsecase(t *testing.T) {
	repository := &testProductRepository{
		likedProducts: []model.Product{{ID: "item-1", Title: "Sneakers"}},
	}
	service := NewProductService(repository)

	if _, err := service.LikeProductUsecase(context.Background(), "", "item-1"); !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("LikeProductUsecase empty user error = %v, want %v", err, model.ErrInvalid)
	}
	if _, err := service.LikeProductUsecase(context.Background(), "user-1", ""); !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("LikeProductUsecase empty product error = %v, want %v", err, model.ErrInvalid)
	}

	status, err := service.LikeProductUsecase(context.Background(), "user-1", "item-1")
	if err != nil || !status.Liked || status.LikeCount != 1 {
		t.Fatalf("LikeProductUsecase = %+v, err=%v", status, err)
	}

	likes, err := service.ListMyLikesUsecase(context.Background(), "user-1")
	if err != nil || len(likes) != 1 || likes[0].ID != "item-1" {
		t.Fatalf("ListMyLikesUsecase = %+v, err=%v", likes, err)
	}

	status, err = service.UnlikeProductUsecase(context.Background(), "user-1", "item-1")
	if err != nil || status.Liked || status.LikeCount != 0 {
		t.Fatalf("UnlikeProductUsecase = %+v, err=%v", status, err)
	}
}
