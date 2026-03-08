package asset

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"nuoying-ai/backend/internal/persistence"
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
	FileURL   string `json:"file_url,omitempty"`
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
	FileURL   string    `json:"file_url,omitempty"`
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
	items, err := RegisterAssetsForUser(userID, []RegisterAssetRequest{req})
	if err != nil {
		return Asset{}, err
	}
	if len(items) == 0 {
		return Asset{}, fmt.Errorf("asset registration failed")
	}
	return items[0], nil
}

func RegisterAssetsForUser(userID int64, requests []RegisterAssetRequest) ([]Asset, error) {
	if len(requests) == 0 {
		return []Asset{}, nil
	}
	for _, req := range requests {
		if strings.TrimSpace(req.FileKey) == "" {
			return nil, fmt.Errorf("file_key is required")
		}
		if strings.TrimSpace(req.FileName) == "" {
			return nil, fmt.Errorf("file_name is required")
		}
		if strings.TrimSpace(req.AssetType) == "" {
			return nil, fmt.Errorf("asset_type is required")
		}
	}
	if userID <= 0 {
		userID = 1
	}
	if persistence.Enabled() {
		return registerAssetsForUserInDB(userID, requests)
	}

	assetMu.Lock()
	defer assetMu.Unlock()
	items := make([]Asset, 0, len(requests))
	now := time.Now()
	for _, req := range requests {
		item := Asset{
			ID:        assetAutoID,
			UserID:    userID,
			FileKey:   strings.TrimSpace(req.FileKey),
			FileName:  strings.TrimSpace(req.FileName),
			FileURL:   normalizeFileURL(req.FileURL, req.FileKey),
			AssetType: strings.TrimSpace(req.AssetType),
			Width:     req.Width,
			Height:    req.Height,
			FileSize:  req.FileSize,
			Status:    "available",
			CreatedAt: now,
		}
		assets[item.ID] = item
		assetAutoID++
		items = append(items, item)
	}
	return items, nil
}

func List(assetType string) []Asset {
	return ListByUser(0, assetType)
}

func Get(id int64) (Asset, bool) {
	if id <= 0 {
		return Asset{}, false
	}
	if persistence.Enabled() {
		return getFromDB(id)
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	item, ok := assets[id]
	return item, ok
}

func ListByUser(userID int64, assetType string) []Asset {
	if persistence.Enabled() {
		return listByUserFromDB(userID, assetType)
	}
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
	if persistence.Enabled() {
		return ownsAssetsInDB(userID, assetIDs)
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

func normalizeFileURL(fileURL, fileKey string) string {
	if value := strings.TrimSpace(fileURL); value != "" {
		return value
	}
	return strings.TrimSpace(fileKey)
}
