package models

import "time"

type ItemPesananSelesai struct {
	ID               uint           `gorm:"primaryKey"`
	MetodePembayaran string         `gorm:"type:varchar(20);not null;default:'belumditentukan'"`
	TotalHarga       int64          `gorm:"column:total_harga"`
	BuktiTransfer    string         `gorm:"column:bukti_transfer;type:varchar(255)"`
	Status           string         `gorm:"type:varchar(20);not null;default:'pending'"`
	JumlahTransaksi  string         `gorm:"column:jumlah_transaksi;type:text"`
	CreatedAt        time.Time      `gorm:"autoCreateTime"`
	UpdatedAt        time.Time      `gorm:"autoCreateTime"`
	KeranjangID      uint           `gorm:"column:keranjang_id"`
	RiwayatPesananID uint           `gorm:"column:riwayat_pesanan_id"`
	OngkirID         uint           `gorm:"column:ongkir_id"`
	PesananID        uint           `gorm:"column:pesanan_id"`
	UserIDAsUser     uint           `gorm:"column:user_id_as_user"`
	UserIDAsAdmin    uint           `gorm:"column:user_id_as_admin"`
	RiwayatPesanan   RiwayatPesanan `gorm:"foreignKey:RiwayatPesananID"`
	Keranjang        Keranjang      `gorm:"foreignKey:KeranjangID"`
	OngkosKirim      OngkosKirim    `gorm:"foreignKey:OngkirID"`
	ItemPesanan      ItemPesanan    `gorm:"foreignKey:PesananID"`
	UserPembeli      User           `gorm:"foreignKey:UserIDAsUser"`
	UserAdmin        User           `gorm:"foreignKey:UserIDAsAdmin"`
}

func (u *ItemPesananSelesai) TableName() string {
	return "ItemPesananSelesai"
}
