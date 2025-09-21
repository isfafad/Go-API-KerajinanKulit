package kerajinan_kulit

type PesananUser struct {
	JumlahPesanan int  `gorm:"column:jumlah_pesanan"`
	ID            uint `gorm:"primaryKey"`
	UserID        uint `gorm:"foreignKey:UserID"`
	User          User
}

func (u *PesananUser) TableName() string {
	return "PesananUser"
}
