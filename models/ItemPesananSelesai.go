package models

import "time"

type ItemPesananSelesai struct {
	ID               uint      `gorm:"primaryKey"`
	MetodePembayaran string    `gorm:"type:varchar(20);not null;default:'belumditentukan'"`
	TotalHarga       int64     `gorm:"column:total_harga"`
	BuktiTransfer    string    `gorm:"column:bukti_transfer;type:varchar(255)"`
	Status           string    `gorm:"type:varchar(20);not null;default:'pending'"`
	JumlahTransaksi  string    `gorm:"column:jumlah_transaksi;type:text"`
	NoResi           string    `gorm:"column:no_resi;type:varchar(100)"`
	FotoResi         string    `gorm:"column:foto_resi;type:varchar(255)"`
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime"`

	KeranjangID      uint `gorm:"column:keran	jang_id"`
	RiwayatPesananID uint `gorm:"column:riwayat_pesanan_id"`
	OngkirID         uint `gorm:"column:ongkir_id"`
	PesananID        uint `gorm:"column:pesanan_id"`
	UserIDAsUser     uint `gorm:"column:user_id_as_user"`
	UserIDAsAdmin    uint `gorm:"column:user_id_as_admin"`

	RiwayatPesanan RiwayatPesanan `gorm:"foreignKey:RiwayatPesananID"`
	Keranjang      Keranjang      `gorm:"foreignKey:KeranjangID"`
	OngkosKirim    OngkosKirim    `gorm:"foreignKey:OngkirID"`
	Pesanan        Pesanan        `gorm:"foreignKey:PesananID"`
	UserPembeli    User           `gorm:"foreignKey:UserIDAsUser"`
	UserAdmin      User           `gorm:"foreignKey:UserIDAsAdmin"`
}

func (u *ItemPesananSelesai) TableName() string {
	return "ItemPesananSelesai"
}
