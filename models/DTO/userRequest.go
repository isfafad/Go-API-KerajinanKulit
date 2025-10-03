package DTO

type UserRegisterRequest struct {
	Username string `json:"username" form:"username"`
	FullName string `json:"fullname" form:"fullname"`
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
	NoHP     string `json:"no_hp" form:"no_hp"`
}

type LoginRequest struct {
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
}

type UserChangePasswordRequest struct {
	OldPassword     string `json:"old_password" validate:"required,min=6"`
	NewPassword     string `json:"new_password" validate:"required,min=6"`
	ConfirmPassword string `json:"confirm_password" validate:"required,min=6"`
}

type UserAddOrUpdateCartItemRequest struct {
	ProductID int  `json:"product_id" validate:"required"`
	Quantity  uint `json:"quantity" validate:"required,min=1"`
}

type UserAddShippingRequest struct {
	BiayaOngkir   int64  `json:"biaya_ongkir"`
	Provinsi      string `json:"provinsi"`
	Kota          string `json:"kota"`
	Kurir         string `json:"kurir"`
	AlamatLengkap string `json:"alamat_lengkap"`
}
