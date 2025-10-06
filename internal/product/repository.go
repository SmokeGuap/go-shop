package product

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var (
	ErrNotFound      = errors.New("product not found")
	ErrImageNotFound = errors.New("product image not found")
	ErrInUse         = errors.New("product is in use")
)

type Repository interface {
	GetAll(ctx context.Context) ([]Product, error)
	GetByID(ctx context.Context, id int) (Product, error)
	Create(ctx context.Context, p *Product) error
	Update(ctx context.Context, p *Product) error
	Delete(ctx context.Context, id int) error
	GetImage(ctx context.Context, productID int, imageID int) (ProductImage, error)
	CreateImage(ctx context.Context, productID int, image *ProductImage) error
	UpdateImage(ctx context.Context, productID int, image *ProductImage) error
	DeleteImage(ctx context.Context, productID int, imageID int) error
}

func preloadProduct(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Category").
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("position asc, id asc")
		})
}

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) GetAll(ctx context.Context) ([]Product, error) {
	var products []Product
	err := preloadProduct(r.db.WithContext(ctx)).Order("id asc").Find(&products).Error
	return products, err
}

func (r *GormRepository) GetByID(ctx context.Context, id int) (Product, error) {
	var p Product

	err := preloadProduct(r.db.WithContext(ctx)).First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, err
	}

	return p, nil
}

func (r *GormRepository) Create(ctx context.Context, p *Product) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(p).Error; err != nil {
			return err
		}
		return preloadProduct(tx).First(p, p.ID).Error
	})
}

func (r *GormRepository) Update(ctx context.Context, p *Product) error {
	p.Category = nil
	p.Images = nil

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(p).Error; err != nil {
			return err
		}
		return preloadProduct(tx).First(p, p.ID).Error
	})
}

func (r *GormRepository) Delete(ctx context.Context, id int) error {
	res := r.db.WithContext(ctx).Unscoped().Delete(&Product{}, id)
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

func (r *GormRepository) GetImage(ctx context.Context, productID int, imageID int) (ProductImage, error) {
	var image ProductImage
	err := r.db.WithContext(ctx).
		Where("product_id = ? AND id = ?", productID, imageID).
		First(&image).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ProductImage{}, ErrImageNotFound
	}
	return image, err
}

func (r *GormRepository) CreateImage(ctx context.Context, productID int, image *ProductImage) error {
	image.ProductID = uint(productID)
	err := r.db.WithContext(ctx).Create(image).Error
	if err != nil {
		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			return ErrNotFound
		}
		return err
	}

	return nil
}
func (r *GormRepository) UpdateImage(ctx context.Context, productID int, image *ProductImage) error {
	res := r.db.WithContext(ctx).
		Model(&ProductImage{}).
		Where("product_id = ? AND id = ?", productID, image.ID).
		Updates(map[string]any{
			"url":      image.URL,
			"alt":      image.Alt,
			"position": image.Position,
		})

	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrImageNotFound
	}
	return nil
}

func (r *GormRepository) DeleteImage(ctx context.Context, productID int, imageID int) error {
	res := r.db.WithContext(ctx).
		Where("product_id = ? AND id = ?", productID, imageID).
		Delete(&ProductImage{})

	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrImageNotFound
	}
	return nil

}
