package models

import (
	"time"
)

type Products struct {
	Id               int64   `gorm:"primaryKey" json:"id"`
	UserId           *int64  `gorm:"index" json:"user_id"`
	Name             string  `gorm:"size:255;not null" json:"name"`
	CoverImage       string  `gorm:"size:255" json:"cover_image"`
	Description      string  `gorm:"type:text" json:"description"`
	Price            float64 `gorm:"type:decimal(10,2)" json:"price"`
	Stock            int     `gorm:"not null;default:0" json:"stock"`
	Sold             int     `gorm:"not null;default:0" json:"sold"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	SeckillStartTime time.Time `gorm:"not null;index:idx_seckill_time" json:"seckill_start_time"`
	SeckillEndTime   time.Time `gorm:"not null;index:idx_seckill_time" json:"seckill_end_time"`
	Status           int8      `gorm:"default:1;index:idx_status" json:"status"`
}

func (Products) TableName() string {
	return "products"
}
