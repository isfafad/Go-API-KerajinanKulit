package kerajinan_kulit

import "time"

type Keranjang struct {
	ID             uint   `gorm:"primaryKey"`
	TotalSementara string `gorm:"column:total_sementara"`
	JumlahBerat    string `gorm:"column:jumlah_berat"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	UserID         uint `gorm:"foreignKey:UserID"`
	User           User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Items          []ItemKeranjang
}

func (u *Keranjang) TableName() string {
	return "Keranjang"
}
