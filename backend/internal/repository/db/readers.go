package db

import (
	"nuoying-ai/backend/internal/config"
	"nuoying-ai/backend/internal/fulfillment"
	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/payment"
	"nuoying-ai/backend/internal/refund"
	memoryrepo "nuoying-ai/backend/internal/repository/memory"
	"nuoying-ai/backend/internal/ticket"
)

type OrderReader struct{ Config config.DatabaseConfig }
type PaymentReader struct{ Config config.DatabaseConfig }
type FulfillmentReader struct{ Config config.DatabaseConfig }
type TicketReader struct{ Config config.DatabaseConfig }
type RefundReader struct{ Config config.DatabaseConfig }

func NewOrderReader(cfg config.DatabaseConfig) OrderReader     { return OrderReader{Config: cfg} }
func NewPaymentReader(cfg config.DatabaseConfig) PaymentReader { return PaymentReader{Config: cfg} }
func NewFulfillmentReader(cfg config.DatabaseConfig) FulfillmentReader {
	return FulfillmentReader{Config: cfg}
}
func NewTicketReader(cfg config.DatabaseConfig) TicketReader { return TicketReader{Config: cfg} }
func NewRefundReader(cfg config.DatabaseConfig) RefundReader { return RefundReader{Config: cfg} }

func (reader OrderReader) List() []order.Item { return memoryrepo.OrderReader{}.List() }
func (reader OrderReader) ListByUser(userID int64) []order.Item {
	return memoryrepo.OrderReader{}.ListByUser(userID)
}
func (reader OrderReader) Get(orderNo string) (order.Item, bool) {
	return memoryrepo.OrderReader{}.Get(orderNo)
}

func (reader PaymentReader) ListSessions() []payment.Session {
	return memoryrepo.PaymentReader{}.ListSessions()
}
func (reader PaymentReader) ListSessionsByUser(userID int64) []payment.Session {
	return memoryrepo.PaymentReader{}.ListSessionsByUser(userID)
}

func (reader FulfillmentReader) SyncWithOrders(items []order.Item) []fulfillment.Item {
	return memoryrepo.FulfillmentReader{}.SyncWithOrders(items)
}

func (reader TicketReader) SyncFromFulfillments(items []fulfillment.Item) []ticket.Item {
	return memoryrepo.TicketReader{}.SyncFromFulfillments(items)
}
func (reader TicketReader) List() []ticket.Item { return memoryrepo.TicketReader{}.List() }
func (reader TicketReader) ListByUser(userID int64) []ticket.Item {
	return memoryrepo.TicketReader{}.ListByUser(userID)
}

func (reader RefundReader) List() []refund.Item { return memoryrepo.RefundReader{}.List() }
func (reader RefundReader) ListByUser(userID int64) []refund.Item {
	return memoryrepo.RefundReader{}.ListByUser(userID)
}
