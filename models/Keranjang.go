package models

import "time"

type Keranjang struct {
	ID             uint            `gorm:"primaryKey"`
	TotalSementara int64           `gorm:"column:total_sementara"`
	JumlahBerat    int             `gorm:"column:jumlah_berat"`
	CreatedAt      time.Time       `gorm:"autoCreateTime"`
	UpdatedAt      time.Time       `gorm:"autoCreateTime"`
	UserID         uint            `gorm:"column:user_id"`
	User           User            `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Items          []ItemKeranjang `gorm:"foreignKey:KeranjangID"`
}

func (u *Keranjang) TableName() string {
	return "Keranjang"
}
