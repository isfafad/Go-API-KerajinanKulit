package kerajinan_kulit

import "time"

type RiwayatPesanan struct {
	ID            uint `gorm:"primaryKey"`
	JumlahRiwayat int  `gorm:"column:jumlah_riwayat"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	UserIDAsAdmin uint `gorm:"column:user_id as admin;foreignKey:UserIDAsAdmin"`
	User          User
}

func (u *RiwayatPesanan) TableName() string {
	return "RiwayatPesanan"
}
