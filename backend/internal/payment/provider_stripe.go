package payment

import (
	"fmt"
	"strings"
	"time"

	"nuoying-ai/backend/internal/config"
	"nuoying-ai/backend/internal/order"
)

type stripeProvider struct {
	baseURL       string
	secretKey     string
	webhookSecret string
}

func newStripeProvider(cfg config.PaymentConfig, appBaseURL string) Provider {
	return &stripeProvider{
		baseURL:       strings.TrimRight(appBaseURL, "/"),
		secretKey:     cfg.StripeSecretKey,
		webhookSecret: cfg.StripeWebhookKey,
	}
}

func (p *stripeProvider) Name() string {
	return "stripe"
}

func (p *stripeProvider) Methods() []Method {
	return []Method{
		{Code: "stripe_card", Name: "银行卡", Provider: "stripe", Category: "card", Description: "支持全球主要信用卡与借记卡。", Countries: []string{"*"}, Currencies: []string{"USD", "EUR", "GBP", "SGD", "JPY", "CNY"}, BillingModes: []string{"credits", "subscription"}, CheckoutMode: "hosted"},
		{Code: "apple_pay", Name: "Apple Pay", Provider: "stripe", Category: "wallet", Description: "适合苹果设备上的快捷支付。", Countries: []string{"US", "GB", "SG", "AU", "CA", "FR", "DE"}, Currencies: []string{"USD", "GBP", "SGD", "EUR", "AUD", "CAD"}, BillingModes: []string{"credits", "subscription"}, CheckoutMode: "hosted"},
		{Code: "google_pay", Name: "Google Pay", Provider: "stripe", Category: "wallet", Description: "适合安卓设备上的快捷支付。", Countries: []string{"US", "GB", "SG", "AU", "CA", "FR", "DE"}, Currencies: []string{"USD", "GBP", "SGD", "EUR", "AUD", "CAD"}, BillingModes: []string{"credits", "subscription"}, CheckoutMode: "hosted"},
	}
}

func (p *stripeProvider) CreateCheckout(orderItem order.Item, method Method, req CheckoutRequest) (Session, error) {
	now := time.Now()
	mode := "mock"
	if p.secretKey != "" && p.webhookSecret != "" {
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

func (p *stripeProvider) HandleWebhook(session Session, req WebhookRequest) (Session, error) {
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
