package DTO

import "time"

type UserLoginResponse struct {
	Id    uint   `json:"id"`
	Email string `json:"email"`
	Token string `json:"token"`
}

type UserRegisterResponse struct {
	Email    string `json:"email"`
	Username string `json:"username"`
}

type UserProfileResponse struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
	NoHP     string `json:"no_hp"`
	Password string `json:"password"`
}
type UserGetAllProductsResponse struct {
	ID         uint   `json:"id"`
	Nama       string `json:"nama"`
	Gambar     string `json:"gambar"`
	Harga      int64  `json:"harga"`
	Stok       int    `json:"stok"`
	KategoriId uint   `json:"kategori_id"`
}

// DTO utama untuk response keranjang
type UserGetCartResponse struct {
	ID             uint               `json:"id"`
	UserID         uint               `json:"user_id"`
	TotalSementara int64              `json:"total_sementara"`
	JumlahBerat    int                `json:"jumlah_berat"`
	Items          []CartItemResponse `json:"items"`
}

// DTO untuk Item Keranjang dalam response
type CartItemResponse struct {
	ID          uint                `json:"id"`
	ProdukID    uint                `json:"produk_id"`
	JumlahItem  int                 `json:"jumlah_item"`
	KeranjangID uint                `json:"keranjang_id"`
	Produk      CartProductResponse `json:"produk"`
}

// DTO untuk Produk dalam response keranjang
type CartProductResponse struct {
	ID        uint   `json:"id"`
	Nama      string `json:"nama"`
	Harga     int64  `json:"harga"`
	BeratGram int    `json:"berat_gram"`
	Gambar    string `json:"gambar"`
	Stok      int    `json:"stok"`
}

type UserShippingResponse struct {
	ID                          uint         `json:"id"`
	UserID                      uint         `json:"user_id"`
	Provinsi                    string       `json:"provinsi"`
	Kota                        string       `json:"kota"`
	Kurir                       string       `json:"kurir"`
	AlamatLengkap               string       `json:"alamat_lengkap"`
	TotalBiaya                  int64        `json:"total_biaya"`
	BiayaOngkir                 int64        `json:"biaya_ongkir"`
	TotalWeightAndTemporaryCost TWTCResponse `json:"keranjang"`
}

type TWTCResponse struct {
	ID             uint  `json:"id"`
	TotalSementara int64 `json:"total_sementara"`
	JumlahBerat    int   `json:"jumlah_berat"`
}

type UserAllOrdersResponse struct {
	ID               uint                `json:"id"`
	Date             string              `json:"date"`
	Name             string              `json:"name"`
	NoHp             string              `json:"no_hp"`
	MetodePembayaran string              `json:"metode_pembayaran"`
	TotalOngkir      int64               `json:"total_ongkir"`
	TotalBayar       int64               `json:"total_bayar"`
	Status           string              `json:"status"`
	Alamat           string              `json:"alamat"`
	ItemPesanan      []ItemOrderResponse `json:"item_pesanan"`
}

type ItemOrderResponse struct {
	Name        string `json:"name"`
	Jumlah      int    `json:"jumlah"`
	HargaSatuan int64  `json:"harga_satuan"`
}

type UserOrderForProofResponse struct {
	Tanggal       string `json:"tanggal"`
	Fullname      string `json:"fullname"`
	TotalHarga    int64  `json:"total_bayar"`
	BuktiTransfer string `json:"bukti_transfer"`
}

type RecommendationResponse struct {
	TargetProductID int                  `json:"target_product_id"`
	Recommendations []RecommendationItem `json:"recommendations"`
}

type RecommendationItem struct {
	ProductID  int     `json:"product_id"`
	Nama       string  `json:"nama"`
	Gambar     string  `json:"gambar"`
	Harga      int64   `json:"harga"`
	Similarity float64 `json:"similarity"`
}

type ChatSenderInfo struct {
	ID       uint   `json:"id"`
	Username string `json:"username,omitempty"`
	FullName string `json:"full_name,omitempty"`
	Email    string `json:"email,omitempty"`
}

type ChatMessageResponse struct {
	ID        uint           `json:"id"`
	Content   string         `json:"content"`
	CreatedAt time.Time      `json:"created_at"`
	Sender    ChatSenderInfo `json:"sender"`
	Receiver  ChatSenderInfo `json:"receiver"`
}

type LivechatMessage struct {
	Message string `json:"message" form:"message"`
}

type LivechatMessageResponse struct {
	ID        uint           `json:"id"`
	Content   string         `json:"content"`
	CreatedAt time.Time      `json:"created_at"`
	Sender    ChatSenderInfo `json:"sender"`
}

type UserReceiptShippingResponse struct {
	Tanggal    string `json:"tanggal"`
	Fullname   string `json:"fullname"`
	TotalHarga int64  `json:"total_bayar"`
	FotoResi   string `json:"foto_resi"`
	NoResi     string `json:"no_resi"`
}

type UserEditProfileResponse struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Fullname string `json:"fullname"`
	NoHp     string `json:"no_hp"`
}
