package models

import (
	"time"
)

type ShortLinks struct {
	Id        int64  `gorm:"primaryKey"`
	ShortCode string `gorm:"uniqueIndex;size:10;not null"`
	LongUrl   string `gorm:"size:2048;not null"`
	UserId    *int64 `gorm:"index"`
	Status    int8   `gorm:"default:1"`
	CreatedAt time.Time
	UpdatedAt time.Time
	ExpireAt  *time.Time `gorm:"index"`
}

func (ShortLinks) TableName() string {
	return "short_links"
}
