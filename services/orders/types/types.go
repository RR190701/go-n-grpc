package types

import (
	"context"

	"github.com/RR190701/go-n-grpc.git/services/common/genproto/orders"
)

type OrderService interface {
	CreateOrder(context.Context, *orders.Order) error
	GetOrders(context.Context) []*orders.Order
}
