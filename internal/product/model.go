package product

import (
	"go-shop/internal/category"

	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	Name       string             `json:"name" gorm:"not null"`
	Price      int64              `json:"price" gorm:"type:bigint;not null"`
	Count      int                `json:"count" gorm:"not null"`
	CategoryID uint               `json:"category_id" gorm:"not null;index"`
	Category   *category.Category `json:"category,omitempty" gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Images     []ProductImage     `json:"images" gorm:"foreignKey:ProductID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

type ProductImage struct {
	gorm.Model
	ProductID uint   `json:"product_id" gorm:"not null;index"`
	URL       string `json:"url" gorm:"not null"`
	Alt       string `json:"alt" gorm:"size:255"`
	Position  int    `json:"position" gorm:"not null;default:0"`
}
