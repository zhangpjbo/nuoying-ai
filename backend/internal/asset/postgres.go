package asset

import (
	"context"
	"fmt"
	"strings"
	"time"

	"nuoying-ai/backend/internal/persistence"
)

func registerAssetForUserInDB(userID int64, req RegisterAssetRequest) (Asset, error) {
	items, err := registerAssetsForUserInDB(userID, []RegisterAssetRequest{req})
	if err != nil {
		return Asset{}, err
	}
	if len(items) == 0 {
		return Asset{}, fmt.Errorf("asset registration failed")
	}
	return items[0], nil
}

func registerAssetsForUserInDB(userID int64, requests []RegisterAssetRequest) ([]Asset, error) {
	database := persistence.DB()
	if database == nil {
		return nil, fmt.Errorf("database unavailable")
	}
	if err := persistence.EnsureUser(userID); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now()
	items := make([]Asset, 0, len(requests))
	for _, req := range requests {
		row := tx.QueryRowContext(ctx, `
			INSERT INTO assets (user_id, asset_type, file_key, file_url, file_size, width, height, status, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 'available', $8, $9)
			RETURNING id
		`, userID, strings.TrimSpace(req.AssetType), strings.TrimSpace(req.FileKey), normalizeFileURL(req.FileURL, req.FileKey), req.FileSize, req.Width, req.Height, now, now)
		item := Asset{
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
		if err := row.Scan(&item.ID); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return items, nil
}

func listByUserFromDB(userID int64, assetType string) []Asset {
	database := persistence.DB()
	if database == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	query := `SELECT id, user_id, asset_type, file_key, file_url, file_size, width, height, status, created_at FROM assets WHERE 1=1`
	args := []any{}
	argIndex := 1
	if userID > 0 {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, userID)
		argIndex++
	}
	if strings.TrimSpace(assetType) != "" {
		query += fmt.Sprintf(" AND asset_type = $%d", argIndex)
		args = append(args, strings.TrimSpace(assetType))
		argIndex++
	}
	query += ` ORDER BY id DESC`
	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	items := make([]Asset, 0)
	for rows.Next() {
		var item Asset
		if err := rows.Scan(&item.ID, &item.UserID, &item.AssetType, &item.FileKey, &item.FileURL, &item.FileSize, &item.Width, &item.Height, &item.Status, &item.CreatedAt); err != nil {
			continue
		}
		item.FileName = fileNameFromKey(item.FileKey)
		items = append(items, item)
	}
	return items
}

func getFromDB(id int64) (Asset, bool) {
	database := persistence.DB()
	if database == nil || id <= 0 {
		return Asset{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	row := database.QueryRowContext(ctx, `
		SELECT id, user_id, asset_type, file_key, file_url, file_size, width, height, status, created_at
		FROM assets
		WHERE id = $1
	`, id)
	var item Asset
	if err := row.Scan(&item.ID, &item.UserID, &item.AssetType, &item.FileKey, &item.FileURL, &item.FileSize, &item.Width, &item.Height, &item.Status, &item.CreatedAt); err != nil {
		return Asset{}, false
	}
	item.FileName = fileNameFromKey(item.FileKey)
	return item, true
}

func ownsAssetsInDB(userID int64, assetIDs []int64) bool {
	if userID <= 0 || len(assetIDs) == 0 {
		return false
	}
	database := persistence.DB()
	if database == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, assetID := range assetIDs {
		var count int
		if err := database.QueryRowContext(ctx, `SELECT COUNT(1) FROM assets WHERE id = $1 AND user_id = $2`, assetID, userID).Scan(&count); err != nil || count == 0 {
			return false
		}
	}
	return true
}

func fileNameFromKey(fileKey string) string {
	parts := strings.Split(strings.TrimSpace(fileKey), "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}
