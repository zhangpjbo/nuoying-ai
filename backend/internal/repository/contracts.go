package repository

import (
	"nuoying-ai/backend/internal/fulfillment"
	"nuoying-ai/backend/internal/order"
	"nuoying-ai/backend/internal/payment"
	"nuoying-ai/backend/internal/refund"
	"nuoying-ai/backend/internal/ticket"
)

type OrderReader interface {
	List() []order.Item
	ListByUser(userID int64) []order.Item
	Get(orderNo string) (order.Item, bool)
}

type PaymentReader interface {
	ListSessions() []payment.Session
	ListSessionsByUser(userID int64) []payment.Session
}

type FulfillmentReader interface {
	SyncWithOrders(items []order.Item) []fulfillment.Item
}

type TicketReader interface {
	SyncFromFulfillments(items []fulfillment.Item) []ticket.Item
	List() []ticket.Item
	ListByUser(userID int64) []ticket.Item
}

type RefundReader interface {
	List() []refund.Item
	ListByUser(userID int64) []refund.Item
}
