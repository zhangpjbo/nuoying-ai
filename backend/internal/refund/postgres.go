package refund

import (
	"context"
	"fmt"
	"strings"
	"time"

	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/persistence"
)

func createInDB(req CreateRequest) (Item, error) {
	orderItem, ok := order.Get(req.OrderNo)
	if !ok {
		return Item{}, fmt.Errorf("order not found")
	}
	if existing, ok := findActiveRefundByOrderNo(orderItem.OrderNo); ok {
		return existing, nil
	}
	amount := req.AmountMinor
	if amount <= 0 {
		amount = orderItem.AmountMinor
	}
	paymentNo := latestPaymentNo(orderItem.OrderNo)
	paymentID := paymentIDByNo(paymentNo)
	now := time.Now()
	item := Item{
		RefundNo:    fmt.Sprintf("RFD%v", now.UnixNano()),
		UserID:      orderItem.UserID,
		OrderNo:     orderItem.OrderNo,
		PaymentNo:   paymentNo,
		Currency:    orderItem.Currency,
		AmountMinor: amount,
		Reason:      req.Reason,
		Status:      "requested",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	database := persistence.DB()
	if database == nil {
		return Item{}, fmt.Errorf("database unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := database.ExecContext(ctx, `
		INSERT INTO refund_requests (refund_no, order_id, payment_id, user_id, currency, amount, status, reason, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, item.RefundNo, orderItem.ID, nullInt64(paymentID), item.UserID, item.Currency, persistence.MinorToDecimalString(item.AmountMinor), item.Status, item.Reason, item.CreatedAt, item.UpdatedAt)
	if err != nil {
		return Item{}, err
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
		SELECT r.refund_no, o.order_no, r.user_id, COALESCE(p.payment_no, ''), r.currency, r.amount::text, r.reason, r.status, r.created_at, r.updated_at
		FROM refund_requests r
		JOIN orders o ON o.id = r.order_id
		LEFT JOIN payments p ON p.id = r.payment_id`
	args := []any{}
	if userID > 0 {
		query += ` WHERE r.user_id = $1`
		args = append(args, userID)
	}
	query += ` ORDER BY r.updated_at DESC, r.id DESC`
	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	items := make([]Item, 0)
	for rows.Next() {
		var item Item
		var amountText string
		if err := rows.Scan(&item.RefundNo, &item.OrderNo, &item.UserID, &item.PaymentNo, &item.Currency, &amountText, &item.Reason, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			continue
		}
		item.AmountMinor = persistence.DecimalTextToMinor(amountText)
		items = append(items, item)
	}
	return items
}

func findActiveRefundByOrderNo(orderNo string) (Item, bool) {
	database := persistence.DB()
	if database == nil {
		return Item{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	row := database.QueryRowContext(ctx, `
		SELECT r.refund_no, o.order_no, r.user_id, COALESCE(p.payment_no, ''), r.currency, r.amount::text, r.reason, r.status, r.created_at, r.updated_at
		FROM refund_requests r
		JOIN orders o ON o.id = r.order_id
		LEFT JOIN payments p ON p.id = r.payment_id
		WHERE o.order_no = $1 AND r.status <> 'rejected'
		ORDER BY r.updated_at DESC, r.id DESC LIMIT 1
	`, strings.TrimSpace(orderNo))
	var item Item
	var amountText string
	if err := row.Scan(&item.RefundNo, &item.OrderNo, &item.UserID, &item.PaymentNo, &item.Currency, &amountText, &item.Reason, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return Item{}, false
	}
	item.AmountMinor = persistence.DecimalTextToMinor(amountText)
	return item, true
}

func paymentIDByNo(paymentNo string) int64 {
	if strings.TrimSpace(paymentNo) == "" {
		return 0
	}
	database := persistence.DB()
	if database == nil {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var paymentID int64
	if err := database.QueryRowContext(ctx, `SELECT id FROM payments WHERE payment_no = $1`, strings.TrimSpace(paymentNo)).Scan(&paymentID); err != nil {
		return 0
	}
	return paymentID
}

func nullInt64(value int64) any {
	if value <= 0 {
		return nil
	}
	return value
}
