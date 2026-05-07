package models

import (
	"time"
)

type Users struct {
	Id           int64 `gorm:"primaryKey"`
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}

func (Users) TableName() string {
	return "users"
}
