package payment

import (
	"fmt"
	"strings"
	"time"

	"nuoying-ai/backend/internal/config"
	"nuoying-ai/backend/internal/order"
)

type alipayProvider struct {
	baseURL   string
	appID     string
	publicKey string
}

func newAlipayProvider(cfg config.PaymentConfig, appBaseURL string) Provider {
	return &alipayProvider{
		baseURL:   strings.TrimRight(appBaseURL, "/"),
		appID:     cfg.AlipayAppID,
		publicKey: cfg.AlipayPublicKey,
	}
}

func (p *alipayProvider) Name() string {
	return "alipay"
}

func (p *alipayProvider) Methods() []Method {
	return []Method{{Code: "alipay", Name: "支付宝", Provider: "alipay", Category: "wallet", Description: "适合中国大陆网页与移动支付。", Countries: []string{"CN"}, Currencies: []string{"CNY"}, BillingModes: []string{"credits", "subscription"}, CheckoutMode: "redirect"}}
}

func (p *alipayProvider) CreateCheckout(orderItem order.Item, method Method, req CheckoutRequest) (Session, error) {
	now := time.Now()
	mode := "mock"
	if p.appID != "" && p.publicKey != "" {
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

func (p *alipayProvider) HandleWebhook(session Session, req WebhookRequest) (Session, error) {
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
