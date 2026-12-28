package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"e-commerce/internal/database"
	"e-commerce/internal/model"
)

type OrderRepository interface {
	// Create inserts the order and its items, filling in the order's ID and CreatedAt.
	Create(ctx context.Context, order *model.Order) error
	ListByUser(ctx context.Context, userID int64, limit, offset int) ([]model.Order, error)
	GetByID(ctx context.Context, userID, orderID int64) (*model.Order, error)
}

type orderRepository struct {
	db *database.DB
}

func NewOrderRepository(db *database.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, o *model.Order) error {
	conn := r.db.Conn(ctx)

	err := conn.QueryRow(ctx, `
		INSERT INTO orders (user_id, status, total_cents, shipping_address, payment_method)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`,
		o.UserID, o.Status, o.TotalCents, o.ShippingAddress, o.PaymentMethod,
	).Scan(&o.ID, &o.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}

	for _, it := range o.Items {
		_, err := conn.Exec(ctx, `
			INSERT INTO order_items (order_id, product_id, product_name, unit_price_cents, quantity)
			VALUES ($1, $2, $3, $4, $5)`,
			o.ID, it.ProductID, it.ProductName, it.UnitPriceCents, it.Quantity,
		)
		if err != nil {
			return fmt.Errorf("insert order item: %w", err)
		}
	}
	return nil
}

func (r *orderRepository) ListByUser(ctx context.Context, userID int64, limit, offset int) ([]model.Order, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT id, user_id, status, total_cents, shipping_address, payment_method, created_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3`,
		userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	orders := []model.Order{}
	for rows.Next() {
		var o model.Order
		if err := scanOrder(rows, &o); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (r *orderRepository) GetByID(ctx context.Context, userID, orderID int64) (*model.Order, error) {
	conn := r.db.Conn(ctx)

	var o model.Order
	err := scanOrder(conn.QueryRow(ctx, `
		SELECT id, user_id, status, total_cents, shipping_address, payment_method, created_at
		FROM orders
		WHERE id = $1 AND user_id = $2`,
		orderID, userID), &o)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("order %d: %w", orderID, model.ErrNotFound)
		}
		return nil, fmt.Errorf("get order: %w", err)
	}

	rows, err := conn.Query(ctx, `
		SELECT product_id, product_name, unit_price_cents, quantity
		FROM order_items
		WHERE order_id = $1
		ORDER BY id`,
		orderID)
	if err != nil {
		return nil, fmt.Errorf("get order items: %w", err)
	}
	defer rows.Close()

	o.Items = []model.OrderItem{}
	for rows.Next() {
		var it model.OrderItem
		if err := rows.Scan(&it.ProductID, &it.ProductName, &it.UnitPriceCents, &it.Quantity); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		it.SubtotalCents = it.UnitPriceCents * int64(it.Quantity)
		o.Items = append(o.Items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order items: %w", err)
	}
	return &o, nil
}

func scanOrder(row pgx.Row, o *model.Order) error {
	return row.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalCents, &o.ShippingAddress, &o.PaymentMethod, &o.CreatedAt)
}
