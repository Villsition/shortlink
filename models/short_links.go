package models

import (
	"time"
)

type ShortLinks struct {
	Id        int64  `gorm:"primaryKey" json:"id"`
	ShortCode string `gorm:"uniqueIndex;size:10;not null" json:"short_code"`
	LongUrl   string `gorm:"size:2048;not null" json:"long_url"`
	UserId    *int64 `gorm:"index" json:"user_id"`
	Status    int8   `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ExpireAt  *time.Time `gorm:"index" json:"expire_at"`
	ViewCount int64      `gorm:"column:view_counts;default:0" json:"view_count"`
	IsSeckill int8       `gorm:"default:0" json:"is_seckill"`
	ProductId *int64     `gorm:"index" json:"product_id"`
}

func (ShortLinks) TableName() string {
	return "short_links"
}
