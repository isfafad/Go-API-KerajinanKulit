package models

import (
	"gorm.io/gorm"
	"time"
)

type Produk struct {
	ID            uint           `gorm:"primaryKey"`
	Nama          string         `gorm:"not null"`
	Deskripsi     string         `gorm:"type:text"`
	StokTotal     int32          `gorm:"column:stok_total"`
	StokReserved  int32          `gorm:"column:stok_reserved"`
	StokAvailable int32          `gorm:"column:stok_available"`
	BeratGram     int            `gorm:"column:berat_gram"`
	Gambar        string         `gorm:"type:varchar(255)"`
	Harga         int64          `gorm:"column:harga"`
	CreatedAt     time.Time      `gorm:"autoCreateTime"`
	UpdatedAt     time.Time      `gorm:"autoCreateTime"`
	DeletedAt     gorm.DeletedAt `gorm:"index"`

	KategoriID uint `gorm:"column:kategori_id"`

	Kategori Kategori `gorm:"foreignKey:KategoriID"`
}

func (u *Produk) TableName() string {
	return "Produk"
}
