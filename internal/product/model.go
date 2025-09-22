package product

import (
	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	Name  string `json:"name" gorm:"not null"`
	Price int64  `json:"price" gorm:"type:bigint;not null"`
	Count int    `json:"count" gorm:"not null"`
}
