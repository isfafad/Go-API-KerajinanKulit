package models

import "time"

type ItemPesananSelesai struct {
	ID          uint      `gorm:"primaryKey"`
	TotalHarga  int64     `gorm:"column:total_harga"`
	Jumlah      int       `gorm:"not null"`
	HargaSatuan int64     `gorm:"not null"`
	Subtotal    int64     `gorm:"not null"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`

	RiwayatPesananID uint `gorm:"column:riwayat_pesanan_id"`
	ProdukID         uint `gorm:"column:produk_id"`
	UserIDAsUser     uint `gorm:"column:user_id_as_user"`
	UserIDAsAdmin    uint `gorm:"column:user_id_as_admin"`

	RiwayatPesanan RiwayatPesanan `gorm:"foreignKey:RiwayatPesananID"`
	UserPembeli    User           `gorm:"foreignKey:UserIDAsUser"`
	UserAdmin      User           `gorm:"foreignKey:UserIDAsAdmin"`
}

func (u *ItemPesananSelesai) TableName() string {
	return "ItemPesananSelesai"
}
