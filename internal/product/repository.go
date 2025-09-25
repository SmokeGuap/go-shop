package product

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var (
	ErrNotFound = errors.New("product not found")
)

type Repository interface {
	GetAll(ctx context.Context) ([]Product, error)
	GetByID(ctx context.Context, id int) (Product, error)
	Create(ctx context.Context, p *Product) error
	Update(ctx context.Context, p *Product) error
	Delete(ctx context.Context, id int) error
}

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) GetAll(ctx context.Context) ([]Product, error) {
	var products []Product
	err := r.db.WithContext(ctx).Preload("Category").Order("id asc").Find(&products).Error
	return products, err
}

func (r *GormRepository) GetByID(ctx context.Context, id int) (Product, error) {
	var p Product

	err := r.db.WithContext(ctx).Preload("Category").First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, err
	}

	return p, nil
}

func (r *GormRepository) Create(ctx context.Context, p *Product) error {
	if err := r.db.WithContext(ctx).Create(p).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Preload("Category").First(p, p.ID).Error
}

func (r *GormRepository) Update(ctx context.Context, p *Product) error {
	p.Category = nil

	if err := r.db.WithContext(ctx).Save(p).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Preload("Category").First(p, p.ID).Error
}

func (r *GormRepository) Delete(ctx context.Context, id int) error {
	res := r.db.WithContext(ctx).Unscoped().Delete(&Product{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
