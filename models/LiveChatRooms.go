package models

type LivechatRooms struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"type:varchar(255)"`
}

func (u *LivechatRooms) TableName() string {
	return "LivechatRooms"
}
