package refund

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/payment"
	"nuoying-ai/backend/internal/persistence"
)

type Item struct {
	RefundNo    string    `json:"refund_no"`
	UserID      int64     `json:"user_id"`
	OrderNo     string    `json:"order_no"`
	PaymentNo   string    `json:"payment_no"`
	Currency    string    `json:"currency"`
	AmountMinor int64     `json:"amount_minor"`
	Reason      string    `json:"reason"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateRequest struct {
	OrderNo     string `json:"order_no"`
	AmountMinor int64  `json:"amount_minor"`
	Reason      string `json:"reason"`
}

var (
	mu      sync.Mutex
	refunds = make(map[string]Item)
)

func Create(req CreateRequest) (Item, error) {
	if persistence.Enabled() {
		return createInDB(req)
	}
	orderItem, ok := order.Get(req.OrderNo)
	if !ok {
		return Item{}, fmt.Errorf("order not found")
	}
	mu.Lock()
	defer mu.Unlock()
	for _, item := range refunds {
		if item.OrderNo == req.OrderNo && item.Status != "rejected" {
			return item, nil
		}
	}
	paymentNo := latestPaymentNo(orderItem.OrderNo)
	amount := req.AmountMinor
	if amount <= 0 {
		amount = orderItem.AmountMinor
	}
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
	refunds[item.RefundNo] = item
	return item, nil
}

func List() []Item {
	if persistence.Enabled() {
		return listFromDB(0)
	}
	mu.Lock()
	defer mu.Unlock()
	result := make([]Item, 0, len(refunds))
	for _, item := range refunds {
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].UpdatedAt.After(result[j].UpdatedAt)
	})
	return result
}

func latestPaymentNo(orderNo string) string {
	sessions := payment.ListSessions()
	var latest payment.Session
	for _, session := range sessions {
		if session.OrderNo != orderNo {
			continue
		}
		if latest.PaymentNo == "" || session.CreatedAt.After(latest.CreatedAt) {
			latest = session
		}
	}
	return latest.PaymentNo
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
