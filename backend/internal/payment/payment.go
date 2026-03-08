package payment

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"nuoying-ai/backend/internal/config"
	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/persistence"
)

type Method struct {
	Code         string   `json:"code"`
	Name         string   `json:"name"`
	Provider     string   `json:"provider"`
	Category     string   `json:"category"`
	Description  string   `json:"description"`
	Countries    []string `json:"countries"`
	Currencies   []string `json:"currencies"`
	BillingModes []string `json:"billing_modes"`
	CheckoutMode string   `json:"checkout_mode"`
}

type CheckoutRequest struct {
	OrderNo    string `json:"order_no"`
	MethodCode string `json:"method_code"`
	Country    string `json:"country"`
	Currency   string `json:"currency"`
}

type WebhookRequest struct {
	PaymentNo     string `json:"payment_no"`
	Event         string `json:"event"`
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	Reason        string `json:"reason"`
}

type Session struct {
	PaymentNo      string    `json:"payment_no"`
	UserID         int64     `json:"user_id"`
	OrderNo        string    `json:"order_no"`
	MethodCode     string    `json:"method_code"`
	Provider       string    `json:"provider"`
	ProviderMode   string    `json:"provider_mode"`
	Country        string    `json:"country"`
	Currency       string    `json:"currency"`
	Status         string    `json:"status"`
	CheckoutURL    string    `json:"checkout_url"`
	ClientToken    string    `json:"client_token"`
	TransactionID  string    `json:"transaction_id,omitempty"`
	LastEvent      string    `json:"last_event,omitempty"`
	FailureReason  string    `json:"failure_reason,omitempty"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
	AttemptNo      int       `json:"attempt_no,omitempty"`
	ExpiresAt      time.Time `json:"expires_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
	ConfirmedAt    time.Time `json:"confirmed_at,omitempty"`
}

type Provider interface {
	Name() string
	Methods() []Method
	CreateCheckout(order.Item, Method, CheckoutRequest) (Session, error)
	HandleWebhook(Session, WebhookRequest) (Session, error)
}

var (
	paymentMu           sync.Mutex
	sessions            = make(map[string]Session)
	providers           = make(map[string]Provider)
	processedWebhookKey = make(map[string]struct{})
	checkoutKeyIndex    = make(map[string]string)
	paymentConfig       config.PaymentConfig
	baseURL             string
)

func Init(cfg config.PaymentConfig, appBaseURL string) {
	paymentMu.Lock()
	defer paymentMu.Unlock()
	paymentConfig = cfg
	baseURL = strings.TrimRight(appBaseURL, "/")
	providers = map[string]Provider{}
	sessions = map[string]Session{}
	processedWebhookKey = map[string]struct{}{}
	checkoutKeyIndex = map[string]string{}
	registerProvider(newWeChatPayProvider(cfg, baseURL))
	registerProvider(newAlipayProvider(cfg, baseURL))
	registerProvider(newStripeProvider(cfg, baseURL))
	registerProvider(newPayPalProvider(cfg, baseURL))
}

func ListMethods(country, currency, billingMode string) []Method {
	country = strings.ToUpper(strings.TrimSpace(country))
	currency = strings.ToUpper(strings.TrimSpace(currency))
	billingMode = strings.TrimSpace(billingMode)

	paymentMu.Lock()
	defer paymentMu.Unlock()

	result := make([]Method, 0)
	for _, provider := range providers {
		for _, method := range provider.Methods() {
			if !matches(country, method.Countries) {
				continue
			}
			if !matches(currency, method.Currencies) {
				continue
			}
			if billingMode != "" && !matches(billingMode, method.BillingModes) {
				continue
			}
			result = append(result, method)
		}
	}
	return result
}

func CreateCheckout(req CheckoutRequest) (Session, error) {
	if persistence.Enabled() {
		return createCheckoutInDB(req)
	}
	if req.OrderNo == "" {
		return Session{}, fmt.Errorf("order_no is required")
	}
	if req.MethodCode == "" {
		return Session{}, fmt.Errorf("method_code is required")
	}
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
	paymentMu.Lock()
	if paymentNo, found := checkoutKeyIndex[checkoutKey]; found {
		if existing, ok := sessions[paymentNo]; ok && canReuseCheckout(existing) {
			paymentMu.Unlock()
			return existing, nil
		}
	}
	paymentMu.Unlock()

	session, err := provider.CreateCheckout(orderItem, method, req)
	if err != nil {
		return Session{}, err
	}

	paymentMu.Lock()
	defer paymentMu.Unlock()

	if paymentNo, found := checkoutKeyIndex[checkoutKey]; found {
		if existing, ok := sessions[paymentNo]; ok && canReuseCheckout(existing) {
			return existing, nil
		}
	}

	session.UserID = orderItem.UserID
	session.IdempotencyKey = checkoutKey
	session.AttemptNo = nextAttemptNoLocked(orderItem.OrderNo)
	session.UpdatedAt = session.CreatedAt
	sessions[session.PaymentNo] = session
	checkoutKeyIndex[checkoutKey] = session.PaymentNo
	return session, nil
}

func HandleWebhook(providerName string, req WebhookRequest) (Session, order.Item, error) {
	if persistence.Enabled() {
		return handleWebhookInDB(providerName, req)
	}
	provider, ok := findProvider(providerName)
	if !ok {
		return Session{}, order.Item{}, fmt.Errorf("payment provider is not registered")
	}

	paymentMu.Lock()
	session, ok := sessions[req.PaymentNo]
	if !ok {
		paymentMu.Unlock()
		return Session{}, order.Item{}, fmt.Errorf("payment not found")
	}
	webhookKey := buildWebhookKey(providerName, req)
	if _, duplicated := processedWebhookKey[webhookKey]; duplicated {
		paymentMu.Unlock()
		orderItem, _ := order.Get(session.OrderNo)
		return session, orderItem, nil
	}
	paymentMu.Unlock()

	updated, err := provider.HandleWebhook(session, req)
	if err != nil {
		return Session{}, order.Item{}, err
	}
	updated.IdempotencyKey = session.IdempotencyKey
	updated.AttemptNo = session.AttemptNo
	updated.UpdatedAt = time.Now()

	if !canTransitionPaymentStatus(session.Status, updated.Status) {
		paymentMu.Lock()
		processedWebhookKey[webhookKey] = struct{}{}
		paymentMu.Unlock()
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

	paymentMu.Lock()
	sessions[updated.PaymentNo] = updated
	if updated.IdempotencyKey != "" {
		checkoutKeyIndex[updated.IdempotencyKey] = updated.PaymentNo
	}
	processedWebhookKey[webhookKey] = struct{}{}
	paymentMu.Unlock()
	return updated, orderItem, nil
}

func GetSession(paymentNo string) (Session, bool) {
	if persistence.Enabled() {
		return getSessionFromDB(paymentNo)
	}
	paymentMu.Lock()
	defer paymentMu.Unlock()
	session, ok := sessions[paymentNo]
	return session, ok
}

func registerProvider(provider Provider) {
	providers[provider.Name()] = provider
}

func findProvider(name string) (Provider, bool) {
	paymentMu.Lock()
	defer paymentMu.Unlock()
	provider, ok := providers[name]
	return provider, ok
}

func findMethod(code, country, currency, billingMode string) (Method, bool) {
	for _, method := range ListMethods(country, currency, billingMode) {
		if method.Code == code {
			return method, true
		}
	}
	return Method{}, false
}

func buildWebhookKey(providerName string, req WebhookRequest) string {
	return strings.Join([]string{
		strings.TrimSpace(providerName),
		strings.TrimSpace(req.PaymentNo),
		strings.TrimSpace(req.Event),
		strings.TrimSpace(req.Status),
		strings.TrimSpace(req.TransactionID),
	}, ":")
}

func buildCheckoutKey(req CheckoutRequest) string {
	return strings.Join([]string{
		strings.TrimSpace(req.OrderNo),
		strings.TrimSpace(req.MethodCode),
		strings.ToUpper(strings.TrimSpace(req.Country)),
		strings.ToUpper(strings.TrimSpace(req.Currency)),
	}, ":")
}

func canReuseCheckout(session Session) bool {
	status := normalizePaymentStatus(session.Status)
	if status == "paid" {
		return true
	}
	return status == "pending" && session.ExpiresAt.After(time.Now())
}

func canTransitionPaymentStatus(from, to string) bool {
	from = normalizePaymentStatus(from)
	to = normalizePaymentStatus(to)
	if from == to {
		return true
	}
	if from == "" || from == "pending" {
		return to == "pending" || to == "paid" || to == "failed" || to == "canceled" || to == "expired"
	}
	return false
}

func normalizePaymentStatus(status string) string {
	return strings.ToLower(strings.TrimSpace(status))
}

func nextAttemptNoLocked(orderNo string) int {
	maxAttempt := 0
	for _, session := range sessions {
		if session.OrderNo == orderNo && session.AttemptNo > maxAttempt {
			maxAttempt = session.AttemptNo
		}
	}
	return maxAttempt + 1
}

func matches(value string, rules []string) bool {
	if len(rules) == 0 {
		return true
	}
	value = strings.ToUpper(strings.TrimSpace(value))
	for _, rule := range rules {
		if rule == "*" {
			return true
		}
		if strings.ToUpper(rule) == value {
			return true
		}
	}
	return false
}

func ListSessions() []Session {
	if persistence.Enabled() {
		return listSessionsFromDB(0)
	}
	paymentMu.Lock()
	defer paymentMu.Unlock()
	items := make([]Session, 0, len(sessions))
	for _, session := range sessions {
		items = append(items, session)
	}
	return items
}

func ListSessionsByUser(userID int64) []Session {
	if persistence.Enabled() {
		return listSessionsFromDB(userID)
	}
	items := ListSessions()
	result := make([]Session, 0, len(items))
	for _, item := range items {
		if userID <= 0 || item.UserID == userID {
			result = append(result, item)
		}
	}
	return result
}
