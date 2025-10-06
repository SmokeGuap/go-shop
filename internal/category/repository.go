package category

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var (
	ErrNotFound = errors.New("Category not found")
	ErrInUse    = errors.New("category is in use")
)

type Repository interface {
	GetAll(ctx context.Context) ([]Category, error)
	GetByID(ctx context.Context, id int) (Category, error)
	Create(ctx context.Context, c *Category) error
	Update(ctx context.Context, c *Category) error
	Delete(ctx context.Context, id int) error
}

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) GetAll(ctx context.Context) ([]Category, error) {
	var categories []Category
	err := r.db.WithContext(ctx).Order("id asc").Find(&categories).Error
	return categories, err
}

func (r *GormRepository) GetByID(ctx context.Context, id int) (Category, error) {
	var p Category

	err := r.db.WithContext(ctx).First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Category{}, ErrNotFound
	}
	if err != nil {
		return Category{}, err
	}

	return p, nil
}

func (r *GormRepository) Create(ctx context.Context, p *Category) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *GormRepository) Update(ctx context.Context, p *Category) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *GormRepository) Delete(ctx context.Context, id int) error {
	res := r.db.WithContext(ctx).Unscoped().Delete(&Category{}, id)
	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrForeignKeyViolated) {
			return ErrInUse
		}
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
