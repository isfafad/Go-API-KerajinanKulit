package models

import (
	"gorm.io/gorm"
	"time"
)

type User struct {
	ID          uint           `gorm:"primaryKey"`
	Email       string         `gorm:"unique;not null"`
	Username    string         `gorm:"unique;not null"`
	FullName    string         `gorm:"column:fullname"`
	NoHP        string         `gorm:"column:no_hp"`
	Password    string         `gorm:"not null"`
	Role        string         `gorm:"type:varchar(20);not null;default:'user'"`
	CreatedAt   time.Time      `gorm:"autoCreateTime"`
	UpdatedAt   time.Time      `gorm:"autoCreateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	DeviceToken *DeviceToken
}

func (u *User) TableName() string {
	return "User"
}
