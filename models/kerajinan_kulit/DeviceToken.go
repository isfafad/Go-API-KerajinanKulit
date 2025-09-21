package kerajinan_kulit

import "time"

type DeviceToken struct {
	ID          uint      `gorm:"primaryKey"`
	DeviceToken string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time
	UserID      uint `gorm:"foreignKey:UserID"`
	User        User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

func (u *DeviceToken) TableName() string {
	return "DeviceToken"
}
