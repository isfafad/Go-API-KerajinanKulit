package models

import "time"

type ItemPesanan struct {
	ID          uint      `gorm:"primaryKey"`
	Jumlah      int       `gorm:"not null"`
	HargaSatuan int64     `gorm:"not null"`
	Subtotal    int64     `gorm:"not null"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`

	PesananID uint `gorm:"column:pesanan_id"`
	ProdukID  uint `gorm:"column:produk_id"`

	Pesanan Pesanan `gorm:"foreignKey:PesananID;constraint:OnDelete:CASCADE"`
	Produk  Produk  `gorm:"foreignKey:ProdukID"`
}

func (u *ItemPesanan) TableName() string {
	return "ItemPesanan"
}
