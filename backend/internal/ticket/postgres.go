package ticket

import (
	"context"
	"fmt"
	"strings"
	"time"

	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/persistence"
)

func ensureIssueInDB(orderNo, source, summary string) (Item, error) {
	orderItem, ok := order.Get(orderNo)
	if !ok {
		return Item{}, fmt.Errorf("order not found")
	}
	database := persistence.DB()
	if database == nil {
		return Item{}, fmt.Errorf("database unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if existing, ok := findOpenIssueByOrderNo(orderNo); ok {
		return existing, nil
	}

	now := time.Now()
	ticketNo := fmt.Sprintf("TIC%v", now.UnixNano())
	row := database.QueryRowContext(ctx, `
		INSERT INTO issue_tickets (ticket_no, order_id, user_id, source, category, priority, status, summary, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`, ticketNo, orderItem.ID, orderItem.UserID, source, "fulfillment_issue", "high", "open", summary, now, now)
	var ticketID int64
	if err := row.Scan(&ticketID); err != nil {
		return Item{}, err
	}
	_, _ = database.ExecContext(ctx, `
		INSERT INTO ticket_notes (ticket_id, note, operator_type, created_at)
		VALUES ($1, $2, 'system', $3)
	`, ticketID, summary, now)
	return getFromDB(ticketNo)
}

func listFromDB(userID int64) []Item {
	database := persistence.DB()
	if database == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	query := `
		SELECT t.id, t.ticket_no, o.order_no, t.user_id, t.source, t.category, t.priority, t.status, t.summary, t.created_at, t.updated_at
		FROM issue_tickets t
		JOIN orders o ON o.id = t.order_id`
	args := []any{}
	if userID > 0 {
		query += ` WHERE t.user_id = $1`
		args = append(args, userID)
	}
	query += ` ORDER BY t.updated_at DESC, t.id DESC`
	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	items := make([]Item, 0)
	for rows.Next() {
		item, ticketID, err := scanTicketRow(rows.Scan)
		if err != nil {
			continue
		}
		item.Notes = listTicketNotes(ticketID)
		items = append(items, item)
	}
	return items
}

func getFromDB(ticketNo string) (Item, error) {
	database := persistence.DB()
	if database == nil {
		return Item{}, fmt.Errorf("database unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	row := database.QueryRowContext(ctx, `
		SELECT t.id, t.ticket_no, o.order_no, t.user_id, t.source, t.category, t.priority, t.status, t.summary, t.created_at, t.updated_at
		FROM issue_tickets t
		JOIN orders o ON o.id = t.order_id
		WHERE t.ticket_no = $1
	`, strings.TrimSpace(ticketNo))
	item, ticketID, err := scanTicketRow(row.Scan)
	if err != nil {
		return Item{}, err
	}
	item.Notes = listTicketNotes(ticketID)
	return item, nil
}

func updateInDB(ticketNo string, req UpdateRequest) (Item, error) {
	database := persistence.DB()
	if database == nil {
		return Item{}, fmt.Errorf("database unavailable")
	}
	item, err := getFromDB(ticketNo)
	if err != nil {
		return Item{}, err
	}
	if strings.TrimSpace(req.Status) != "" {
		item.Status = strings.TrimSpace(req.Status)
	}
	if strings.TrimSpace(req.Priority) != "" {
		item.Priority = strings.TrimSpace(req.Priority)
	}
	if strings.TrimSpace(req.Summary) != "" {
		item.Summary = strings.TrimSpace(req.Summary)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = database.ExecContext(ctx, `
		UPDATE issue_tickets SET priority = $2, status = $3, summary = $4, updated_at = NOW() WHERE ticket_no = $1
	`, ticketNo, item.Priority, item.Status, item.Summary)
	if err != nil {
		return Item{}, err
	}
	if note := strings.TrimSpace(req.Note); note != "" {
		if ticketID := ticketIDByNo(ticketNo); ticketID > 0 {
			_, _ = database.ExecContext(ctx, `
				INSERT INTO ticket_notes (ticket_id, note, operator_type, created_at)
				VALUES ($1, $2, 'admin', NOW())
			`, ticketID, note)
		}
	}
	return getFromDB(ticketNo)
}

func findOpenIssueByOrderNo(orderNo string) (Item, bool) {
	database := persistence.DB()
	if database == nil {
		return Item{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	row := database.QueryRowContext(ctx, `
		SELECT t.id, t.ticket_no, o.order_no, t.user_id, t.source, t.category, t.priority, t.status, t.summary, t.created_at, t.updated_at
		FROM issue_tickets t
		JOIN orders o ON o.id = t.order_id
		WHERE o.order_no = $1 AND t.status NOT IN ('resolved', 'closed')
		ORDER BY t.updated_at DESC, t.id DESC LIMIT 1
	`, strings.TrimSpace(orderNo))
	item, ticketID, err := scanTicketRow(row.Scan)
	if err != nil {
		return Item{}, false
	}
	item.Notes = listTicketNotes(ticketID)
	return item, true
}

func scanTicketRow(scan func(dest ...any) error) (Item, int64, error) {
	var item Item
	var ticketID int64
	if err := scan(&ticketID, &item.TicketNo, &item.OrderNo, &item.UserID, &item.Source, &item.Category, &item.Priority, &item.Status, &item.Summary, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return Item{}, 0, err
	}
	return item, ticketID, nil
}

func listTicketNotes(ticketID int64) []NoteItem {
	if ticketID <= 0 {
		return nil
	}
	database := persistence.DB()
	if database == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := database.QueryContext(ctx, `SELECT note, created_at FROM ticket_notes WHERE ticket_id = $1 ORDER BY created_at DESC, id DESC`, ticketID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	items := make([]NoteItem, 0)
	for rows.Next() {
		var note NoteItem
		if err := rows.Scan(&note.Body, &note.CreatedAt); err != nil {
			continue
		}
		items = append(items, note)
	}
	return items
}

func ticketIDByNo(ticketNo string) int64 {
	database := persistence.DB()
	if database == nil {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var ticketID int64
	if err := database.QueryRowContext(ctx, `SELECT id FROM issue_tickets WHERE ticket_no = $1`, strings.TrimSpace(ticketNo)).Scan(&ticketID); err != nil {
		return 0
	}
	return ticketID
}
