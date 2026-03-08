package order

import (
	"fmt"
	"sync"
	"time"
)

const (
	StatusPendingPayment  = "pending_payment"
	StatusPaid            = "paid"
	StatusPaymentFailed   = "payment_failed"
	StatusPaymentCanceled = "payment_canceled"
	StatusPaymentExpired  = "payment_expired"
)

type CreateRequest struct {
	OrderType       string `json:"order_type"`
	BillingMode     string `json:"billing_mode"`
	PlanID          string `json:"plan_id"`
	PlanName        string `json:"plan_name"`
	TemplateCode    string `json:"template_code"`
	TemplateName    string `json:"template_name"`
	ResultCode      string `json:"result_code"`
	ResultName      string `json:"result_name"`
	PrintOptionID   string `json:"print_option_id"`
	PrintOptionName string `json:"print_option_name"`
	PaymentMethod   string `json:"payment_method"`
	Country         string `json:"country"`
	Currency        string `json:"currency"`
	AmountMinor     int64  `json:"amount_minor"`
}

type Item struct {
	ID              int64     `json:"id"`
	UserID          int64     `json:"user_id"`
	OrderNo         string    `json:"order_no"`
	OrderType       string    `json:"order_type"`
	BillingMode     string    `json:"billing_mode"`
	PlanID          string    `json:"plan_id"`
	PlanName        string    `json:"plan_name"`
	TemplateCode    string    `json:"template_code"`
	TemplateName    string    `json:"template_name"`
	ResultCode      string    `json:"result_code"`
	ResultName      string    `json:"result_name"`
	PrintOptionID   string    `json:"print_option_id"`
	PrintOptionName string    `json:"print_option_name"`
	PaymentMethod   string    `json:"payment_method"`
	Country         string    `json:"country"`
	Currency        string    `json:"currency"`
	AmountMinor     int64     `json:"amount_minor"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

var (
	orderMu     sync.Mutex
	orderAutoID int64 = 1
	orders            = make(map[string]Item)
)

func CreateForUser(userID int64, req CreateRequest) (Item, error) {
	if req.PlanID == "" {
		return Item{}, fmt.Errorf("plan_id is required")
	}
	if req.PaymentMethod == "" {
		return Item{}, fmt.Errorf("payment_method is required")
	}
	if req.Currency == "" {
		return Item{}, fmt.Errorf("currency is required")
	}
	if req.AmountMinor <= 0 {
		return Item{}, fmt.Errorf("amount_minor is required")
	}
	if req.OrderType == "" {
		req.OrderType = "wedding_photo"
	}
	if userID <= 0 {
		userID = 1
	}

	orderMu.Lock()
	defer orderMu.Unlock()

	now := time.Now()
	item := Item{
		ID:              orderAutoID,
		UserID:          userID,
		OrderNo:         fmt.Sprintf("ORD%v", now.UnixNano()),
		OrderType:       req.OrderType,
		BillingMode:     req.BillingMode,
		PlanID:          req.PlanID,
		PlanName:        req.PlanName,
		TemplateCode:    req.TemplateCode,
		TemplateName:    req.TemplateName,
		ResultCode:      req.ResultCode,
		ResultName:      req.ResultName,
		PrintOptionID:   req.PrintOptionID,
		PrintOptionName: req.PrintOptionName,
		PaymentMethod:   req.PaymentMethod,
		Country:         req.Country,
		Currency:        req.Currency,
		AmountMinor:     req.AmountMinor,
		Status:          StatusPendingPayment,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	orders[item.OrderNo] = item
	orderAutoID++
	return item, nil
}

func Get(orderNo string) (Item, bool) {
	orderMu.Lock()
	defer orderMu.Unlock()
	item, ok := orders[orderNo]
	return item, ok
}

func MarkPaid(orderNo string) (Item, error) {
	return UpdateStatus(orderNo, StatusPaid)
}

func MarkFailed(orderNo string) (Item, error) {
	return UpdateStatus(orderNo, StatusPaymentFailed)
}

func UpdateStatus(orderNo, status string) (Item, error) {
	orderMu.Lock()
	defer orderMu.Unlock()
	item, ok := orders[orderNo]
	if !ok {
		return Item{}, fmt.Errorf("order not found")
	}
	item.Status = status
	item.UpdatedAt = time.Now()
	orders[orderNo] = item
	return item, nil
}

func List() []Item {
	orderMu.Lock()
	defer orderMu.Unlock()
	items := make([]Item, 0, len(orders))
	for _, item := range orders {
		items = append(items, item)
	}
	return items
}

func ListByUser(userID int64) []Item {
	items := List()
	result := make([]Item, 0, len(items))
	for _, item := range items {
		if userID <= 0 || item.UserID == userID {
			result = append(result, item)
		}
	}
	return result
}
