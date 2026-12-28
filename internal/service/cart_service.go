package service

import (
	"context"
	"fmt"

	"e-commerce/internal/model"
	"e-commerce/internal/repository"
)

type CartService interface {
	GetCart(ctx context.Context, userID int64) (*model.Cart, error)
	AddItem(ctx context.Context, userID, productID int64, quantity int) (*model.Cart, error)
	UpdateItem(ctx context.Context, userID, productID int64, quantity int) (*model.Cart, error)
	RemoveItem(ctx context.Context, userID, productID int64) (*model.Cart, error)
	Clear(ctx context.Context, userID int64) error
}

type cartService struct {
	tx       Transactor
	carts    repository.CartRepository
	products repository.ProductRepository
}

func NewCartService(tx Transactor, carts repository.CartRepository, products repository.ProductRepository) CartService {
	return &cartService{tx: tx, carts: carts, products: products}
}

func (s *cartService) GetCart(ctx context.Context, userID int64) (*model.Cart, error) {
	cartID, err := s.carts.GetOrCreateCartID(ctx, userID)
	if err != nil {
		return nil, err
	}
	items, err := s.carts.GetItems(ctx, cartID)
	if err != nil {
		return nil, err
	}
	return buildCart(cartID, userID, items), nil
}

func (s *cartService) AddItem(ctx context.Context, userID, productID int64, quantity int) (*model.Cart, error) {
	if quantity <= 0 {
		return nil, fmt.Errorf("%w: quantity must be greater than 0", model.ErrInvalidInput)
	}

	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		product, err := s.products.GetByID(ctx, productID)
		if err != nil {
			return err
		}
		cartID, err := s.carts.GetOrCreateCartID(ctx, userID)
		if err != nil {
			return err
		}
		newQty, err := s.carts.AddItem(ctx, cartID, productID, quantity)
		if err != nil {
			return err
		}
		if newQty > product.Stock {
			return fmt.Errorf("%w: only %d of %s available", model.ErrInsufficientStock, product.Stock, product.Name)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetCart(ctx, userID)
}

func (s *cartService) UpdateItem(ctx context.Context, userID, productID int64, quantity int) (*model.Cart, error) {
	if quantity <= 0 {
		return nil, fmt.Errorf("%w: quantity must be greater than 0", model.ErrInvalidInput)
	}

	product, err := s.products.GetByID(ctx, productID)
	if err != nil {
		return nil, err
	}
	if quantity > product.Stock {
		return nil, fmt.Errorf("%w: only %d of %s available", model.ErrInsufficientStock, product.Stock, product.Name)
	}

	cartID, err := s.carts.GetOrCreateCartID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := s.carts.SetItemQuantity(ctx, cartID, productID, quantity); err != nil {
		return nil, err
	}
	return s.GetCart(ctx, userID)
}

func (s *cartService) RemoveItem(ctx context.Context, userID, productID int64) (*model.Cart, error) {
	cartID, err := s.carts.GetOrCreateCartID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := s.carts.RemoveItem(ctx, cartID, productID); err != nil {
		return nil, err
	}
	return s.GetCart(ctx, userID)
}

func (s *cartService) Clear(ctx context.Context, userID int64) error {
	cartID, err := s.carts.GetOrCreateCartID(ctx, userID)
	if err != nil {
		return err
	}
	return s.carts.Clear(ctx, cartID)
}

func buildCart(cartID, userID int64, items []model.CartItem) *model.Cart {
	cart := &model.Cart{ID: cartID, UserID: userID, Items: items}
	for _, it := range items {
		cart.TotalItems += it.Quantity
		cart.TotalCents += it.SubtotalCents
	}
	return cart
}
