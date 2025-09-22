package models

import "time"

type ItemKeranjang struct {
	ID          uint      `gorm:"primaryKey"`
	NamaProduk  string    `gorm:"column:nama_produk"`
	HargaProduk int64     `gorm:"column:harga_produk"` // dalam sen
	BeratGram   int       `gorm:"column:berat_gram"`
	JumlahItem  int       `gorm:"column:jumlah_item"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoCreateTime"`
	KeranjangID uint      `gorm:"column:keranjang_id"`
	ProdukID    uint      `gorm:"column:produk_id"`
	Keranjang   Keranjang `gorm:"foreignKey:KeranjangID"`
	Produk      Produk    `gorm:"foreignKey:ProdukID"`
}

func (u *ItemKeranjang) TableName() string {
	return "ItemKeranjang"
}
