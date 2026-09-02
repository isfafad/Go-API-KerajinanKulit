package DTO

type UserRegisterRequest struct {
	Username string  `json:"username" form:"username"`
	FullName *string `json:"fullname" form:"fullname"`
	Email    string  `json:"email" form:"email"`
	Password string  `json:"password" form:"password"`
	NoHP     *string `json:"no_hp" form:"no_hp"`
}

type LoginRequest struct {
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
}

type UserChangePasswordRequest struct {
	OldPassword     string `json:"old_password" form:"old_password" validate:"required,min=6"`
	NewPassword     string `json:"new_password" form:"new_password" validate:"required,min=6"`
	ConfirmPassword string `json:"confirm_password" form:"confirm_password" validate:"required,min=6"`
}

type UserAddOrUpdateCartItemRequest struct {
	ProductID uint `json:"product_id" form:"product_id" validate:"required"`
	Quantity  int  `json:"quantity" form:"quantity" validate:"required,min=1"`
}

type UserAddShippingRequest struct {
	BiayaOngkir   int64  `json:"biaya_ongkir" form:"biaya_ongkir"`
	Provinsi      string `json:"provinsi" form:"provinsi"`
	Kota          string `json:"kota" form:"kota"`
	Kurir         string `json:"kurir" form:"kurir"`
	AlamatLengkap string `json:"alamat_lengkap" form:"alamat_lengkap"`
}

type ChatMessage struct {
	Message string `json:"message" form:"message"`
}

type UserEditProfile struct {
	Username string `json:"username" form:"username"`
	FullName string `json:"fullname" form:"fullname"`
	Email    string `json:"email" form:"email"`
	NoHP     string `json:"no_hp" form:"no_hp"`
}
