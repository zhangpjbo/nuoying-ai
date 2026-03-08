package memory

import (
	"nuoying-ai/backend/internal/fulfillment"
	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/payment"
	"nuoying-ai/backend/internal/refund"
	"nuoying-ai/backend/internal/ticket"
)

type OrderReader struct{}

type PaymentReader struct{}

type FulfillmentReader struct{}

type TicketReader struct{}

type RefundReader struct{}

func (OrderReader) List() []order.Item {
	return order.List()
}

func (OrderReader) ListByUser(userID int64) []order.Item {
	return order.ListByUser(userID)
}

func (OrderReader) Get(orderNo string) (order.Item, bool) {
	return order.Get(orderNo)
}

func (PaymentReader) ListSessions() []payment.Session {
	return payment.ListSessions()
}

func (PaymentReader) ListSessionsByUser(userID int64) []payment.Session {
	return payment.ListSessionsByUser(userID)
}

func (FulfillmentReader) SyncWithOrders(items []order.Item) []fulfillment.Item {
	return fulfillment.SyncWithOrders(items)
}

func (TicketReader) SyncFromFulfillments(items []fulfillment.Item) []ticket.Item {
	return ticket.SyncFromFulfillments(items)
}

func (TicketReader) List() []ticket.Item {
	return ticket.List()
}

func (TicketReader) ListByUser(userID int64) []ticket.Item {
	return ticket.ListByUser(userID)
}

func (RefundReader) List() []refund.Item {
	return refund.List()
}

func (RefundReader) ListByUser(userID int64) []refund.Item {
	return refund.ListByUser(userID)
}
