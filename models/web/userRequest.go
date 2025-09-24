package web

type UserRegisterRequest struct {
	Username string `json:"username" form:"username"`
	FullName string `json:"fullname" form:"fullname"`
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
	NoHP     string `json:"no_hp" form:"no_hp"`
}

type UserRegisterResponse struct {
	Email    string `json:"email"`
	Username string `json:"username"`
}

type LoginRequest struct {
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
}
