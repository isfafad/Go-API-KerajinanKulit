package models

import "time"

type DeviceToken struct {
	ID          uint      `gorm:"primaryKey"`
	DeviceToken string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoCreateTime"`

	UserID uint `gorm:"column:user_id"`

	User User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

func (u *DeviceToken) TableName() string {
	return "DeviceToken"
}
