package asset

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type UploadTokenRequest struct {
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	FileSize    int64  `json:"file_size"`
	AssetType   string `json:"asset_type"`
}

type UploadTokenResult struct {
	Provider     string            `json:"provider"`
	UploadURL    string            `json:"upload_url"`
	UploadMethod string            `json:"upload_method"`
	FileKey      string            `json:"file_key"`
	ExpiresAt    string            `json:"expires_at"`
	Fields       map[string]string `json:"fields"`
}

type RegisterAssetRequest struct {
	FileKey   string `json:"file_key"`
	FileName  string `json:"file_name"`
	AssetType string `json:"asset_type"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	FileSize  int64  `json:"file_size"`
}

type Asset struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	FileKey   string    `json:"file_key"`
	FileName  string    `json:"file_name"`
	AssetType string    `json:"asset_type"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	FileSize  int64     `json:"file_size"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	assetMu     sync.Mutex
	assetAutoID int64 = 1
	assets            = make(map[int64]Asset)
)

func CreateUploadToken(req UploadTokenRequest) (UploadTokenResult, error) {
	return CreateUploadTokenForUser(1, req)
}

func CreateUploadTokenForUser(userID int64, req UploadTokenRequest) (UploadTokenResult, error) {
	fileName := strings.TrimSpace(req.FileName)
	assetType := strings.TrimSpace(req.AssetType)
	if fileName == "" {
		return UploadTokenResult{}, fmt.Errorf("file_name is required")
	}
	if assetType == "" {
		return UploadTokenResult{}, fmt.Errorf("asset_type is required")
	}
	if req.FileSize <= 0 {
		return UploadTokenResult{}, fmt.Errorf("file_size is required")
	}
	if userID <= 0 {
		userID = 1
	}

	ext := filepath.Ext(fileName)
	baseName := strings.TrimSuffix(fileName, ext)
	if ext == "" {
		ext = ".jpg"
	}

	fileKey := fmt.Sprintf("uploads/u%d/%s/%d-%s%s", userID, assetType, time.Now().UnixNano(), sanitizeFileName(baseName), ext)
	expiresAt := time.Now().Add(10 * time.Minute)
	return UploadTokenResult{
		Provider:     "mock-r2",
		UploadURL:    "https://example-object-storage.local/upload",
		UploadMethod: "PUT",
		FileKey:      fileKey,
		ExpiresAt:    expiresAt.Format(time.RFC3339),
		Fields: map[string]string{
			"contentType":      req.ContentType,
			"x-mock-signature": fmt.Sprintf("sign-%d", expiresAt.Unix()),
		},
	}, nil
}

func RegisterAsset(req RegisterAssetRequest) (Asset, error) {
	return RegisterAssetForUser(1, req)
}

func RegisterAssetForUser(userID int64, req RegisterAssetRequest) (Asset, error) {
	if strings.TrimSpace(req.FileKey) == "" {
		return Asset{}, fmt.Errorf("file_key is required")
	}
	if strings.TrimSpace(req.FileName) == "" {
		return Asset{}, fmt.Errorf("file_name is required")
	}
	if strings.TrimSpace(req.AssetType) == "" {
		return Asset{}, fmt.Errorf("asset_type is required")
	}
	if userID <= 0 {
		userID = 1
	}

	assetMu.Lock()
	defer assetMu.Unlock()

	item := Asset{
		ID:        assetAutoID,
		UserID:    userID,
		FileKey:   req.FileKey,
		FileName:  req.FileName,
		AssetType: req.AssetType,
		Width:     req.Width,
		Height:    req.Height,
		FileSize:  req.FileSize,
		Status:    "available",
		CreatedAt: time.Now(),
	}
	assets[item.ID] = item
	assetAutoID++
	return item, nil
}

func List(assetType string) []Asset {
	return ListByUser(0, assetType)
}

func ListByUser(userID int64, assetType string) []Asset {
	assetMu.Lock()
	defer assetMu.Unlock()

	items := make([]Asset, 0, len(assets))
	for _, item := range assets {
		if userID > 0 && item.UserID != userID {
			continue
		}
		if assetType != "" && item.AssetType != assetType {
			continue
		}
		items = append(items, item)
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].ID > items[j].ID
	})

	return items
}

func OwnsAssets(userID int64, assetIDs []int64) bool {
	if userID <= 0 || len(assetIDs) == 0 {
		return false
	}

	assetMu.Lock()
	defer assetMu.Unlock()

	for _, assetID := range assetIDs {
		item, ok := assets[assetID]
		if !ok || item.UserID != userID {
			return false
		}
	}
	return true
}

func sanitizeFileName(fileName string) string {
	fileName = strings.ToLower(strings.TrimSpace(fileName))
	fileName = strings.ReplaceAll(fileName, " ", "-")
	fileName = strings.ReplaceAll(fileName, "_", "-")
	if fileName == "" {
		return "asset"
	}
	return fileName
}
