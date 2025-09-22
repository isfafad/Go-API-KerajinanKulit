package models

import (
	"gorm.io/gorm"
	"time"
)

type Livechat struct {
	ID             uint           `gorm:"primaryKey"`
	Content        string         `gorm:"type:text"`
	CreatedAt      time.Time      `gorm:"autoCreateTime"`
	UpdatedAt      time.Time      `gorm:"autoCreateTime"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
	LivechatRoomID uint           `gorm:"column:livechatroom_id"`
	UserID         uint           `gorm:"column:user_id"`
	LivechatRoom   LivechatRooms  `gorm:"foreignKey:LivechatRoomID"`
	User           User           `gorm:"foreignKey:UserID"`
}

func (u *Livechat) TableName() string {
	return "Livechat"
}
