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

type AdminGetIncomingAllOrdersResponse struct {
	ID               uint                        `json:"id"`
	Date             string                      `json:"date"`
	Name             string                      `json:"name"`
	NoHp             string                      `json:"no_hp"`
	MetodePembayaran string                      `json:"metode_pembayaran"`
	TotalOngkir      int64                       `json:"total_ongkir"`
	TotalBayar       int64                       `json:"total_bayar"`
	Alamat           string                      `json:"alamat"`
	ItemPesanan      []ItemIncomingOrderResponse `json:"item_pesanan"`
}

type ItemIncomingOrderResponse struct {
	Name        string `json:"name"`
	Jumlah      uint   `json:"jumlah"`
	HargaSatuan int64  `json:"harga_satuan"`
}

type AdminOrderForProofResponse struct {
	Tanggal       string `json:"tanggal"`
	Fullname      string `json:"fullname"`
	TotalHarga    int64  `json:"total_bayar"`
	BuktiTransfer string `json:"bukti_transfer"`
}
