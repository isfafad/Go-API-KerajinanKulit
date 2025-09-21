package kerajinan_kulit

import "time"

type Pesanan struct {
	ID               uint      `gorm:"primaryKey"`
	MetodePembayaran string    `gorm:"column:metode_pembayaran;type:enum('transfer','gopay','dana','ovo')"`
	TotalHarga       int64     `gorm:"column:total_harga"` // dalam sen
	BuktiTransfer    string    `gorm:"column:bukti_transfer;type:varchar(255)"`
	Status           string    `gorm:"column:status;type:enum('pending','proses','selesai','dibatalkan')"`
	JumlahTransaksi  string    `gorm:"column:jumlah_transaksi;type:text"`
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	UpdatedAt        time.Time
	KeranjangID      uint      `gorm:"foreignKey:KeranjangID"`
	PesananUserID    uint      `gorm:"foreignKey:PesananUserID"`
	OngkirID         uint      `gorm:"foreignKey:OngkirID"`
	UserIDAsAdmin    uint      `gorm:"column:user_id as admin;foreignKey:UserIDAsAdmin"`
	User             User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Keranjang        Keranjang `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	PesananUser      PesananUser
	OngkosKirim      OngkosKirim
	RiwayatPesanan   RiwayatPesanan
}

func (u *Pesanan) TableName() string {
	return "Pesanan"
}
