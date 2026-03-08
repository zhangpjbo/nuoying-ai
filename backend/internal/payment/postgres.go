package payment

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/persistence"
)

func createCheckoutInDB(req CheckoutRequest) (Session, error) {
	orderItem, ok := order.Get(req.OrderNo)
	if !ok {
		return Session{}, fmt.Errorf("order not found")
	}
	method, ok := findMethod(req.MethodCode, req.Country, req.Currency, orderItem.BillingMode)
	if !ok {
		return Session{}, fmt.Errorf("payment method is not available for current country or currency")
	}
	provider, ok := findProvider(method.Provider)
	if !ok {
		return Session{}, fmt.Errorf("payment provider is not registered")
	}

	checkoutKey := buildCheckoutKey(req)
	if existing, ok := findReusableSessionByKey(checkoutKey); ok {
		return existing, nil
	}

	session, err := provider.CreateCheckout(orderItem, method, req)
	if err != nil {
		return Session{}, err
	}
	session.UserID = orderItem.UserID
	session.IdempotencyKey = checkoutKey
	session.AttemptNo = nextAttemptNoInDB(orderItem.OrderNo)
	if session.UpdatedAt.IsZero() {
		session.UpdatedAt = session.CreatedAt
	}
	if err := insertPaymentSession(orderItem, session); err != nil {
		if existing, ok := findReusableSessionByKey(checkoutKey); ok {
			return existing, nil
		}
		return Session{}, err
	}
	return session, nil
}

func handleWebhookInDB(providerName string, req WebhookRequest) (Session, order.Item, error) {
	provider, ok := findProvider(providerName)
	if !ok {
		return Session{}, order.Item{}, fmt.Errorf("payment provider is not registered")
	}
	session, ok := getSessionFromDB(req.PaymentNo)
	if !ok {
		return Session{}, order.Item{}, fmt.Errorf("payment not found")
	}
	updated, err := provider.HandleWebhook(session, req)
	if err != nil {
		return Session{}, order.Item{}, err
	}
	updated.IdempotencyKey = session.IdempotencyKey
	updated.AttemptNo = session.AttemptNo
	updated.UpdatedAt = time.Now()
	if !canTransitionPaymentStatus(session.Status, updated.Status) {
		orderItem, _ := order.Get(session.OrderNo)
		return session, orderItem, nil
	}

	var orderItem order.Item
	switch normalizePaymentStatus(updated.Status) {
	case "paid":
		orderItem, err = order.MarkPaid(updated.OrderNo)
	case "failed":
		orderItem, err = order.UpdateStatus(updated.OrderNo, order.StatusPaymentFailed)
	case "canceled":
		orderItem, err = order.UpdateStatus(updated.OrderNo, order.StatusPaymentCanceled)
	case "expired":
		orderItem, err = order.UpdateStatus(updated.OrderNo, order.StatusPaymentExpired)
	default:
		orderItem, _ = order.Get(updated.OrderNo)
	}
	if err != nil {
		return Session{}, order.Item{}, err
	}
	if err := updatePaymentSession(updated, req); err != nil {
		return Session{}, order.Item{}, err
	}
	refreshed, ok := getSessionFromDB(updated.PaymentNo)
	if !ok {
		return updated, orderItem, nil
	}
	return refreshed, orderItem, nil
}

func getSessionFromDB(paymentNo string) (Session, bool) {
	database := persistence.DB()
	if database == nil {
		return Session{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	row := database.QueryRowContext(ctx, `
		SELECT payment_no, user_id, order_id, channel, method_code, provider_mode, currency, status,
		       checkout_url, client_token, channel_trade_no, last_event, failure_reason,
		       idempotency_key, attempt_no, expires_at, created_at, updated_at, confirmed_at
		FROM payments WHERE payment_no = $1
	`, strings.TrimSpace(paymentNo))
	session, orderID, err := scanPaymentRow(row.Scan)
	if err != nil {
		return Session{}, false
	}
	session.OrderNo = orderNoByID(orderID)
	return session, true
}

func listSessionsFromDB(userID int64) []Session {
	database := persistence.DB()
	if database == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	query := `
		SELECT payment_no, user_id, order_id, channel, method_code, provider_mode, currency, status,
		       checkout_url, client_token, channel_trade_no, last_event, failure_reason,
		       idempotency_key, attempt_no, expires_at, created_at, updated_at, confirmed_at
		FROM payments`
	args := []any{}
	if userID > 0 {
		query += ` WHERE user_id = $1`
		args = append(args, userID)
	}
	query += ` ORDER BY created_at DESC, id DESC`
	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	items := make([]Session, 0)
	orderNos := loadOrderNoIndex()
	for rows.Next() {
		session, orderID, err := scanPaymentRow(rows.Scan)
		if err != nil {
			continue
		}
		session.OrderNo = orderNos[orderID]
		items = append(items, session)
	}
	return items
}

func findReusableSessionByKey(idempotencyKey string) (Session, bool) {
	if strings.TrimSpace(idempotencyKey) == "" {
		return Session{}, false
	}
	database := persistence.DB()
	if database == nil {
		return Session{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	row := database.QueryRowContext(ctx, `
		SELECT payment_no, user_id, order_id, channel, method_code, provider_mode, currency, status,
		       checkout_url, client_token, channel_trade_no, last_event, failure_reason,
		       idempotency_key, attempt_no, expires_at, created_at, updated_at, confirmed_at
		FROM payments WHERE idempotency_key = $1
		ORDER BY created_at DESC, id DESC LIMIT 1
	`, idempotencyKey)
	session, orderID, err := scanPaymentRow(row.Scan)
	if err != nil {
		return Session{}, false
	}
	session.OrderNo = orderNoByID(orderID)
	if !canReuseCheckout(session) {
		return Session{}, false
	}
	return session, true
}

func nextAttemptNoInDB(orderNo string) int {
	orderItem, ok := order.Get(orderNo)
	if !ok {
		return 1
	}
	database := persistence.DB()
	if database == nil {
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var attempt sql.NullInt64
	err := database.QueryRowContext(ctx, `SELECT COALESCE(MAX(attempt_no), 0) FROM payments WHERE order_id = $1`, orderItem.ID).Scan(&attempt)
	if err != nil || !attempt.Valid {
		return 1
	}
	return int(attempt.Int64) + 1
}

func insertPaymentSession(orderItem order.Item, session Session) error {
	database := persistence.DB()
	if database == nil {
		return fmt.Errorf("database unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := database.ExecContext(ctx, `
		INSERT INTO payments (
			payment_no, order_id, user_id, channel, channel_trade_no, amount, currency, status,
			callback_payload, paid_at, created_at, updated_at,
			method_code, provider_mode, checkout_url, client_token, last_event,
			failure_reason, idempotency_key, attempt_no, expires_at, confirmed_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9::jsonb, $10, $11, $12,
			$13, $14, $15, $16, $17,
			$18, $19, $20, $21, $22
		)
	`,
		session.PaymentNo,
		orderItem.ID,
		session.UserID,
		session.Provider,
		session.TransactionID,
		persistence.MinorToDecimalString(orderItem.AmountMinor),
		session.Currency,
		normalizePaymentStatus(session.Status),
		persistence.EncodeJSON(map[string]any{}),
		nullableTime(session.ConfirmedAt),
		session.CreatedAt,
		session.UpdatedAt,
		session.MethodCode,
		session.ProviderMode,
		session.CheckoutURL,
		session.ClientToken,
		session.LastEvent,
		session.FailureReason,
		session.IdempotencyKey,
		session.AttemptNo,
		nullableTime(session.ExpiresAt),
		nullableTime(session.ConfirmedAt),
	)
	return err
}

func updatePaymentSession(session Session, req WebhookRequest) error {
	database := persistence.DB()
	if database == nil {
		return fmt.Errorf("database unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := database.ExecContext(ctx, `
		UPDATE payments
		SET channel_trade_no = $2,
		    status = $3,
		    callback_payload = $4::jsonb,
		    paid_at = CASE WHEN $3 = 'paid' THEN COALESCE(paid_at, NOW()) ELSE paid_at END,
		    updated_at = $5,
		    last_event = $6,
		    failure_reason = $7,
		    confirmed_at = CASE WHEN $3 = 'paid' THEN COALESCE(confirmed_at, NOW()) ELSE confirmed_at END
		WHERE payment_no = $1
	`, session.PaymentNo, session.TransactionID, normalizePaymentStatus(session.Status), persistence.EncodeJSON(req), session.UpdatedAt, session.LastEvent, session.FailureReason)
	return err
}

func scanPaymentRow(scan func(dest ...any) error) (Session, int64, error) {
	var (
		session      Session
		orderID      int64
		status       string
		expiresAt    sql.NullTime
		updatedAt    sql.NullTime
		confirmedAt  sql.NullTime
	)
	if err := scan(
		&session.PaymentNo,
		&session.UserID,
		&orderID,
		&session.Provider,
		&session.MethodCode,
		&session.ProviderMode,
		&session.Currency,
		&status,
		&session.CheckoutURL,
		&session.ClientToken,
		&session.TransactionID,
		&session.LastEvent,
		&session.FailureReason,
		&session.IdempotencyKey,
		&session.AttemptNo,
		&expiresAt,
		&session.CreatedAt,
		&updatedAt,
		&confirmedAt,
	); err != nil {
		return Session{}, 0, err
	}
	session.Status = normalizePaymentStatus(status)
	if expiresAt.Valid {
		session.ExpiresAt = expiresAt.Time
	}
	if updatedAt.Valid {
		session.UpdatedAt = updatedAt.Time
	}
	if confirmedAt.Valid {
		session.ConfirmedAt = confirmedAt.Time
	}
	return session, orderID, nil
}

func loadOrderNoIndex() map[int64]string {
	items := order.List()
	result := make(map[int64]string, len(items))
	for _, item := range items {
		result[item.ID] = item.OrderNo
	}
	return result
}

func orderNoByID(orderID int64) string {
	if orderID <= 0 {
		return ""
	}
	items := order.List()
	for _, item := range items {
		if item.ID == orderID {
			return item.OrderNo
		}
	}
	return ""
}

func nullableTime(value time.Time) sql.NullTime {
	if value.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value, Valid: true}
}
