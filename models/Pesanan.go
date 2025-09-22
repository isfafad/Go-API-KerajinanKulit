package models

import "time"

type Pesanan struct {
	ID               uint        `gorm:"primaryKey"`
	MetodePembayaran string      `gorm:"type:varchar(20);not null;default:'belumditentukan'"`
	TotalHarga       int64       `gorm:"column:total_harga"`
	BuktiTransfer    string      `gorm:"column:bukti_transfer;type:varchar(255)"`
	Status           string      `gorm:"type:varchar(20);not null;default:'pending'"`
	JumlahTransaksi  string      `gorm:"column:jumlah_transaksi"`
	CreatedAt        time.Time   `gorm:"autoCreateTime"`
	UpdatedAt        time.Time   `gorm:"autoCreateTime"`
	KeranjangID      uint        `gorm:"foreignKey:KeranjangID"`
	PesananUserID    uint        `gorm:"foreignKey:PesananUserID"`
	OngkirID         uint        `gorm:"foreignKey:OngkirID"`
	UserIDAsAdmin    uint        `gorm:"column:user_id_as_admin"`
	User             User        `gorm:"foreignKey:UserIDAsAdmin;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Keranjang        Keranjang   `gorm:"foreignKey:KeranjangID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	PesananUser      PesananUser `gorm:"foreignKey:PesananUserID"`
	OngkosKirim      OngkosKirim `gorm:"foreignKey:OngkirID"`
}

func (u *Pesanan) TableName() string {
	return "Pesanan"
}
