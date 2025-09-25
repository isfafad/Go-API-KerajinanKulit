package DTO

type AdminLoginResponse struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

type AdminAddOrUpdateProductResponse struct {
	Nama       string `json:"nama" form:"nama"`
	Harga      int64  `json:"harga" form:"harga"`
	Stok       int32  `json:"stok" form:"stok"`
	KategoriID uint   `json:"kategori_id" form:"kategori_id"`
}

type AdminGetAllProductsResponse struct {
	Nama   string `json:"nama"`
	Gambar string `json:"gambar"`
	Harga  int64  `json:"harga"`
}
