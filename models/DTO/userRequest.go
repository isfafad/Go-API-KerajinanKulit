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
