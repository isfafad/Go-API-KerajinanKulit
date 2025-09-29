package models

type Pesanan struct {
	JumlahPesanan int           `gorm:"column:jumlah_pesanan"`
	ID            uint          `gorm:"primaryKey"`
	UserID        uint          `gorm:"column:user_id"`
	User          User          `gorm:"foreignKey:UserID"`
	ItemPesanan   []ItemPesanan `gorm:"foreignKey:PesananID"`
}

func (u *ItemPesanan) TableName() string {
	return "ItemPesanan"
}
