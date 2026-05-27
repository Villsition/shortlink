package models

import "time"

type Order struct {
	Id            int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        int64   `gorm:"index;not null" json:"user_id"`
	OrderNo       string  `gorm:"uniqueIndex;size:32;not null" json:"order_no"`
	ProductID     int64   `gorm:"index;not null" json:"product_id"`
	ProductName   string  `gorm:"size:255" json:"product_name"`
	ProductImg    string  `gorm:"column:product_image;size:255" json:"product_img"`
	Price         float64 `gorm:"type:decimal(10,2);not null" json:"price"`
	OriginalPrice float64 `gorm:"type:decimal(10,2)" json:"original_price"`
	Quantity      int64   `gorm:"default: 1" json:"quantity"`
	TotalPrice    float64 `gorm:"type:decimal(10,2)" json:"total_price"`
	Status        int8    `gorm:"default:1;index" json:"status"`
	PayTime       *time.Time `json:"pay_time"`
	Remark        string    `gorm:"size:500" json:"remark"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Order) TableName() string {
	return "orders"
}
