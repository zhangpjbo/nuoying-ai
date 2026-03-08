package ticket

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"nuoying-ai/backend/internal/fulfillment"
	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/persistence"
)

type NoteItem struct {
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type Item struct {
	TicketNo  string     `json:"ticket_no"`
	UserID    int64      `json:"user_id"`
	OrderNo   string     `json:"order_no"`
	Source    string     `json:"source"`
	Category  string     `json:"category"`
	Priority  string     `json:"priority"`
	Status    string     `json:"status"`
	Summary   string     `json:"summary"`
	Notes     []NoteItem `json:"notes"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type UpdateRequest struct {
	Status   string `json:"status"`
	Priority string `json:"priority"`
	Summary  string `json:"summary"`
	Note     string `json:"note"`
}

var (
	mu      sync.Mutex
	autoID  int64 = 1
	tickets       = make(map[string]Item)
)

func EnsureIssue(orderNo, source, summary string) Item {
	if persistence.Enabled() {
		item, err := ensureIssueInDB(orderNo, source, summary)
		if err == nil {
			return item
		}
	}
	orderItem, _ := order.Get(orderNo)
	normalizedSummary := normalizeSummary(summary)
	mu.Lock()
	defer mu.Unlock()
	for _, item := range tickets {
		if item.OrderNo != orderNo {
			continue
		}
		if item.Status != "resolved" && item.Status != "closed" {
			return item
		}
		if normalizeSummary(item.Summary) == normalizedSummary {
			return item
		}
	}
	now := time.Now()
	item := Item{
		TicketNo:  fmt.Sprintf("TIC%v", now.UnixNano()),
		UserID:    orderItem.UserID,
		OrderNo:   orderNo,
		Source:    source,
		Category:  "fulfillment_issue",
		Priority:  "high",
		Status:    "open",
		Summary:   summary,
		Notes:     []NoteItem{{Body: summary, CreatedAt: now}},
		CreatedAt: now,
		UpdatedAt: now,
	}
	tickets[item.TicketNo] = item
	autoID++
	return item
}

func SyncFromFulfillments(items []fulfillment.Item) []Item {
	for _, item := range items {
		if item.Stage == fulfillment.StageIssueHold {
			EnsureIssue(item.OrderNo, "ops_console", item.Note)
		}
	}
	return List()
}

func List() []Item {
	if persistence.Enabled() {
		return listFromDB(0)
	}
	mu.Lock()
	defer mu.Unlock()
	result := make([]Item, 0, len(tickets))
	for _, item := range tickets {
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].UpdatedAt.After(result[j].UpdatedAt)
	})
	return result
}

func Update(ticketNo string, req UpdateRequest) (Item, error) {
	if persistence.Enabled() {
		return updateInDB(ticketNo, req)
	}
	mu.Lock()
	defer mu.Unlock()
	item, ok := tickets[ticketNo]
	if !ok {
		return Item{}, fmt.Errorf("ticket not found")
	}
	if req.Status != "" {
		item.Status = req.Status
	}
	if req.Priority != "" {
		item.Priority = req.Priority
	}
	if req.Summary != "" {
		item.Summary = req.Summary
	}
	if req.Note != "" {
		item.Notes = append([]NoteItem{{Body: req.Note, CreatedAt: time.Now()}}, item.Notes...)
	}
	item.UpdatedAt = time.Now()
	tickets[ticketNo] = item
	return item, nil
}

func ListByUser(userID int64) []Item {
	if persistence.Enabled() {
		return listFromDB(userID)
	}
	items := List()
	result := make([]Item, 0, len(items))
	for _, item := range items {
		if userID <= 0 || item.UserID == userID {
			result = append(result, item)
		}
	}
	return result
}

func normalizeSummary(summary string) string {
	return strings.TrimSpace(summary)
}
