package payment

import (
	"fmt"
	"strings"
	"time"

	"nuoying-ai/backend/internal/config"
	"nuoying-ai/backend/internal/order"
)

type weChatPayProvider struct {
	baseURL string
	mchID   string
	apiKey  string
}

func newWeChatPayProvider(cfg config.PaymentConfig, appBaseURL string) Provider {
	return &weChatPayProvider{
		baseURL: strings.TrimRight(appBaseURL, "/"),
		mchID:   cfg.WeChatMchID,
		apiKey:  cfg.WeChatAPIv3Key,
	}
}

func (p *weChatPayProvider) Name() string {
	return "wechatpay"
}

func (p *weChatPayProvider) Methods() []Method {
	return []Method{{Code: "wechat_pay", Name: "微信支付", Provider: "wechatpay", Category: "wallet", Description: "适合中国大陆 H5 与小程序支付。", Countries: []string{"CN"}, Currencies: []string{"CNY"}, BillingModes: []string{"credits", "subscription"}, CheckoutMode: "redirect"}}
}

func (p *weChatPayProvider) CreateCheckout(orderItem order.Item, method Method, req CheckoutRequest) (Session, error) {
	now := time.Now()
	mode := "mock"
	if p.mchID != "" && p.apiKey != "" {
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

func (p *weChatPayProvider) HandleWebhook(session Session, req WebhookRequest) (Session, error) {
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
