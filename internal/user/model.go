package user

import "gorm.io/gorm"

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

type User struct {
	gorm.Model
	Email        string `json:"email" gorm:"uniqueIndex;not null"`
	PasswordHash string `json:"password_hash" gorm:"not null"`
	Role         string `json:"role" gorm:"not null;default:user"`
	IsActive     bool   `json:"is_active" gorm:"not null;default:true"`
}
