package cart

import (
	"context"
	"errors"

	"go-shop/internal/product"
)

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient product stock")
)

type ProductProvider interface {
	GetByID(ctx context.Context, id int) (product.Product, error)
}

type Service struct {
	repo     Repository
	products ProductProvider
}

func NewService(repo Repository, products ProductProvider) *Service {
	return &Service{repo: repo, products: products}
}

func (s *Service) Get(ctx context.Context, userID uint) (CartResponse, error) {
	c, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return NewCartResponse(Cart{UserID: userID}), nil
		}
		return CartResponse{}, err
	}
	return NewCartResponse(c), nil
}

func (s *Service) Create(ctx context.Context, userID uint) (CartResponse, bool, error) {
	_, created, err := s.getOrCreate(ctx, userID)
	if err != nil {
		return CartResponse{}, false, err
	}
	response, err := s.Get(ctx, userID)
	return response, created, err
}

func (s *Service) AddItem(ctx context.Context, userID uint, input AddItemRequest) (CartResponse, error) {
	if _, err := s.products.GetByID(ctx, int(input.ProductID)); err != nil {
		if errors.Is(err, product.ErrNotFound) {
			return CartResponse{}, ErrProductNotFound
		}
		return CartResponse{}, err
	}

	c, _, err := s.getOrCreate(ctx, userID)
	if err != nil {
		return CartResponse{}, err
	}

	if err := s.repo.AddItem(ctx, c.ID, input.ProductID, input.Count); err != nil {
		return CartResponse{}, err
	}
	return s.Get(ctx, userID)
}

func (s *Service) UpdateItem(ctx context.Context, userID uint, itemID uint, count int) (CartResponse, error) {
	c, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return CartResponse{}, ErrItemNotFound
		}
		return CartResponse{}, err
	}

	if err := s.repo.SetItemCount(ctx, c.ID, itemID, count); err != nil {
		return CartResponse{}, err
	}
	return s.Get(ctx, userID)
}

func (s *Service) RemoveItem(ctx context.Context, userID uint, itemID uint) (CartResponse, error) {
	c, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return CartResponse{}, ErrItemNotFound
		}
		return CartResponse{}, err
	}

	if err := s.repo.DeleteItem(ctx, c.ID, itemID); err != nil {
		return CartResponse{}, err
	}
	return s.Get(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID uint) error {
	return s.repo.Delete(ctx, userID)
}

func (s *Service) getOrCreate(ctx context.Context, userID uint) (Cart, bool, error) {
	c, err := s.repo.GetByUserID(ctx, userID)
	if err == nil {
		return c, false, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return Cart{}, false, err
	}

	c = Cart{UserID: userID}
	if err := s.repo.Create(ctx, &c); err != nil {
		existing, getErr := s.repo.GetByUserID(ctx, userID)
		if getErr == nil {
			return existing, false, nil
		}
		return Cart{}, false, getErr
	}
	return c, true, nil
}
