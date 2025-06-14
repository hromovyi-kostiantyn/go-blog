package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Username  string         `json:"username" gorm:"uniqueIndex;not null;size:50"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null;size:255"`
	FirstName string         `json:"first_name" gorm:"not null;size:100"`
	LastName  string         `json:"last_name" gorm:"not null;size:100"`
	Password  string         `json:"-" gorm:"not null;size:255"`
	Posts     []Post         `json:"posts,omitempty" gorm:"foreignKey:UserID"`
	Likes     []Like         `json:"likes,omitempty" gorm:"foreignKey:UserID"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}
