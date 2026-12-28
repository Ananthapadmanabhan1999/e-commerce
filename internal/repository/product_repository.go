package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"e-commerce/internal/database"
	"e-commerce/internal/model"
)

type ProductRepository interface {
	Search(ctx context.Context, filter model.ProductFilter) ([]model.Product, int, error)
	GetByID(ctx context.Context, id int64) (*model.Product, error)
	ListCategories(ctx context.Context) ([]model.Category, error)
	DecrementStock(ctx context.Context, productID int64, quantity int) error
}

type productRepository struct {
	db *database.DB
}

func NewProductRepository(db *database.DB) ProductRepository {
	return &productRepository{db: db}
}

const productColumns = `
	p.id, p.category_id, c.name, p.sku, p.name, p.description,
	p.price_cents, p.stock, p.image_url, p.created_at, p.updated_at`

var productSortClauses = map[string]string{
	model.SortNewest:    "p.created_at DESC, p.id DESC",
	model.SortPriceAsc:  "p.price_cents ASC, p.id",
	model.SortPriceDesc: "p.price_cents DESC, p.id",
	model.SortName:      "p.name ASC, p.id",
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (r *productRepository) Search(ctx context.Context, f model.ProductFilter) ([]model.Product, int, error) {
	var (
		conditions []string
		args       []any
	)

	// addCond appends a value to args and a condition referencing it as $N.
	addCond := func(cond string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(cond, len(args)))
	}

	if f.Query != "" {
		addCond("(p.name ILIKE $%d OR p.description ILIKE $%d)", "%"+likeEscaper.Replace(f.Query)+"%")
	}
	if f.CategorySlug != "" {
		addCond("c.slug = $%d", f.CategorySlug)
	}
	if f.MinPriceCents != nil {
		addCond("p.price_cents >= $%d", *f.MinPriceCents)
	}
	if f.MaxPriceCents != nil {
		addCond("p.price_cents <= $%d", *f.MaxPriceCents)
	}

	query := "SELECT " + productColumns + ", COUNT(*) OVER() FROM products p JOIN categories c ON c.id = p.category_id"
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	orderBy, ok := productSortClauses[f.Sort]
	if !ok {
		orderBy = productSortClauses[model.SortNewest]
	}

	args = append(args, f.Limit, f.Offset)
	query += fmt.Sprintf(" ORDER BY %s LIMIT $%d OFFSET $%d", orderBy, len(args)-1, len(args))

	rows, err := r.db.Conn(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("search products: %w", err)
	}
	defer rows.Close()

	products := []model.Product{}
	total := 0
	for rows.Next() {
		var p model.Product
		if err := scanProduct(rows, &p, &total); err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate products: %w", err)
	}
	return products, total, nil
}

func (r *productRepository) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	query := "SELECT " + productColumns + `
		FROM products p
		JOIN categories c ON c.id = p.category_id
		WHERE p.id = $1`

	var p model.Product
	if err := scanProduct(r.db.Conn(ctx).QueryRow(ctx, query, id), &p); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("product %d: %w", id, model.ErrNotFound)
		}
		return nil, fmt.Errorf("get product: %w", err)
	}
	return &p, nil
}

func (r *productRepository) ListCategories(ctx context.Context) ([]model.Category, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, "SELECT id, name, slug FROM categories ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()

	categories := []model.Category{}
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

// DecrementStock atomically reduces stock, failing if not enough is available.
func (r *productRepository) DecrementStock(ctx context.Context, productID int64, quantity int) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, `
		UPDATE products
		SET stock = stock - $2, updated_at = now()
		WHERE id = $1 AND stock >= $2`,
		productID, quantity)
	if err != nil {
		return fmt.Errorf("decrement stock: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("product %d: %w", productID, model.ErrInsufficientStock)
	}
	return nil
}

func scanProduct(row pgx.Row, p *model.Product, extra ...any) error {
	dest := []any{
		&p.ID, &p.CategoryID, &p.CategoryName, &p.SKU, &p.Name, &p.Description,
		&p.PriceCents, &p.Stock, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt,
	}
	return row.Scan(append(dest, extra...)...)
}
