package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"e-commerce/internal/database"
	"e-commerce/internal/model"
)

type CartRepository interface {
	GetOrCreateCartID(ctx context.Context, userID int64) (int64, error)
	GetItems(ctx context.Context, cartID int64) ([]model.CartItem, error)
	// AddItem adds quantity to the item (inserting it if needed) and returns the new quantity.
	AddItem(ctx context.Context, cartID, productID int64, quantity int) (int, error)
	SetItemQuantity(ctx context.Context, cartID, productID int64, quantity int) error
	RemoveItem(ctx context.Context, cartID, productID int64) error
	Clear(ctx context.Context, cartID int64) error
}

type cartRepository struct {
	db *database.DB
}

func NewCartRepository(db *database.DB) CartRepository {
	return &cartRepository{db: db}
}

const pgForeignKeyViolation = "23503"

func (r *cartRepository) GetOrCreateCartID(ctx context.Context, userID int64) (int64, error) {
	var id int64
	err := r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO carts (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO UPDATE SET updated_at = now()
		RETURNING id`,
		userID).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation {
			return 0, fmt.Errorf("user %d: %w", userID, model.ErrNotFound)
		}
		return 0, fmt.Errorf("get or create cart: %w", err)
	}
	return id, nil
}

func (r *cartRepository) GetItems(ctx context.Context, cartID int64) ([]model.CartItem, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT ci.product_id, p.name, p.image_url, p.price_cents, ci.quantity, p.stock
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = $1
		ORDER BY ci.created_at, ci.id`,
		cartID)
	if err != nil {
		return nil, fmt.Errorf("get cart items: %w", err)
	}
	defer rows.Close()

	items := []model.CartItem{}
	for rows.Next() {
		var it model.CartItem
		if err := rows.Scan(&it.ProductID, &it.Name, &it.ImageURL, &it.PriceCents, &it.Quantity, &it.Stock); err != nil {
			return nil, fmt.Errorf("scan cart item: %w", err)
		}
		it.SubtotalCents = it.PriceCents * int64(it.Quantity)
		items = append(items, it)
	}
	return items, rows.Err()
}

func (r *cartRepository) AddItem(ctx context.Context, cartID, productID int64, quantity int) (int, error) {
	var newQty int
	err := r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO cart_items (cart_id, product_id, quantity) VALUES ($1, $2, $3)
		ON CONFLICT (cart_id, product_id)
		DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity, updated_at = now()
		RETURNING quantity`,
		cartID, productID, quantity).Scan(&newQty)
	if err != nil {
		return 0, fmt.Errorf("add cart item: %w", err)
	}
	return newQty, nil
}

func (r *cartRepository) SetItemQuantity(ctx context.Context, cartID, productID int64, quantity int) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, `
		UPDATE cart_items SET quantity = $3, updated_at = now()
		WHERE cart_id = $1 AND product_id = $2`,
		cartID, productID, quantity)
	if err != nil {
		return fmt.Errorf("update cart item: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("cart item for product %d: %w", productID, model.ErrNotFound)
	}
	return nil
}

func (r *cartRepository) RemoveItem(ctx context.Context, cartID, productID int64) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, `
		DELETE FROM cart_items WHERE cart_id = $1 AND product_id = $2`,
		cartID, productID)
	if err != nil {
		return fmt.Errorf("remove cart item: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("cart item for product %d: %w", productID, model.ErrNotFound)
	}
	return nil
}

func (r *cartRepository) Clear(ctx context.Context, cartID int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1`, cartID); err != nil {
		return fmt.Errorf("clear cart: %w", err)
	}
	return nil
}
