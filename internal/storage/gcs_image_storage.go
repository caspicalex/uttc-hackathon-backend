package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"uttc/hackathon/internal/model"
)

type GCSImageStorage struct {
	bucket string
}

func NewGCSImageStorage() *GCSImageStorage {
	return &GCSImageStorage{bucket: strings.TrimSpace(os.Getenv("GCS_BUCKET"))}
}

func (s *GCSImageStorage) Upload(ctx context.Context, data []byte, contentType string) (string, error) {
	if s.bucket == "" {
		return "", model.ErrUnavailable
	}

	extension, ok := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}[contentType]
	if !ok {
		return "", model.ErrInvalid
	}

	tokenSource, err := google.DefaultTokenSource(ctx, "https://www.googleapis.com/auth/devstorage.read_write")
	if err != nil {
		return "", fmt.Errorf("load Google Cloud credentials for image upload: %w", err)
	}

	objectName := "items/" + ulid.Make().String() + extension
	endpoint := "https://storage.googleapis.com/upload/storage/v1/b/" + url.PathEscape(s.bucket) + "/o"
	query := url.Values{"uploadType": []string{"media"}, "name": []string{objectName}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"?"+query.Encode(), bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("create Google Cloud Storage upload request: %w", err)
	}
	request.Header.Set("Content-Type", contentType)

	client := oauth2.NewClient(ctx, tokenSource)
	client.Timeout = 30 * time.Second
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("upload image to Google Cloud Storage: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		body, readErr := io.ReadAll(io.LimitReader(response.Body, 4096))
		if readErr != nil {
			return "", fmt.Errorf("read Google Cloud Storage error response: %w", readErr)
		}
		return "", fmt.Errorf("Google Cloud Storage returned status %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
	}

	publicURL := url.URL{
		Scheme: "https",
		Host:   "storage.googleapis.com",
		Path:   "/" + s.bucket + "/" + objectName,
	}
	return publicURL.String(), nil
}
