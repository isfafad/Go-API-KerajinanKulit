package kerajinan_kulit

import (
	"gorm.io/gorm"
	"time"
)

type Produk struct {
	ID         uint   `gorm:"primaryKey"`
	Nama       string `gorm:"not null"`
	Deskripsi  string `gorm:"type:text"`
	Stok       int32  `gorm:"default:1"`
	BeratGram  uint   `gorm:"column:berat_gram"`
	Gambar     string `gorm:"type:varchar(255)"`
	Harga      int64  `gorm:"column:harga"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
	KategoriID uint           `gorm:"foreignKey:KategoriID"`
	Kategori   Kategori
}

func (u *Produk) TableName() string {
	return "Produk"
}
