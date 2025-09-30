package models

import (
	"gorm.io/gorm"
	"time"
)

type Chat struct {
	ID        uint           `gorm:"primaryKey"`
	Content   string         `gorm:"type:text"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoCreateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`

	SenderIDRefUserID   uint `gorm:"column:sender_id_ref_user_id"`
	ReceiverIDRefUserID uint `gorm:"column:receiver_id_ref_user_id"`
	ItemPesananID       uint `gorm:"column:item_pesanan_id"`
	
	ItemPesanan ItemPesanan `gorm:"foreignKey:ItemPesananID"`
	Sender      User        `gorm:"foreignKey:SenderIDRefUserID"`
	Receiver    User        `gorm:"foreignKey:ReceiverIDRefUserID"`
}

func (u *Chat) TableName() string {
	return "Chat"
}
