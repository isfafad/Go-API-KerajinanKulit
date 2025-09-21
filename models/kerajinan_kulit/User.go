package kerajinan_kulit

import (
	"gorm.io/gorm"
	"time"
)

type User struct {
	ID          uint   `gorm:"primaryKey"`
	Email       string `gorm:"unique;not null"`
	Username    string `gorm:"unique;not null"`
	FullName    string `gorm:"column:fullname"`
	NoHP        string `gorm:"column:no_hp"`
	Password    string `gorm:"not null"`
	Role        string `gorm:"type:enum('user','admin','super_admin')"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	DeviceToken *DeviceToken
}

func (u *User) TableName() string {
	return "User"
}
