package models

import (
	"time"

	"gorm.io/gorm"
)

type Post struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	Title      string         `json:"title" gorm:"not null;size:255"`
	Text       string         `json:"text" gorm:"not null;type:text"`
	Image      *string        `json:"image,omitempty" gorm:"size:500"` // Nullable URL
	UserID     uint           `json:"user_id" gorm:"not null"`
	User       User           `json:"user" gorm:"foreignKey:UserID"`
	Likes      []Like         `json:"likes,omitempty" gorm:"foreignKey:PostID"`
	LikesCount int64          `json:"likes_count" gorm:"-"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

func (Post) TableName() string {
	return "posts"
}

func (p Post) HasImage() bool {
	return p.Image != nil && *p.Image != ""
}
