package service

import (
	"context"

	"github.com/RR190701/go-n-grpc.git/services/common/genproto/orders"
)

type OrderService struct {
	// store
	ordersDb []*orders.Order
}

func NewOrderService() *OrderService {
	return &OrderService{ordersDb: make([]*orders.Order, 0)}
}

func (s *OrderService) CreateOrder(ctx context.Context, order *orders.Order) error {
	s.ordersDb = append(s.ordersDb, order)
	return nil
}
func (s *OrderService) GetOrders(ctx context.Context) []*orders.Order {
	return s.ordersDb
}
