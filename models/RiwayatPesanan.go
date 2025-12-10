package models

import "time"

type RiwayatPesanan struct {
	ID               uint      `gorm:"primaryKey"`
	TotalBarang      int64     `gorm:"column:total_barang"`
	TotalOngkir      int64     `gorm:"column:total_ongkir"`
	TotalBayar       int64     `gorm:"column:total_bayar"`
	MetodePembayaran string    `gorm:"type:varchar(255);not null;default:'belumditentukan'"`
	BuktiTransfer    string    `gorm:"column:bukti_transfer;type:varchar(255)"`
	Status           string    `gorm:"type:varchar(255);not null;default:'pending'"`
	NoResi           *string   `gorm:"column:no_resi;type:varchar(255);null"`
	FotoResi         *string   `gorm:"column:foto_resi;type:varchar(255);null"`
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	UpdatedAt        time.Time `gorm:"autoCreateTime"`

	UserIDAsAdmin uint  `gorm:"column:user_id_as_admin"`
	UserIDAsUser  uint  `gorm:"column:user_id_as_user"`
	OngkirID      *uint `gorm:"column:ongkir_id"`
	PesananID     uint  `gorm:"column:pesanan_id;not null"`

	UserCustomer       User                 `gorm:"foreignKey:UserIDAsUser;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	UserAdmin          User                 `gorm:"foreignKey:UserIDAsAdmin;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	OngkosKirim        OngkosKirim          `gorm:"foreignKey:OngkirID"`
	ItemPesananSelesai []ItemPesananSelesai `gorm:"foreignKey:RiwayatPesananID"`
}

func (u *RiwayatPesanan) TableName() string {
	return "RiwayatPesanan"
}
