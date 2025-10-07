package cart

import (
	"context"
	"errors"

	"go-shop/internal/product"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrNotFound     = errors.New("cart not found")
	ErrItemNotFound = errors.New("cart item not found")
)

type Repository interface {
	GetByUserID(ctx context.Context, userID uint) (Cart, error)
	Create(ctx context.Context, c *Cart) error
	SaveItem(ctx context.Context, item *CartItem) error
	AddItem(ctx context.Context, cartID uint, productID uint, count int) error
	SetItemCount(ctx context.Context, cartID uint, itemID uint, count int) error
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
	return r.db.WithContext(ctx).Omit("Product").Save(item).Error
}

func (r *GormRepository) AddItem(ctx context.Context, cartID uint, productID uint, count int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var p product.Product
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("count").
			Where("id = ?", productID).
			First(&p).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		if err != nil {
			return err
		}

		var item CartItem
		err = tx.Where("cart_id = ? AND product_id = ?", cartID, productID).First(&item).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		desired := count
		if err == nil {
			desired = item.Count + count
		}
		if p.Count < desired {
			return ErrInsufficientStock
		}

		if err == nil {
			res := tx.Model(&CartItem{}).Where("id = ?", item.ID).Update("count", desired)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return ErrItemNotFound
			}
			return nil
		}
		return tx.Create(&CartItem{CartID: cartID, ProductID: productID, Count: desired}).Error
	})
}

func (r *GormRepository) SetItemCount(ctx context.Context, cartID uint, itemID uint, count int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var item CartItem
		err := tx.Where("cart_id = ? AND id = ?", cartID, itemID).First(&item).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrItemNotFound
		}
		if err != nil {
			return err
		}

		var p product.Product
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("count").
			Where("id = ?", item.ProductID).
			First(&p).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		if err != nil {
			return err
		}
		if p.Count < count {
			return ErrInsufficientStock
		}

		res := tx.Model(&CartItem{}).Where("id = ?", item.ID).Update("count", count)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrItemNotFound
		}
		return nil
	})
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
