package DTO

type UserLoginResponse struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

type UserRegisterResponse struct {
	Email    string `json:"email"`
	Username string `json:"username"`
}

type UserGetAllProductsResponse struct {
	Nama   string `json:"nama"`
	Gambar string `json:"gambar"`
	Harga  int64  `json:"harga"`
}
