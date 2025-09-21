package kerajinan_kulit

type Kategori struct {
	ID   uint `gorm:"primarykey"`
	Nama string
}

func (u *Kategori) TableName() string {
	return "Kategori"
}
