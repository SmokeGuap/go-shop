package cart

import (
	"go-shop/internal/product"
	"go-shop/internal/user"

	"gorm.io/gorm"
)

type Cart struct {
	gorm.Model
	UserID uint       `json:"user_id" gorm:"uniqueIndex;not null"`
	User   *user.User `json:"-" gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Items  []CartItem `json:"items,omitempty" gorm:"foreignKey:CartID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

type CartItem struct {
	gorm.Model
	CartID    uint             `json:"cart_id" gorm:"uniqueIndex:idx_cart_item_product;not null"`
	ProductID uint             `json:"product_id" gorm:"uniqueIndex:idx_cart_item_product;not null"`
	Product   *product.Product `json:"product,omitempty" gorm:"foreignKey:ProductID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Count     int              `json:"count" gorm:"not null;default:1"`
}
