package models

import "time"

type RiwayatPesanan struct {
	ID                 uint                 `gorm:"primaryKey"`
	JumlahRiwayat      int                  `gorm:"column:jumlah_riwayat"`
	CreatedAt          time.Time            `gorm:"autoCreateTime"`
	UpdatedAt          time.Time            `gorm:"autoCreateTime"`
	UserIDAsAdmin      uint                 `gorm:"column:user_id_as_admin"`
	User               User                 `gorm:"foreignKey:UserIDAsAdmin"`
	ItemPesananSelesai []ItemPesananSelesai `gorm:"foreignKey:RiwayatPesananID"`
}

func (u *RiwayatPesanan) TableName() string {
	return "RiwayatPesanan"
}
