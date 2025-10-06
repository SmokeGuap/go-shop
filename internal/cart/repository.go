package cart

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var (
	ErrNotFound     = errors.New("cart not found")
	ErrItemNotFound = errors.New("cart item not found")
)

type Repository interface {
	GetByUserID(ctx context.Context, userID uint) (Cart, error)
	Create(ctx context.Context, c *Cart) error
	SaveItem(ctx context.Context, item *CartItem) error
	DeleteItem(ctx context.Context, cartID uint, itemID uint) error
	Delete(ctx context.Context, userID uint) error
}

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) GetByUserID(ctx context.Context, userID uint) (Cart, error) {
	var c Cart
	err := r.db.WithContext(ctx).
		Preload("Items.Product").
		Preload("Items.Product.Category").
		Preload("Items.Product.Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("position asc, id asc")
		}).
		Where("user_id = ?", userID).
		First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Cart{}, ErrNotFound
	}
	if err != nil {
		return Cart{}, err
	}
	return c, nil
}

func (r *GormRepository) Create(ctx context.Context, c *Cart) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *GormRepository) SaveItem(ctx context.Context, item *CartItem) error {
	item.Product = nil
	return r.db.WithContext(ctx).Save(item).Error
}

func (r *GormRepository) DeleteItem(ctx context.Context, cartID uint, itemID uint) error {
	res := r.db.WithContext(ctx).
		Unscoped().
		Where("cart_id = ? AND id = ?", cartID, itemID).
		Delete(&CartItem{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrItemNotFound
	}
	return nil
}

func (r *GormRepository) Delete(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var c Cart
		if err := tx.Where("user_id = ?", userID).First(&c).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if err := tx.Unscoped().Where("cart_id = ?", c.ID).Delete(&CartItem{}).Error; err != nil {
			return err
		}
		return tx.Unscoped().Delete(&c).Error
	})
}
