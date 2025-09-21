package kerajinan_kulit

import "time"

type PesananSelesai struct {
	ID               uint      `gorm:"primaryKey"`
	MetodePembayaran string    `gorm:"column:metode_pembayaran;type:enum('transfer','gopay','dana','ovo')"`
	TotalHarga       int64     `gorm:"column:total_harga"` // dalam sen
	BuktiTransfer    string    `gorm:"column:bukti_transfer;type:varchar(255)"`
	Status           string    `gorm:"column:status;type:enum('pending','proses','selesai','dibatalkan')"`
	JumlahTransaksi  string    `gorm:"column:jumlah_transaksi;type:text"`
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	UpdatedAt        time.Time
	KeranjangID      uint `gorm:"foreignKey:KeranjangID"`
	RiwayatPesananID uint `gorm:"foreignKey:RiwayatPesananID"`
	OngkirID         uint `gorm:"foreignKey:OngkirID"`
	PesananID        uint `gorm:"foreignKey:PesananID"`
	UserIDAsUser     uint `gorm:"column:user_id as user;foreignKey:UserIDAsUser"`
	UserIDAsAdmin    uint `gorm:"column:user_id as admin;foreignKey:UserIDAsAdmin"`
	Keranjang        Keranjang
	RiwayatPesanan   RiwayatPesanan
	OngkosKirim      OngkosKirim
	Pesanan          Pesanan
	User             User
}

func (u *PesananSelesai) TableName() string {
	return "PesananSelesai"
}
