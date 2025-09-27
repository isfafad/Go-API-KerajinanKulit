package models

type PesananUser struct {
	JumlahPesanan int       `gorm:"column:jumlah_pesanan"`
	ID            uint      `gorm:"primaryKey"`
	UserID        uint      `gorm:"column:user_id"`
	User          User      `gorm:"foreignKey:UserID"`
	Pesanan       []Pesanan `gorm:"foreignKey:PesananID"`
}

func (u *PesananUser) TableName() string {
	return "PesananUser"
}
