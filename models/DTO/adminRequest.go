package DTO

type AdminAddOrUpdateProductRequest struct {
	Nama       string `json:"nama" form:"nama"`
	Deskripsi  string `json:"deskripsi" form:"deskripsi"`
	Stok       int    `json:"stok" form:"stok"`
	BeratGram  int    `json:"berat_gram" form:"berat_gram"`
	Gambar     string `json:"gambar" form:"gambar"`
	Harga      int64  `json:"harga" form:"harga"`
	KategoriID uint   `json:"kategori_id" form:"kategori_id"`
}

type AdminCreateStatusOrderRequest struct {
	Status string `json:"status" form:"status"`
}
