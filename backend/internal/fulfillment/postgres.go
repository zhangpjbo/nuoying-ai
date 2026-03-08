package fulfillment

import (
	"context"
	"fmt"
	"strings"
	"time"

	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/persistence"
)

func ensureInDB(orderNo string) (Item, error) {
	orderItem, ok := order.Get(orderNo)
	if !ok {
		return Item{}, fmt.Errorf("order not found")
	}
	return ensureByOrderInDB(orderItem)
}

func ensureByOrderInDB(orderItem order.Item) (Item, error) {
	database := persistence.DB()
	if database == nil {
		return Item{}, fmt.Errorf("database unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	item, ok := getFromDB(orderItem.OrderNo)
	if ok {
		item.UserID = orderItem.UserID
		item.DeliveryType = deliveryTypeByOrder(orderItem)
		item.PaymentStatus = orderItem.Status
		item.Country = orderItem.Country
		item.Currency = orderItem.Currency
		item.PlanName = orderItem.PlanName
		item.TemplateName = orderItem.TemplateName
		item.ResultName = orderItem.ResultName
		item.SelectedResultAssetID = orderItem.SelectedResultAssetID
		item.PrintOptionID = orderItem.PrintOptionID
		item.PrintOptionName = orderItem.PrintOptionName
		enrichSelectedResultAsset(&item)
		item.SLAText = defaultSLA(item.DeliveryType)
		if item.Stage == StageAwaitingPayment && orderItem.Status == order.StatusPaid {
			updated, err := updateInDB(orderItem.OrderNo, UpdateRequest{Stage: defaultStage(orderItem, item.DeliveryType), TimelineNote: "支付已完成，订单进入履约流程。"})
			if err == nil {
				return updated, nil
			}
		}
		return item, nil
	}

	now := time.Now()
	deliveryType := deliveryTypeByOrder(orderItem)
	stage := defaultStage(orderItem, deliveryType)
	meta := stageCatalog(stage)
	row := database.QueryRowContext(ctx, `
		INSERT INTO fulfillments (
			fulfillment_no, order_id, user_id, delivery_type, stage,
			recipient_name, recipient_phone, region, city, address_line1, postal_code,
			carrier, tracking_no, note, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16
		)
		ON CONFLICT (order_id) DO UPDATE SET
			user_id = EXCLUDED.user_id,
			delivery_type = EXCLUDED.delivery_type,
			updated_at = EXCLUDED.updated_at
		RETURNING id
	`,
		fmt.Sprintf("FUL-%s", orderItem.OrderNo),
		orderItem.ID,
		orderItem.UserID,
		deliveryType,
		stage,
		"Demo User",
		"+86 13800000000",
		defaultRegion(orderItem.Country),
		defaultCity(orderItem.Country),
		defaultAddress(orderItem.Country),
		defaultPostalCode(orderItem.Country),
		"",
		"",
		meta.Desc,
		now,
		now,
	)
	var fulfillmentID int64
	if err := row.Scan(&fulfillmentID); err != nil {
		return Item{}, err
	}
	_, _ = database.ExecContext(ctx, `
		INSERT INTO fulfillment_events (fulfillment_id, event_type, event_note, operator_type, created_at)
		VALUES ($1, $2, $3, 'system', $4)
	`, fulfillmentID, stage, meta.Desc, now)
	item, ok = getFromDB(orderItem.OrderNo)
	if !ok {
		return Item{}, fmt.Errorf("fulfillment not found")
	}
	enrichSelectedResultAsset(&item)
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
		SELECT f.id, o.order_no, f.user_id, f.delivery_type, f.stage,
		       f.recipient_name, f.recipient_phone, f.region, f.city, f.address_line1,
		       f.postal_code, f.carrier, f.tracking_no, f.note, f.created_at, f.updated_at,
		       o.status, o.currency, o.biz_snapshot
		FROM fulfillments f
		JOIN orders o ON o.id = f.order_id
		WHERE o.order_no = $1
	`, strings.TrimSpace(orderNo))
	item, fulfillmentID, err := scanFulfillmentRow(row.Scan)
	if err != nil {
		return Item{}, false
	}
	item.History = listFulfillmentEvents(fulfillmentID)
	enrichSelectedResultAsset(&item)
	return item, true
}

func listFromDB(userID int64) []Item {
	database := persistence.DB()
	if database == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	query := `
		SELECT f.id, o.order_no, f.user_id, f.delivery_type, f.stage,
		       f.recipient_name, f.recipient_phone, f.region, f.city, f.address_line1,
		       f.postal_code, f.carrier, f.tracking_no, f.note, f.created_at, f.updated_at,
		       o.status, o.currency, o.biz_snapshot
		FROM fulfillments f
		JOIN orders o ON o.id = f.order_id`
	args := []any{}
	if userID > 0 {
		query += ` WHERE f.user_id = $1`
		args = append(args, userID)
	}
	query += ` ORDER BY f.updated_at DESC, f.id DESC`
	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	items := make([]Item, 0)
	for rows.Next() {
		item, fulfillmentID, err := scanFulfillmentRow(rows.Scan)
		if err != nil {
			continue
		}
		item.History = listFulfillmentEvents(fulfillmentID)
		enrichSelectedResultAsset(&item)
		items = append(items, item)
	}
	return items
}

func updateInDB(orderNo string, req UpdateRequest) (Item, error) {
	item, ok := getFromDB(orderNo)
	if !ok {
		return Item{}, fmt.Errorf("fulfillment not found")
	}
	next := item
	if value := strings.TrimSpace(req.RecipientName); value != "" {
		next.RecipientName = value
	}
	if value := strings.TrimSpace(req.RecipientPhone); value != "" {
		next.RecipientPhone = value
	}
	if value := strings.TrimSpace(req.Region); value != "" {
		next.Region = value
	}
	if value := strings.TrimSpace(req.City); value != "" {
		next.City = value
	}
	if value := strings.TrimSpace(req.AddressLine1); value != "" {
		next.AddressLine1 = value
	}
	if value := strings.TrimSpace(req.PostalCode); value != "" {
		next.PostalCode = value
	}
	if value := strings.TrimSpace(req.Carrier); value != "" {
		next.Carrier = value
	}
	if value := strings.TrimSpace(req.TrackingNo); value != "" {
		next.TrackingNo = value
	}
	if value := strings.TrimSpace(req.Note); value != "" {
		next.Note = value
	}
	stageChanged := false
	eventNote := strings.TrimSpace(req.TimelineNote)
	if stage := strings.TrimSpace(req.Stage); stage != "" && stage != next.Stage {
		meta := stageCatalog(stage)
		next.Stage = stage
		next.StageLabel = meta.Label
		next.StageTone = meta.Tone
		if eventNote == "" {
			eventNote = strings.TrimSpace(req.Note)
		}
		if eventNote == "" {
			eventNote = meta.Desc
		}
		next.Note = eventNote
		stageChanged = true
	}

	database := persistence.DB()
	if database == nil {
		return Item{}, fmt.Errorf("database unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := database.ExecContext(ctx, `
		UPDATE fulfillments
		SET stage = $2,
		    recipient_name = $3,
		    recipient_phone = $4,
		    region = $5,
		    city = $6,
		    address_line1 = $7,
		    postal_code = $8,
		    carrier = $9,
		    tracking_no = $10,
		    note = $11,
		    updated_at = NOW()
		WHERE fulfillment_no = $1
	`, fmt.Sprintf("FUL-%s", orderNo), next.Stage, next.RecipientName, next.RecipientPhone, next.Region, next.City, next.AddressLine1, next.PostalCode, next.Carrier, next.TrackingNo, next.Note)
	if err != nil {
		return Item{}, err
	}
	if stageChanged {
		fulfillmentID := fulfillmentIDByOrderNo(orderNo)
		if fulfillmentID > 0 {
			_, _ = database.ExecContext(ctx, `
				INSERT INTO fulfillment_events (fulfillment_id, event_type, event_note, operator_type, created_at)
				VALUES ($1, $2, $3, 'admin', NOW())
			`, fulfillmentID, next.Stage, eventNote)
		}
	}
	updated, ok := getFromDB(orderNo)
	if !ok {
		return Item{}, fmt.Errorf("fulfillment not found")
	}
	return updated, nil
}

func scanFulfillmentRow(scan func(dest ...any) error) (Item, int64, error) {
	var (
		item          Item
		fulfillmentID int64
		paymentStatus string
		currency      string
		bizRaw        string
	)
	if err := scan(
		&fulfillmentID,
		&item.OrderNo,
		&item.UserID,
		&item.DeliveryType,
		&item.Stage,
		&item.RecipientName,
		&item.RecipientPhone,
		&item.Region,
		&item.City,
		&item.AddressLine1,
		&item.PostalCode,
		&item.Carrier,
		&item.TrackingNo,
		&item.Note,
		&item.CreatedAt,
		&item.UpdatedAt,
		&paymentStatus,
		&currency,
		&bizRaw,
	); err != nil {
		return Item{}, 0, err
	}
	item.PaymentStatus = paymentStatus
	item.Currency = currency
	item.Country, item.PlanName, item.TemplateName, item.ResultName, item.SelectedResultAssetID, item.PrintOptionID, item.PrintOptionName = parseFulfillmentSnapshot(bizRaw)
	meta := stageCatalog(item.Stage)
	item.StageLabel = meta.Label
	item.StageTone = meta.Tone
	item.SLAText = defaultSLA(item.DeliveryType)
	return item, fulfillmentID, nil
}

func parseFulfillmentSnapshot(raw string) (country, planName, templateName, resultName string, selectedResultAssetID int64, printOptionID, printOptionName string) {
	var snapshot struct {
		Country         string `json:"country"`
		PlanName        string `json:"plan_name"`
		TemplateName    string `json:"template_name"`
		ResultName      string `json:"result_name"`
		SelectedResultAssetID int64 `json:"selected_result_asset_id,omitempty"`
		PrintOptionID   string `json:"print_option_id"`
		PrintOptionName string `json:"print_option_name"`
	}
	_ = persistence.DecodeJSON(raw, &snapshot)
	return snapshot.Country, snapshot.PlanName, snapshot.TemplateName, snapshot.ResultName, snapshot.SelectedResultAssetID, snapshot.PrintOptionID, snapshot.PrintOptionName
}

func listFulfillmentEvents(fulfillmentID int64) []HistoryItem {
	if fulfillmentID <= 0 {
		return nil
	}
	database := persistence.DB()
	if database == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := database.QueryContext(ctx, `
		SELECT event_type, event_note, created_at
		FROM fulfillment_events
		WHERE fulfillment_id = $1
		ORDER BY created_at DESC, id DESC
	`, fulfillmentID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	history := make([]HistoryItem, 0)
	for rows.Next() {
		var eventType, note string
		var createdAt time.Time
		if err := rows.Scan(&eventType, &note, &createdAt); err != nil {
			continue
		}
		meta := stageCatalog(eventType)
		history = append(history, HistoryItem{Stage: eventType, Label: meta.Label, Note: note, Time: createdAt})
	}
	return history
}

func fulfillmentIDByOrderNo(orderNo string) int64 {
	database := persistence.DB()
	if database == nil {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var fulfillmentID int64
	if err := database.QueryRowContext(ctx, `
		SELECT f.id
		FROM fulfillments f
		JOIN orders o ON o.id = f.order_id
		WHERE o.order_no = $1
	`, strings.TrimSpace(orderNo)).Scan(&fulfillmentID); err != nil {
		return 0
	}
	return fulfillmentID
}
