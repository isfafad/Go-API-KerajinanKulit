package DTO

type AdminLoginResponse struct {
	Id    uint   `json:"id"`
	Email string `json:"email"`
	Token string `json:"token"`
}

type AdminAddOrUpdateProductResponse struct {
	Nama       string `json:"nama" form:"nama"`
	Harga      int64  `json:"harga" form:"harga"`
	Stok       int    `json:"stok" form:"stok"`
	Gambar     string `json:"gambar" form:"gambar"`
	KategoriID uint   `json:"kategori_id" form:"kategori_id"`
}

type AdminGetAllProductsResponse struct {
	ID         uint   `json:"id"`
	Nama       string `json:"nama"`
	Gambar     string `json:"gambar"`
	Harga      int64  `json:"harga"`
	Stok       int    `json:"stok"`
	KategoriId uint   `json:"kategori_id"`
}

type AdminGetUpdateProductResponse struct {
	Nama       string `json:"nama"`
	Deskripsi  string `json:"deskripsi"`
	Stok       int    `json:"stok"`
	BeratGram  int    `json:"berat_gram"`
	Gambar     string `json:"gambar"`
	Harga      int64  `json:"harga"`
	KategoriID uint   `json:"kategori_id"`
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
	Status           string                      `json:"status"`
	ItemPesanan      []ItemIncomingOrderResponse `json:"item_pesanan"`
}

type ItemIncomingOrderResponse struct {
	Name        string `json:"name"`
	Jumlah      int    `json:"jumlah"`
	HargaSatuan int64  `json:"harga_satuan"`
}

type AdminOrderForProofResponse struct {
	Tanggal       string `json:"tanggal"`
	Fullname      string `json:"fullname"`
	TotalHarga    int64  `json:"total_bayar"`
	BuktiTransfer string `json:"bukti_transfer"`
}

type AdminOrderGiveResponse struct {
	ID       uint   `json:"id"`
	Tanggal  string `json:"tanggal"`
	Fullname string `json:"fullname"`
	Status   string `json:"status"`
}

type AdminGetHistoryOrderResponse struct {
	ID                 uint                       `json:"id"`
	IDPesanan          uint                       `json:"id_pesanan"`
	Date               string                     `json:"date"`
	Name               string                     `json:"name"`
	NoHp               string                     `json:"no_hp"`
	MetodePembayaran   string                     `json:"metode_pembayaran"`
	TotalOngkir        int64                      `json:"total_ongkir"`
	TotalBayar         int64                      `json:"total_bayar"`
	TotalBarang        int64                      `json:"total_barang"`
	Alamat             string                     `json:"alamat"`
	Status             string                     `json:"status"`
	Time               string                     `json:"created_at"`
	ItemPesananSelesai []ItemHistoryOrderResponse `json:"item_pesanan_selesai"`
}

type ItemHistoryOrderResponse struct {
	Name        string `json:"name"`
	Jumlah      int    `json:"jumlah"`
	HargaSatuan int64  `json:"harga_satuan"`
}

type AdminReceiptShippingResponse struct {
	IDPesanan uint   `json:"id_pesanan"`
	Tanggal   string `json:"tanggal"`
	Fullname  string `json:"fullname"`
	NomorResi string `json:"no_resi"`
	FotoResi  string `json:"foto_resi"`
}
