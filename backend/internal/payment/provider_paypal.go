package payment

import (
	"fmt"
	"strings"
	"time"

	"nuoying-ai/backend/internal/config"
	"nuoying-ai/backend/internal/order"
)

type payPalProvider struct {
	baseURL   string
	clientID  string
	secret    string
	webhookID string
}

func newPayPalProvider(cfg config.PaymentConfig, appBaseURL string) Provider {
	return &payPalProvider{
		baseURL:   strings.TrimRight(appBaseURL, "/"),
		clientID:  cfg.PayPalClientID,
		secret:    cfg.PayPalSecret,
		webhookID: cfg.PayPalWebhookID,
	}
}

func (p *payPalProvider) Name() string {
	return "paypal"
}

func (p *payPalProvider) Methods() []Method {
	return []Method{{Code: "paypal", Name: "PayPal", Provider: "paypal", Category: "wallet", Description: "适合全球跨境数字商品支付。", Countries: []string{"*"}, Currencies: []string{"USD", "EUR", "GBP", "SGD"}, BillingModes: []string{"credits", "subscription"}, CheckoutMode: "redirect"}}
}

func (p *payPalProvider) CreateCheckout(orderItem order.Item, method Method, req CheckoutRequest) (Session, error) {
	now := time.Now()
	mode := "mock"
	if p.clientID != "" && p.secret != "" && p.webhookID != "" {
		mode = "configured"
	}
	return Session{
		PaymentNo:    fmt.Sprintf("PAY%v", now.UnixNano()),
		OrderNo:      orderItem.OrderNo,
		MethodCode:   method.Code,
		Provider:     p.Name(),
		ProviderMode: mode,
		Country:      strings.ToUpper(req.Country),
		Currency:     strings.ToUpper(req.Currency),
		Status:       "pending",
		CheckoutURL:  fmt.Sprintf("%s/mock-checkout/%s/%s?mode=%s", p.baseURL, p.Name(), orderItem.OrderNo, mode),
		ClientToken:  fmt.Sprintf("token_%s_%d", p.Name(), now.Unix()),
		ExpiresAt:    now.Add(15 * time.Minute),
		CreatedAt:    now,
	}, nil
}

func (p *payPalProvider) HandleWebhook(session Session, req WebhookRequest) (Session, error) {
	status := req.Status
	if status == "" {
		status = "paid"
	}
	session.Status = status
	session.LastEvent = req.Event
	session.FailureReason = req.Reason
	session.TransactionID = req.TransactionID
	if session.TransactionID == "" {
		session.TransactionID = fmt.Sprintf("txn_%s_%d", p.Name(), time.Now().Unix())
	}
	if status == "paid" {
		session.FailureReason = ""
		session.ConfirmedAt = time.Now()
	}
	return session, nil
}
