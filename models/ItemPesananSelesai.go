package models

import "time"

type ItemPesananSelesai struct {
	ID          uint      `gorm:"primaryKey"`
	Jumlah      uint      `gorm:"not null"`
	HargaSatuan int64     `gorm:"not null"`
	Subtotal    int64     `gorm:"not null"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`

	RiwayatPesananID uint `gorm:"column:riwayat_pesanan_id"`
	ProdukID         uint `gorm:"column:produk_id"`

	RiwayatPesanan RiwayatPesanan `gorm:"foreignKey:RiwayatPesananID"`
	Produk         Produk         `gorm:"foreignKey:ProdukID"`
}

func (u *ItemPesananSelesai) TableName() string {
	return "ItemPesananSelesai"
}
