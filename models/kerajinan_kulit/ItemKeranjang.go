package kerajinan_kulit

import "time"

type ItemKeranjang struct {
	ID          uint   `gorm:"primaryKey"`
	NamaProduk  string `gorm:"column:nama_produk"`
	HargaProduk int64  `gorm:"column:harga_produk"` // dalam sen
	BeratGram   int    `gorm:"column:berat_gram"`
	JumlahItem  int    `gorm:"column:jumlah_item"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	KeranjangID uint `gorm:"foreignKey:KeranjangID"`
	ProdukID    uint `gorm:"foreignKey:ProdukID"`
	Keranjang   Keranjang
	Produk      Produk
}

func (u *ItemKeranjang) TableName() string {
	return "ItemKeranjang"
}
