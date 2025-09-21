package kerajinan_kulit

import (
	"gorm.io/gorm"
	"time"
)

type Chat struct {
	ID                  uint      `gorm:"primaryKey"`
	Content             string    `gorm:"type:text"`
	CreatedAt           time.Time `gorm:"autoCreateTime"`
	UpdatedAt           time.Time
	DeletedAt           gorm.DeletedAt `gorm:"index"`
	SenderIDRefUserID   uint           `gorm:"column:sender_id ref user_id;foreignKey:SenderIDRefUserID"`
	ReceiverIDRefUserID uint           `gorm:"column:receiver_id ref user_id;foreignKey:ReceiverIDRefUserID"`
	PesananID           uint           `gorm:"foreignKey:PesananID"`
	Pesanan             Pesanan
	Sender              User
	Receiver            User
}

func (u *Chat) TableName() string {
	return "Chat"
}
