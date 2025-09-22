package models

import "time"

type OngkosKirim struct {
	ID            uint      `gorm:"primaryKey"`
	TotalBiaya    int64     `gorm:"column:total_biaya"`  // dalam sen
	HargaProduk   int64     `gorm:"column:harga_produk"` // dalam sen
	Provinsi      string    `gorm:"column:provinsi"`
	Kota          string    `gorm:"column:kota"`
	AlamatLengkap string    `gorm:"column:alamat_lengkap;type:text"`
	CreatedAt     time.Time `gorm:"autoCreateTime"`
	UpdatedAt     time.Time `gorm:"autoCreateTime"`
	UserID        uint      `gorm:"column:user_id"`
	KeranjangID   uint      `gorm:"column:keranjang_id"`
	User          User      `gorm:"foreignKey:UserID"`
	Keranjang     Keranjang `gorm:"foreignKey:KeranjangID"`
}

func (u *Kategori) OngkosKirim() string {
	return "OngkosKirim"
}
