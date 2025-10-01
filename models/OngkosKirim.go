package models

import "time"

type OngkosKirim struct {
	ID            uint      `gorm:"primaryKey"`
	BiayaOngkir   int64     `gorm:"column:biaya_ongkir"`
	Provinsi      string    `gorm:"column:provinsi"`
	Kota          string    `gorm:"column:kota"`
	Kurir         string    `gorm:"column:kurir"`
	AlamatLengkap string    `gorm:"column:alamat_lengkap;type:text"`
	CreatedAt     time.Time `gorm:"autoCreateTime"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime"`

	UserID uint `gorm:"column:user_id"`

	User User `gorm:"foreignKey:UserID"`
}

func (OngkosKirim) TableName() string {
	return "OngkosKirim"
}
