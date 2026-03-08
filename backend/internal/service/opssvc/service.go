package opssvc

import (
	"sort"
	"time"

	"nuoying-ai/backend/internal/fulfillment"
	"nuoying-ai/backend/internal/payment"
	"nuoying-ai/backend/internal/refund"
	"nuoying-ai/backend/internal/repository"
	"nuoying-ai/backend/internal/repository/memory"
	"nuoying-ai/backend/internal/ticket"
)

type Metrics struct {
	TotalOrders          int `json:"total_orders"`
	PaidOrders           int `json:"paid_orders"`
	PaymentFailedOrders  int `json:"payment_failed_orders"`
	PaymentAttempts      int `json:"payment_attempts"`
	PaidPayments         int `json:"paid_payments"`
	FailedPayments       int `json:"failed_payments"`
	PendingFulfillments  int `json:"pending_fulfillments"`
	ShippingFulfillments int `json:"shipping_fulfillments"`
	IssueFulfillments    int `json:"issue_fulfillments"`
	OpenIssues           int `json:"open_issues"`
	RefundRequests       int `json:"refund_requests"`
}

type BreakdownItem struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type Overview struct {
	Metrics   Metrics            `json:"metrics"`
	Queue     []fulfillment.Item `json:"queue"`
	Providers []BreakdownItem    `json:"providers"`
	Countries []BreakdownItem    `json:"countries"`
	Issues    []ticket.Item      `json:"issues"`
	Refunds   []refund.Item      `json:"refunds"`
}

type ReconciliationMetrics struct {
	GrossPaidMinor       int64 `json:"gross_paid_minor"`
	RefundRequestedMinor int64 `json:"refund_requested_minor"`
	EstimatedNetMinor    int64 `json:"estimated_net_minor"`
	SuccessfulPayments   int   `json:"successful_payments"`
	RequestedRefunds     int   `json:"requested_refunds"`
}

type LedgerEntry struct {
	EntryNo     string    `json:"entry_no"`
	EntryType   string    `json:"entry_type"`
	OrderNo     string    `json:"order_no"`
	PaymentNo   string    `json:"payment_no"`
	Provider    string    `json:"provider"`
	Currency    string    `json:"currency"`
	AmountMinor int64     `json:"amount_minor"`
	Status      string    `json:"status"`
	Summary     string    `json:"summary"`
	OccurredAt  time.Time `json:"occurred_at"`
}

type Reconciliation struct {
	Metrics ReconciliationMetrics `json:"metrics"`
	Ledger  []LedgerEntry         `json:"ledger"`
}

type Service struct {
	orders       repository.OrderReader
	payments     repository.PaymentReader
	fulfillments repository.FulfillmentReader
	tickets      repository.TicketReader
	refunds      repository.RefundReader
}

func New(
	orders repository.OrderReader,
	payments repository.PaymentReader,
	fulfillments repository.FulfillmentReader,
	tickets repository.TicketReader,
	refunds repository.RefundReader,
) Service {
	return Service{
		orders:       orders,
		payments:     payments,
		fulfillments: fulfillments,
		tickets:      tickets,
		refunds:      refunds,
	}
}

func NewMemory() Service {
	return New(
		memory.OrderReader{},
		memory.PaymentReader{},
		memory.FulfillmentReader{},
		memory.TicketReader{},
		memory.RefundReader{},
	)
}

func (s Service) BuildOverview(userID int64) Overview {
	orders := s.orders.ListByUser(userID)
	queue := s.fulfillments.SyncWithOrders(orders)
	_ = s.tickets.SyncFromFulfillments(queue)
	payments := s.payments.ListSessionsByUser(userID)
	issues := s.tickets.ListByUser(userID)
	refunds := s.refunds.ListByUser(userID)

	latestProvider := map[string]string{}
	providerCounter := map[string]int{}
	countryCounter := map[string]int{}
	metrics := Metrics{TotalOrders: len(orders), PaymentAttempts: len(payments), RefundRequests: len(refunds)}

	for _, item := range orders {
		countryCounter[item.Country]++
		switch item.Status {
		case "paid":
			metrics.PaidOrders++
		case "payment_failed", "payment_canceled", "payment_expired":
			metrics.PaymentFailedOrders++
		}
	}

	for _, session := range payments {
		latestProvider[session.OrderNo] = session.Provider
		providerCounter[session.Provider]++
		switch session.Status {
		case "paid":
			metrics.PaidPayments++
		case "failed", "canceled", "expired":
			metrics.FailedPayments++
		}
	}

	for index := range queue {
		if provider := latestProvider[queue[index].OrderNo]; provider != "" {
			queue[index].PaymentProvider = provider
		}
		switch queue[index].Stage {
		case fulfillment.StageIssueHold:
			metrics.IssueFulfillments++
		case fulfillment.StageReadyToShip, fulfillment.StageShipped:
			metrics.ShippingFulfillments++
		case fulfillment.StagePendingReview, fulfillment.StageQueuedForPrint, fulfillment.StagePrinting, fulfillment.StageQCReview, fulfillment.StageDigitalPrep:
			metrics.PendingFulfillments++
		}
	}

	for _, item := range issues {
		if item.Status == "open" || item.Status == "investigating" {
			metrics.OpenIssues++
		}
	}

	return Overview{
		Metrics:   metrics,
		Queue:     queue,
		Providers: breakdown(providerCounter),
		Countries: breakdown(countryCounter),
		Issues:    issues,
		Refunds:   refunds,
	}
}

func (s Service) BuildReconciliation(userID int64) Reconciliation {
	payments := s.payments.ListSessionsByUser(userID)
	refunds := s.refunds.ListByUser(userID)
	ledger := make([]LedgerEntry, 0, len(payments)+len(refunds))
	metrics := ReconciliationMetrics{}

	for _, session := range payments {
		ledger = append(ledger, LedgerEntry{
			EntryNo:     session.PaymentNo,
			EntryType:   "payment",
			OrderNo:     session.OrderNo,
			PaymentNo:   session.PaymentNo,
			Provider:    session.Provider,
			Currency:    session.Currency,
			AmountMinor: amountByOrder(s, session.OrderNo),
			Status:      session.Status,
			Summary:     session.LastEvent,
			OccurredAt:  session.CreatedAt,
		})
		if session.Status == "paid" {
			metrics.SuccessfulPayments++
			metrics.GrossPaidMinor += amountByOrder(s, session.OrderNo)
		}
	}

	for _, item := range refunds {
		ledger = append(ledger, LedgerEntry{
			EntryNo:     item.RefundNo,
			EntryType:   "refund",
			OrderNo:     item.OrderNo,
			PaymentNo:   item.PaymentNo,
			Provider:    latestProviderByOrder(s, userID, item.OrderNo),
			Currency:    item.Currency,
			AmountMinor: item.AmountMinor,
			Status:      item.Status,
			Summary:     item.Reason,
			OccurredAt:  item.CreatedAt,
		})
		if item.Status == "requested" {
			metrics.RequestedRefunds++
			metrics.RefundRequestedMinor += item.AmountMinor
		}
	}

	metrics.EstimatedNetMinor = metrics.GrossPaidMinor - metrics.RefundRequestedMinor
	sort.Slice(ledger, func(i, j int) bool {
		return ledger[i].OccurredAt.After(ledger[j].OccurredAt)
	})
	return Reconciliation{Metrics: metrics, Ledger: ledger}
}

func latestProviderByOrder(s Service, userID int64, orderNo string) string {
	sessions := s.payments.ListSessionsByUser(userID)
	var latest payment.Session
	for _, item := range sessions {
		if item.OrderNo != orderNo {
			continue
		}
		if latest.PaymentNo == "" || item.CreatedAt.After(latest.CreatedAt) {
			latest = item
		}
	}
	return latest.Provider
}

func amountByOrder(s Service, orderNo string) int64 {
	item, ok := s.orders.Get(orderNo)
	if !ok {
		return 0
	}
	return item.AmountMinor
}

func breakdown(counter map[string]int) []BreakdownItem {
	items := make([]BreakdownItem, 0, len(counter))
	for name, count := range counter {
		if name == "" {
			name = "unknown"
		}
		items = append(items, BreakdownItem{Name: name, Count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count == items[j].Count {
			return items[i].Name < items[j].Name
		}
		return items[i].Count > items[j].Count
	})
	return items
}
