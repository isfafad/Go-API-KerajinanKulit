package models

type Pesanan struct {
	ID            uint          `gorm:"primaryKey"`
	JumlahPesanan int           `gorm:"column:jumlah_pesanan"`
	UserID        uint          `gorm:"column:user_id"`
	User          User          `gorm:"foreignKey:UserID"`
	ItemPesanan   []ItemPesanan `gorm:"foreignKey:PesananID"`
}

func (u *Pesanan) TableName() string {
	return "Pesanan"
}
