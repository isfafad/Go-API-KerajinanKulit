package web

type AdminAddOrUpdateProductRequest struct {
	Nama       string `json:"nama" form:"nama"`
	Deskripsi  string `json:"deskripsi" form:"deskripsi"`
	Stok       int32  `json:"stok" form:"stok"`
	BeratGram  uint   `json:"berat_gram" form:"berat_gram"`
	Gambar     string `json:"gambar" form:"gambar"`
	Harga      int64  `json:"harga" form:"harga"`
	KategoriID uint   `json:"kategori_id" form:"kategori_id"`
}

type AdminAddOrUpdateProductResponse struct {
	Nama       string `json:"nama" form:"nama"`
	Harga      int64  `json:"harga" form:"harga"`
	Stok       int32  `json:"stok" form:"stok"`
	KategoriID uint   `json:"kategori_id" form:"kategori_id"`
}
