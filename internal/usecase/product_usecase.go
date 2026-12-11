package usecase

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/oklog/ulid/v2"
	"uttc/hackathon/internal/dao"
	"uttc/hackathon/internal/model"
)

type ProductService interface {
	ListProductsUsecase(context.Context) ([]model.Product, error)
	GetProductUsecase(context.Context, string) (model.Product, error)
	ListMyProductsUsecase(context.Context, string) ([]model.Product, error)
	ListMyPurchasesUsecase(context.Context, string) ([]model.Product, error)
	ListMyLikesUsecase(context.Context, string) ([]model.Product, error)
	LikeProductUsecase(context.Context, string, string) (model.LikeStatus, error)
	UnlikeProductUsecase(context.Context, string, string) (model.LikeStatus, error)
	CreateProductUsecase(context.Context, model.Product) (model.Product, error)
	GetPriceHistogramUsecase(context.Context, string, string) (model.PriceHistogram, error)
}

type productUsecase struct {
	repository dao.ProductRepository
}

func NewProductService(repo dao.ProductRepository) ProductService {
	return &productUsecase{repository: repo}
}

func (s *productUsecase) ListProductsUsecase(ctx context.Context) ([]model.Product, error) {
	return s.repository.ListDAO(ctx)
}

func (s *productUsecase) GetProductUsecase(ctx context.Context, productID string) (model.Product, error) {
	return s.repository.FindByIDDAO(ctx, productID)
}

func (s *productUsecase) ListMyProductsUsecase(ctx context.Context, sellerID string) ([]model.Product, error) {
	return s.repository.ListBySellerDAO(ctx, sellerID)
}

func (s *productUsecase) ListMyPurchasesUsecase(ctx context.Context, buyerID string) ([]model.Product, error) {
	return s.repository.ListPurchasesByBuyerDAO(ctx, buyerID)
}

func (s *productUsecase) ListMyLikesUsecase(ctx context.Context, userID string) ([]model.Product, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, model.ErrInvalid
	}
	return s.repository.ListLikedByUserDAO(ctx, userID)
}

func (s *productUsecase) LikeProductUsecase(ctx context.Context, userID, productID string) (model.LikeStatus, error) {
	userID = strings.TrimSpace(userID)
	productID = strings.TrimSpace(productID)
	if userID == "" || productID == "" {
		return model.LikeStatus{}, model.ErrInvalid
	}
	count, err := s.repository.LikeProductDAO(ctx, userID, productID)
	if err != nil {
		return model.LikeStatus{}, err
	}
	return model.LikeStatus{Liked: true, LikeCount: count}, nil
}

func (s *productUsecase) UnlikeProductUsecase(ctx context.Context, userID, productID string) (model.LikeStatus, error) {
	userID = strings.TrimSpace(userID)
	productID = strings.TrimSpace(productID)
	if userID == "" || productID == "" {
		return model.LikeStatus{}, model.ErrInvalid
	}
	count, err := s.repository.UnlikeProductDAO(ctx, userID, productID)
	if err != nil {
		return model.LikeStatus{}, err
	}
	return model.LikeStatus{Liked: false, LikeCount: count}, nil
}

const minSubcategoryHistogramSamples = 5

func (s *productUsecase) GetPriceHistogramUsecase(ctx context.Context, category, subcategory string) (model.PriceHistogram, error) {
	category = strings.TrimSpace(category)
	subcategory = strings.TrimSpace(subcategory)
	if category == "" || utf8.RuneCountInString(category) > 100 || utf8.RuneCountInString(subcategory) > 100 {
		return model.PriceHistogram{}, model.ErrInvalid
	}

	var prices []int
	var err error
	fallbackToCategory := false

	if subcategory != "" {
		prices, err = s.repository.ListPricesBySubcategoryDAO(ctx, category, subcategory)
		if err != nil {
			return model.PriceHistogram{}, fmt.Errorf("get subcategory price histogram: %w", err)
		}
		if len(prices) < minSubcategoryHistogramSamples {
			fallbackToCategory = true
			prices, err = s.repository.ListPricesByCategoryDAO(ctx, category)
			if err != nil {
				return model.PriceHistogram{}, fmt.Errorf("get price histogram: %w", err)
			}
		}
	} else {
		prices, err = s.repository.ListPricesByCategoryDAO(ctx, category)
		if err != nil {
			return model.PriceHistogram{}, fmt.Errorf("get price histogram: %w", err)
		}
	}

	if len(prices) == 0 {
		return model.PriceHistogram{
			Category:           category,
			Subcategory:        subcategory,
			FallbackToCategory: fallbackToCategory,
			Buckets:            []model.PriceBucket{},
		}, nil
	}

	sort.Ints(prices)
	minPrice, maxPrice := prices[0], prices[len(prices)-1]
	var buckets []model.PriceBucket
	if minPrice == maxPrice {
		buckets = []model.PriceBucket{{MinPrice: minPrice, MaxPrice: maxPrice, Count: len(prices)}}
	} else {
		step := getPriceStep(maxPrice - minPrice)
		origin := (minPrice / step) * step
		bucketCount := (maxPrice-origin)/step + 1
		buckets = make([]model.PriceBucket, bucketCount)
		for index := range buckets {
			lowerBound := origin + index*step
			upperBound := lowerBound + step - 1
			buckets[index] = model.PriceBucket{MinPrice: lowerBound, MaxPrice: upperBound}
		}
		for _, price := range prices {
			index := (price - origin) / step
			if index >= len(buckets) {
				index = len(buckets) - 1
			}
			buckets[index].Count++
		}
	}
	return model.PriceHistogram{
		Category:           category,
		Subcategory:        subcategory,
		FallbackToCategory: fallbackToCategory,
		SampleSize:         len(prices),
		MinPrice:           minPrice,
		MaxPrice:           maxPrice,
		Buckets:            buckets,
	}, nil
}

func getPriceStep(span int) int {
	steps := []int{
		100, 200, 500, 1000, 2000, 2500, 5000,
		10000, 15000, 20000, 25000, 50000, 100000, 200000, 500000, 1000000,
	}
	target := (span + 4) / 5
	for _, step := range steps {
		if step >= target {
			return step
		}
	}
	return ((target + 999999) / 1000000) * 1000000
}

func (s *productUsecase) CreateProductUsecase(ctx context.Context, item model.Product) (model.Product, error) {
	item.Title = strings.TrimSpace(item.Title)
	item.Description = strings.TrimSpace(item.Description)
	item.Category = strings.TrimSpace(item.Category)
	item.Subcategory = strings.TrimSpace(item.Subcategory)
	if len(item.ImagePaths) == 0 && item.ImagePath != "" {
		item.ImagePaths = []string{item.ImagePath}
	}
	if len(item.ImagePaths) > 5 {
		return model.Product{}, model.ErrInvalid
	}
	for index, imagePath := range item.ImagePaths {
		imagePath = strings.TrimSpace(imagePath)
		parsedURL, err := url.ParseRequestURI(imagePath)
		if err != nil || (parsedURL.Scheme != "https" && parsedURL.Scheme != "http") ||
			parsedURL.Host == "" || parsedURL.User != nil || utf8.RuneCountInString(imagePath) > 2048 {
			return model.Product{}, model.ErrInvalid
		}
		item.ImagePaths[index] = imagePath
	}
	if len(item.ImagePaths) > 0 {
		item.ImagePath = item.ImagePaths[0]
	}
	if item.Title == "" || utf8.RuneCountInString(item.Title) > 255 ||
		item.Description == "" || utf8.RuneCountInString(item.Description) > 2000 ||
		item.Category == "" || utf8.RuneCountInString(item.Category) > 100 ||
		utf8.RuneCountInString(item.Subcategory) > 100 ||
		(item.SoldStatus != "" && !item.SoldStatus.Validate()) ||
		utf8.RuneCountInString(item.Quality) > 30 || item.Price <= 0 ||
		(item.LengthMM != nil && *item.LengthMM <= 0) ||
		(item.WidthMM != nil && *item.WidthMM <= 0) {
		return model.Product{}, model.ErrInvalid
	}
	item.ID = ulid.Make().String()
	item.SoldStatus = model.ItemStatusAvailable
	item.CreatedAt = time.Now().UTC()
	if err := s.repository.CreateDAO(ctx, item); err != nil {
		return model.Product{}, fmt.Errorf("create product: %w", err)
	}
	return item, nil
}
