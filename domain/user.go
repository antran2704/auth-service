package domain

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email           string `gorm:"uniqueIndex;not null;size:255"`
	PasswordHash    string `gorm:"not null"`
	FullName        string `gorm:"size:255"`
	IsActive        bool   `gorm:"default:true"`
	IsVerified      bool   `gorm:"default:false"`
	EmailVerifiedAt *time.Time

	// Relations (loaded on demand)
	// Sessions []Session `gorm:"foreignKey:UserID"`
}
