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
}
