package models

import "time"

type ItemPesanan struct {
	ID               uint        `gorm:"primaryKey"`
	MetodePembayaran string      `gorm:"type:varchar(20);not null;default:'belumditentukan'"`
	TotalHarga       int64       `gorm:"column:total_harga"`
	BuktiTransfer    string      `gorm:"column:bukti_transfer;type:varchar(255)"`
	Status           string      `gorm:"type:varchar(20);not null;default:'pending'"`
	JumlahTransaksi  string      `gorm:"column:jumlah_transaksi"`
	CreatedAt        time.Time   `gorm:"autoCreateTime"`
	UpdatedAt        time.Time   `gorm:"autoUpdateTime"`
	PesananID        uint        `gorm:"foreignKey:PesananID"`
	KeranjangID      uint        `gorm:"foreignKey:KeranjangID"`
	OngkirID         uint        `gorm:"foreignKey:OngkirID"`
	UserIDAsAdmin    uint        `gorm:"column:user_id_as_admin"`
	Pesanan          Pesanan     `gorm:"foreignKey:PesananID"`
	User             User        `gorm:"foreignKey:UserIDAsAdmin;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Keranjang        Keranjang   `gorm:"foreignKey:KeranjangID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	OngkosKirim      OngkosKirim `gorm:"foreignKey:OngkirID"`
}

func (u *Pesanan) TableName() string {
	return "Pesanan"
}
