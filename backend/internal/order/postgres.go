package order

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"nuoying-ai/backend/internal/persistence"
)

type bizSnapshot struct {
	BillingMode     string `json:"billing_mode"`
	PlanID          string `json:"plan_id"`
	PlanName        string `json:"plan_name"`
	TemplateCode    string `json:"template_code"`
	TemplateName    string `json:"template_name"`
	ResultCode      string `json:"result_code"`
	SelectedResultAssetID int64 `json:"selected_result_asset_id,omitempty"`
	ResultName      string `json:"result_name"`
	PrintOptionID   string `json:"print_option_id"`
	PrintOptionName string `json:"print_option_name"`
	PaymentMethod   string `json:"payment_method"`
	Country         string `json:"country"`
	AmountMinor     int64  `json:"amount_minor"`
	Subject         string `json:"subject"`
	RawAmount       string `json:"raw_amount"`
	Source          string `json:"source"`
}

func createForUserInDB(userID int64, req CreateRequest) (Item, error) {
	database := persistence.DB()
	if database == nil {
		return Item{}, fmt.Errorf("database unavailable")
	}
	if err := persistence.EnsureUser(userID); err != nil {
		return Item{}, err
	}

	now := time.Now()
	item := Item{
		UserID:          userID,
		OrderNo:         fmt.Sprintf("ORD%v", now.UnixNano()),
		OrderType:       req.OrderType,
		BillingMode:     strings.TrimSpace(req.BillingMode),
		PlanID:          strings.TrimSpace(req.PlanID),
		PlanName:        strings.TrimSpace(req.PlanName),
		TemplateCode:    strings.TrimSpace(req.TemplateCode),
		TemplateName:    strings.TrimSpace(req.TemplateName),
		ResultCode:      strings.TrimSpace(req.ResultCode),
		SelectedResultAssetID: req.SelectedResultAssetID,
		ResultName:      strings.TrimSpace(req.ResultName),
		PrintOptionID:   strings.TrimSpace(req.PrintOptionID),
		PrintOptionName: strings.TrimSpace(req.PrintOptionName),
		PaymentMethod:   strings.TrimSpace(req.PaymentMethod),
		Country:         strings.ToUpper(strings.TrimSpace(req.Country)),
		Currency:        strings.ToUpper(strings.TrimSpace(req.Currency)),
		AmountMinor:     req.AmountMinor,
		Status:          StatusPendingPayment,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	snapshot := bizSnapshot{
		BillingMode:     item.BillingMode,
		PlanID:          item.PlanID,
		PlanName:        item.PlanName,
		TemplateCode:    item.TemplateCode,
		TemplateName:    item.TemplateName,
		ResultCode:      item.ResultCode,
		SelectedResultAssetID: item.SelectedResultAssetID,
		ResultName:      item.ResultName,
		PrintOptionID:   item.PrintOptionID,
		PrintOptionName: item.PrintOptionName,
		PaymentMethod:   item.PaymentMethod,
		Country:         item.Country,
		AmountMinor:     item.AmountMinor,
		Subject:         buildSubject(item),
		RawAmount:       persistence.MinorToDecimalString(item.AmountMinor),
		Source:          "api",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	row := database.QueryRowContext(ctx, `
		INSERT INTO orders (order_no, user_id, order_type, subject, amount, currency, status, biz_snapshot, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9, $10)
		RETURNING id
	`, item.OrderNo, item.UserID, item.OrderType, buildSubject(item), persistence.MinorToDecimalString(item.AmountMinor), item.Currency, mapOrderStatusToDB(item.Status), persistence.EncodeJSON(snapshot), item.CreatedAt, item.UpdatedAt)
	if err := row.Scan(&item.ID); err != nil {
		return Item{}, err
	}
	return item, nil
}

func getFromDB(orderNo string) (Item, bool) {
	database := persistence.DB()
	if database == nil {
		return Item{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	row := database.QueryRowContext(ctx, `
		SELECT id, order_no, user_id, order_type, currency, status, biz_snapshot, created_at, updated_at
		FROM orders WHERE order_no = $1
	`, strings.TrimSpace(orderNo))
	item, err := scanOrderRow(row.Scan)
	if err != nil {
		return Item{}, false
	}
	return item, true
}

func updateStatusInDB(orderNo, status string) (Item, error) {
	database := persistence.DB()
	if database == nil {
		return Item{}, fmt.Errorf("database unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := database.ExecContext(ctx, `
		UPDATE orders
		SET status = $2,
		    paid_at = CASE WHEN $2 = 'paid' THEN COALESCE(paid_at, NOW()) ELSE paid_at END,
		    closed_at = CASE WHEN $2 IN ('payment_failed','payment_canceled','payment_expired') THEN NOW() ELSE closed_at END,
		    updated_at = NOW()
		WHERE order_no = $1
	`, strings.TrimSpace(orderNo), mapOrderStatusToDB(status))
	if err != nil {
		return Item{}, err
	}
	item, ok := getFromDB(orderNo)
	if !ok {
		return Item{}, fmt.Errorf("order not found")
	}
	return item, nil
}

func listFromDB(userID int64) []Item {
	database := persistence.DB()
	if database == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT id, order_no, user_id, order_type, currency, status, biz_snapshot, created_at, updated_at
		FROM orders
	`
	args := []any{}
	if userID > 0 {
		query += ` WHERE user_id = $1`
		args = append(args, userID)
	}
	query += ` ORDER BY updated_at DESC, id DESC`

	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	items := make([]Item, 0)
	for rows.Next() {
		item, err := scanOrderRow(rows.Scan)
		if err != nil {
			continue
		}
		items = append(items, item)
	}
	return items
}

func scanOrderRow(scan func(dest ...any) error) (Item, error) {
	var (
		item        Item
		status      string
		bizRaw      string
		createdAt   time.Time
		updatedAt   time.Time
		snapshot    bizSnapshot
	)
	if err := scan(&item.ID, &item.OrderNo, &item.UserID, &item.OrderType, &item.Currency, &status, &bizRaw, &createdAt, &updatedAt); err != nil {
		return Item{}, err
	}
	_ = persistence.DecodeJSON(bizRaw, &snapshot)
	item.BillingMode = snapshot.BillingMode
	item.PlanID = snapshot.PlanID
	item.PlanName = snapshot.PlanName
	item.TemplateCode = snapshot.TemplateCode
	item.TemplateName = snapshot.TemplateName
	item.ResultCode = snapshot.ResultCode
	item.SelectedResultAssetID = snapshot.SelectedResultAssetID
	item.ResultName = snapshot.ResultName
	item.PrintOptionID = snapshot.PrintOptionID
	item.PrintOptionName = snapshot.PrintOptionName
	item.PaymentMethod = snapshot.PaymentMethod
	item.Country = snapshot.Country
	item.AmountMinor = snapshot.AmountMinor
	if item.AmountMinor <= 0 {
		item.AmountMinor = persistence.DecimalTextToMinor(snapshot.RawAmount)
	}
	item.Status = mapOrderStatusFromDB(status)
	item.CreatedAt = createdAt
	item.UpdatedAt = updatedAt
	return item, nil
}

func buildSubject(item Item) string {
	parts := []string{}
	if item.PlanName != "" {
		parts = append(parts, item.PlanName)
	}
	if item.TemplateName != "" {
		parts = append(parts, item.TemplateName)
	}
	if len(parts) == 0 {
		return "Nuoying AI order"
	}
	return strings.Join(parts, " / ")
}

func mapOrderStatusToDB(status string) string {
	status = strings.TrimSpace(status)
	if status == "" {
		return StatusPendingPayment
	}
	return status
}

func mapOrderStatusFromDB(status string) string {
	return strings.TrimSpace(status)
}

func nullableTime(value time.Time) sql.NullTime {
	if value.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value, Valid: true}
}
