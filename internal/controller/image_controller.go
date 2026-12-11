package controller

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strings"

	"uttc/hackathon/internal/model"
)

const (
	maxUploadedImages  = 5
	maxImageBytes      = 5 << 20
	maxImageTotalBytes = 15 << 20
	maxImageUploadBody = maxImageTotalBytes + 1<<20
)

type imageStorage interface {
	Upload(httpContext context.Context, data []byte, contentType string) (string, error)
}

type readableImageStorage interface {
	Get(ctx context.Context, id string) ([]byte, string, error)
}

type ImageHandler struct {
	storage imageStorage
}

func NewImageHandler(imageStorage imageStorage) *ImageHandler {
	return &ImageHandler{storage: imageStorage}
}

func requestOrigin(r *http.Request) string {
	scheme := "http"
	if proto := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); proto != "" {
		scheme = strings.Split(proto, ",")[0]
	} else if r.TLS != nil {
		scheme = "https"
	}
	if r.Host == "" {
		return ""
	}
	return scheme + "://" + r.Host
}

func (h *ImageHandler) Upload(w http.ResponseWriter, r *http.Request) {
	uploads, ok := readImageUploads(w, r, false)
	if !ok {
		return
	}

	origin := requestOrigin(r)
	paths := make([]string, 0, len(uploads))
	for _, image := range uploads {
		path, err := h.storage.Upload(r.Context(), image.data, image.contentType)
		if err != nil {
			if errors.Is(err, model.ErrInvalid) || errors.Is(err, model.ErrUnavailable) {
				writeServiceError(w, err)
				return
			}
			writeServiceError(w, fmt.Errorf("%w: %v", model.ErrUpstream, err))
			return
		}
		if strings.HasPrefix(path, "/") && origin != "" {
			path = origin + path
		}
		paths = append(paths, path)
	}
	writeJSON(w, http.StatusCreated, map[string][]string{"imagePaths": paths})
}

func (h *ImageHandler) Get(w http.ResponseWriter, r *http.Request) {
	reader, ok := h.storage.(readableImageStorage)
	if !ok {
		writeServiceError(w, model.ErrNotFound)
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeServiceError(w, model.ErrNotFound)
		return
	}
	data, contentType, err := reader.Get(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func readImageUploads(w http.ResponseWriter, r *http.Request, allowEmpty bool) ([]uploadedImage, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImageUploadBody)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		if r.MultipartForm != nil {
			cleanupMultipartForm(r.MultipartForm)
		}
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeServiceError(w, model.ErrPayloadTooLarge)
		} else {
			writeError(w, http.StatusBadRequest, "画像アップロードの形式が正しくありません")
		}
		return nil, false
	}
	if r.MultipartForm != nil {
		defer cleanupMultipartForm(r.MultipartForm)
	}

	var headers []*multipart.FileHeader
	if r.MultipartForm != nil {
		headers = r.MultipartForm.File["images"]
	}
	if (!allowEmpty && len(headers) == 0) || len(headers) > maxUploadedImages {
		writeError(w, http.StatusBadRequest, "画像は1〜5枚選択してください")
		return nil, false
	}

	uploads := make([]uploadedImage, 0, len(headers))
	totalBytes := 0
	for _, header := range headers {
		file, err := header.Open()
		if err != nil {
			writeError(w, http.StatusBadRequest, "画像を読み込めませんでした")
			return nil, false
		}
		data, readErr := io.ReadAll(io.LimitReader(file, maxImageBytes+1))
		closeErr := file.Close()
		if readErr != nil {
			writeError(w, http.StatusBadRequest, "画像を読み込めませんでした")
			return nil, false
		}
		if closeErr != nil {
			writeError(w, http.StatusInternalServerError, "画像を読み込めませんでした")
			return nil, false
		}
		if len(data) > maxImageBytes {
			writeServiceError(w, model.ErrPayloadTooLarge)
			return nil, false
		}
		totalBytes += len(data)
		if totalBytes > maxImageTotalBytes {
			writeServiceError(w, model.ErrPayloadTooLarge)
			return nil, false
		}
		contentType := http.DetectContentType(data)
		switch contentType {
		case "image/jpeg", "image/png", "image/webp":
			uploads = append(uploads, uploadedImage{data: data, contentType: contentType})
		default:
			writeError(w, http.StatusBadRequest, "JPEG、PNG、WebP形式の画像を選択してください")
			return nil, false
		}
	}
	return uploads, true
}

func cleanupMultipartForm(form *multipart.Form) {
	if err := form.RemoveAll(); err != nil {
		log.Printf("remove multipart temporary files: %v", err)
	}
}

type uploadedImage struct {
	data        []byte
	contentType string
}
