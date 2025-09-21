package kerajinan_kulit

import "time"

type OngkosKirim struct {
	ID            uint   `gorm:"primaryKey"`
	TotalBiaya    int64  `gorm:"column:total_biaya"`  // dalam sen
	HargaProduk   int64  `gorm:"column:harga_produk"` // dalam sen
	Provinsi      string `gorm:"column:provinsi"`
	Kota          string `gorm:"column:kota"`
	AlamatLengkap string `gorm:"column:alamat_lengkap;type:text"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	UserID        uint `gorm:"foreignKey:UserID"`
	KeranjangID   uint `gorm:"foreignKey:KeranjangID"`
	User          User
	Keranjang     Keranjang
}

func (u *Kategori) OngkosKirim() string {
	return "OngkosKirim"
}
