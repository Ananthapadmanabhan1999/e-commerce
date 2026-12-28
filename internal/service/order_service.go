package service

import (
	"context"
	"fmt"
	"strings"

	"e-commerce/internal/model"
	"e-commerce/internal/repository"
)

type OrderService interface {
	Checkout(ctx context.Context, userID int64, input model.CheckoutInput) (*model.Order, error)
	ListOrders(ctx context.Context, userID int64, limit, offset int) ([]model.Order, error)
	GetOrder(ctx context.Context, userID, orderID int64) (*model.Order, error)
}

type orderService struct {
	tx       Transactor
	orders   repository.OrderRepository
	carts    repository.CartRepository
	products repository.ProductRepository
}

func NewOrderService(
	tx Transactor,
	orders repository.OrderRepository,
	carts repository.CartRepository,
	products repository.ProductRepository,
) OrderService {
	return &orderService{tx: tx, orders: orders, carts: carts, products: products}
}

// Checkout turns the user's cart into an order. Stock is reserved, the order is
// created and the cart is emptied in one transaction, so either everything
// succeeds or nothing changes. Payment is mocked.
func (s *orderService) Checkout(ctx context.Context, userID int64, in model.CheckoutInput) (*model.Order, error) {
	in.ShippingAddress = strings.TrimSpace(in.ShippingAddress)
	if in.ShippingAddress == "" {
		return nil, fmt.Errorf("%w: shipping_address is required", model.ErrInvalidInput)
	}
	if !model.PaymentMethods[in.PaymentMethod] {
		return nil, fmt.Errorf("%w: unsupported payment_method %q", model.ErrInvalidInput, in.PaymentMethod)
	}

	var order *model.Order
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		cartID, err := s.carts.GetOrCreateCartID(ctx, userID)
		if err != nil {
			return err
		}

		items, err := s.carts.GetItems(ctx, cartID)
		if err != nil {
			return err
		}

		if len(items) == 0 {
			return model.ErrEmptyCart
		}

		order = &model.Order{
			UserID:          userID,
			Status:          model.OrderStatusPlaced,
			ShippingAddress: in.ShippingAddress,
			PaymentMethod:   in.PaymentMethod,
		}

		for _, it := range items {
			if err := s.products.DecrementStock(ctx, it.ProductID, it.Quantity); err != nil {
				return fmt.Errorf("%q: %w", it.Name, err)
			}
			order.Items = append(order.Items, model.OrderItem{
				ProductID:      it.ProductID,
				ProductName:    it.Name,
				UnitPriceCents: it.PriceCents,
				Quantity:       it.Quantity,
				SubtotalCents:  it.SubtotalCents,
			})
			order.TotalCents += it.SubtotalCents
		}

		if err := s.orders.Create(ctx, order); err != nil {
			return err
		}

		return s.carts.Clear(ctx, cartID)
	})
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (s *orderService) ListOrders(ctx context.Context, userID int64, limit, offset int) ([]model.Order, error) {
	limit, offset = normalizePagination(limit, offset)
	return s.orders.ListByUser(ctx, userID, limit, offset)
}

func (s *orderService) GetOrder(ctx context.Context, userID, orderID int64) (*model.Order, error) {
	return s.orders.GetByID(ctx, userID, orderID)
}
