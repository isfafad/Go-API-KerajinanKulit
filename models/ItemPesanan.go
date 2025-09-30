package models

import "time"

type ItemPesanan struct {
	ID               uint      `gorm:"primaryKey"`
	MetodePembayaran string    `gorm:"type:varchar(20);not null;default:'belumditentukan'"`
	TotalHarga       int64     `gorm:"column:total_harga"`
	BuktiTransfer    string    `gorm:"column:bukti_transfer;type:varchar(255)"`
	Status           string    `gorm:"type:varchar(20);not null;default:'pending'"`
	NoResi           string    `gorm:"column:no_resi;type:varchar(100)"`
	FotoResi         string    `gorm:"column:foto_resi;type:varchar(255)"`
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime"`

	PesananID   uint  `gorm:"foreignKey:PesananID"`
	KeranjangID uint  `gorm:"foreignKey:KeranjangID"`
	OngkirID    *uint `gorm:"foreignKey:OngkirID"`

	Pesanan     Pesanan     `gorm:"foreignKey:PesananID"`
	Keranjang   Keranjang   `gorm:"foreignKey:KeranjangID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	OngkosKirim OngkosKirim `gorm:"foreignKey:OngkirID"`
}

func (u *ItemPesanan) TableName() string {
	return "ItemPesanan"
}
