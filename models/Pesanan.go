package models

import "time"

type Pesanan struct {
	ID               uint      `gorm:"primaryKey"`
	TotalBarang      int64     `gorm:"column:total_barang"`
	TotalOngkir      int64     `gorm:"column:total_ongkir"`
	TotalBayar       int64     `gorm:"column:total_bayar"`
	MetodePembayaran string    `gorm:"type:varchar(255);not null;default:'belumditentukan'"`
	BuktiTransfer    string    `gorm:"column:bukti_transfer;type:varchar(255)"`
	Status           string    `gorm:"type:varchar(255);not null;default:'pending'"`
	NoResi           *string   `gorm:"column:no_resi;type:varchar(255);null"`
	FotoResi         *string   `gorm:"column:foto_resi;type:varchar(255);null"`
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime"`

	OngkirID *uint `gorm:"column:ongkir_id"`
	UserID   uint  `gorm:"column:user_id"`

	User        User          `gorm:"foreignKey:UserID"`
	OngkosKirim OngkosKirim   `gorm:"foreignKey:OngkirID"`
	ItemPesanan []ItemPesanan `gorm:"foreignKey:PesananID"`
}

func (u *Pesanan) TableName() string {
	return "Pesanan"
}
