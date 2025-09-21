package kerajinan_kulit

import (
	"gorm.io/gorm"
	"time"
)

type Livechat struct {
	ID             uint      `gorm:"primaryKey"`
	Content        string    `gorm:"type:text"`
	CreatedAt      time.Time `gorm:"autoCreateTime"`
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt `gorm:"index"`
	LivechatRoomID uint           `gorm:"foreignKey:LivechatRoomID"`
	UserID         uint           `gorm:"foreignKey:UserID"`
	LivechatRoom   LivechatRooms
	User           User
}

func (u *Livechat) TableName() string {
	return "Livechat"
}
