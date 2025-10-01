package models

import "time"

type RiwayatPesanan struct {
	ID               uint      `gorm:"primaryKey"`
	TotalBarang      int64     `gorm:"column:total_barang"`
	TotalOngkir      int64     `gorm:"column:total_ongkir"`
	TotalBayar       int64     `gorm:"column:total_bayar"`
	MetodePembayaran string    `gorm:"type:varchar(20);not null;default:'belumditentukan'"`
	BuktiTransfer    string    `gorm:"column:bukti_transfer;type:varchar(255)"`
	Status           string    `gorm:"type:varchar(20);not null;default:'pending'"`
	NoResi           string    `gorm:"column:no_resi;type:varchar(100)"`
	FotoResi         string    `gorm:"column:foto_resi;type:varchar(255)"`
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	UpdatedAt        time.Time `gorm:"autoCreateTime"`

	UserIDAsAdmin uint  `gorm:"column:user_id_as_admin"`
	OngkirID      *uint `gorm:"column:ongkir_id"`

	User               User                 `gorm:"foreignKey:UserIDAsAdmin"`
	OngkosKirim        OngkosKirim          `gorm:"foreignKey:OngkirID"`
	ItemPesananSelesai []ItemPesananSelesai `gorm:"foreignKey:RiwayatPesananID"`
}

func (u *RiwayatPesanan) TableName() string {
	return "RiwayatPesanan"
}
