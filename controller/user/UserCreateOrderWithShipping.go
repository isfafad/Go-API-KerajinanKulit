package user

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"errors"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
	"strconv"
)

//func UserPostShipping(c echo.Context) error {
//	userID := c.Get("user_id").(uint)
//	var shippingReq DTO.UserAddShippingRequest
//
//	if err := c.Bind(&shippingReq); err != nil {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
//	}
//
//	// Validasi input
//	if shippingReq.BiayaOngkir <= 0 {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Biaya ongkir harus lebih dari 0"))
//	}
//	if shippingReq.Provinsi == "" || shippingReq.Kota == "" || shippingReq.Kurir == "" || shippingReq.AlamatLengkap == "" {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Semua field alamat dan kurir wajib diisi"))
//	}
//
//	keranjangIDStr := c.Param("keranjang_id")
//	if keranjangIDStr == "" {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Keranjang ID is required"))
//	}
//
//	keranjangID, err := strconv.Atoi(keranjangIDStr)
//	if err != nil {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid keranjang ID, must be a number"))
//	}
//
//	// Pastikan keranjang milik user ini
//	var keranjang models.Keranjang
//	if err := config.DB.Where("id = ? AND user_id = ?", keranjangID, userID).First(&keranjang).Error; err != nil {
//		if errors.Is(err, gorm.ErrRecordNotFound) {
//			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Keranjang not found or not owned by you"))
//		}
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load keranjang"))
//	}
//
//	// Cari atau buat Pesanan untuk user ini
//	var pesanan models.Pesanan
//	if err := config.DB.Where("user_id = ?", userID).First(&pesanan).Error; err != nil {
//		if errors.Is(err, gorm.ErrRecordNotFound) {
//			// Buat pesanan baru
//			pesanan = models.Pesanan{
//				UserID:        userID,
//				JumlahPesanan: 1,
//			}
//			if err := config.DB.Create(&pesanan).Error; err != nil {
//				log.Printf("Gagal membuat ItemPesanan: %v", err)
//				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create order"))
//			}
//		} else {
//			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error while loading order"))
//		}
//	}
//
//	// Cari OngkosKirim berdasarkan keranjang_id dan user_id
//	var ongkosKirim models.OngkosKirim
//	err = config.DB.Where("keranjang_id = ? AND user_id = ?", keranjangID, userID).First(&ongkosKirim).Error
//	if err != nil {
//		if errors.Is(err, gorm.ErrRecordNotFound) {
//			ongkosKirim = models.OngkosKirim{
//				UserID:        userID,
//				KeranjangID:   uint(keranjangID),
//				BiayaOngkir:   shippingReq.BiayaOngkir,
//				Provinsi:      shippingReq.Provinsi,
//				Kota:          shippingReq.Kota,
//				Kurir:         shippingReq.Kurir,
//				AlamatLengkap: shippingReq.AlamatLengkap,
//				TotalBiaya:    shippingReq.BiayaOngkir, // default: hanya ongkir dulu, nanti ditambah item
//			}
//			if err := config.DB.Create(&ongkosKirim).Error; err != nil {
//				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create shipping cost"))
//			}
//		} else {
//			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load shipping cost"))
//		}
//	}
//
//	// Total harga di ItemPesanan = harga item + ongkir
//	totalItemPrice := keranjang.TotalSementara
//	totalHarga := totalItemPrice + ongkosKirim.BiayaOngkir
//
//	// Cari ItemPesanan berdasarkan kombinasi unik: pesanan_id, keranjang_id, ongkir_id
//	var item models.ItemPesanan
//	err = config.DB.Where("pesanan_id = ? AND keranjang_id = ? AND ongkir_id = ?", pesanan.ID, keranjangID, ongkosKirim.ID).First(&item).Error
//	if err != nil {
//		if errors.Is(err, gorm.ErrRecordNotFound) {
//			// Buat item pesanan baru
//			item = models.ItemPesanan{
//				PesananID:        pesanan.ID,
//				KeranjangID:      keranjang.ID,
//				OngkirID:         &ongkosKirim.ID,
//				MetodePembayaran: "paket",
//				TotalHarga:       totalHarga,
//				BuktiTransfer:    "",
//				Status:           "proses",
//				NoResi:           "",
//				FotoResi:         "",
//			}
//			if err := config.DB.Create(&item).Error; err != nil {
//				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to add order item"))
//			}
//		} else {
//			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error while loading order item"))
//		}
//	} else {
//		// Jika sudah ada, update total harga (misal: jika ongkir berubah)
//		item.TotalHarga = totalHarga
//		if err := config.DB.Save(&item).Error; err != nil {
//			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update order item"))
//		}
//	}
//
//	// Karena satu pesanan bisa punya banyak item, kita hitung ulang jumlah item
//	var itemCount int64
//	config.DB.Model(&models.ItemPesanan{}).Where("pesanan_id = ?", pesanan.ID).Count(&itemCount)
//	pesanan.JumlahPesanan = int(itemCount)
//	if err := config.DB.Save(&pesanan).Error; err != nil {
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update order count"))
//	}
//
//	//Mereset Item Keranjang menjadi kosong
//	if err := config.DB.Where("keranjang_id = ?", keranjang.ID).Delete(&models.ItemKeranjang{}).Error; err != nil {
//		log.Printf("Warning: failed to clear cart items after checkout: %v", err)
//	}
//	keranjang.TotalSementara = 0
//	keranjang.JumlahBerat = 0
//	config.DB.Save(&keranjang)
//
//	return c.JSON(http.StatusOK, utils.SuccessResponse("Successfully added shipping to order", map[string]interface{}{
//		"item_pesanan_id": item.ID,
//		"total_harga":     totalHarga,
//		"pesanan_id":      pesanan.ID,
//	}))
//}

func UserCreateOrderWithShipping(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	// Bind request body
	var shippingReq DTO.UserAddShippingRequest
	if err := c.Bind(&shippingReq); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	if shippingReq.BiayaOngkir <= 0 {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Biaya ongkir harus lebih dari 0"))
	}
	if shippingReq.AlamatLengkap == "" || shippingReq.Kota == "" || shippingReq.Provinsi == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Alamat pengiriman tidak lengkap"))
	}

	keranjangIDStr := c.Param("keranjang_id")
	if keranjangIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Keranjang ID is required"))
	}

	keranjangID, err := strconv.Atoi(keranjangIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid keranjang ID, must be a number"))
	}

	// Pastikan keranjang milik user
	var keranjang models.Keranjang
	if err := config.DB.Where("id = ? AND user_id = ?", keranjangID, userID).First(&keranjang).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Keranjang not found or not owned by you"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load keranjang"))
	}

	// Ambil semua item keranjang
	var cartItems []models.ItemKeranjang
	if err := config.DB.Where("keranjang_id = ?", keranjang.ID).Preload("Produk").Find(&cartItems).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load cart items"))
	}
	if len(cartItems) == 0 {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Cart is empty"))
	}

	// Buat entri ongkos kirim (per pesanan, bukan per user)
	ongkosKirim := models.OngkosKirim{
		UserID:        userID,
		BiayaOngkir:   shippingReq.BiayaOngkir,
		Provinsi:      shippingReq.Provinsi,
		Kota:          shippingReq.Kota,
		Kurir:         shippingReq.Kurir,
		AlamatLengkap: shippingReq.AlamatLengkap,
	}
	if err := config.DB.Create(&ongkosKirim).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to save shipping info"))
	}

	// Hitung total barang
	var totalBarang int64
	for _, item := range cartItems {
		totalBarang += int64(item.JumlahItem) * item.Produk.Harga
	}

	// Buat pesanan
	pesanan := models.Pesanan{
		UserID:           userID,
		OngkirID:         &ongkosKirim.ID,
		MetodePembayaran: "kirim paket",
		Status:           "proses",
		TotalBarang:      totalBarang,
		TotalOngkir:      shippingReq.BiayaOngkir,
		TotalBayar:       totalBarang + shippingReq.BiayaOngkir,
	}

	if err := config.DB.Create(&pesanan).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create order"))
	}

	// Buat item pesanan
	var itemPesananList []models.ItemPesanan
	for _, cartItem := range cartItems {
		itemPesananList = append(itemPesananList, models.ItemPesanan{
			PesananID:   pesanan.ID,
			ProdukID:    cartItem.ProdukID,
			Jumlah:      cartItem.JumlahItem,
			HargaSatuan: cartItem.Produk.Harga,
			Subtotal:    int64(cartItem.JumlahItem) * cartItem.Produk.Harga,
		})
	}

	if len(itemPesananList) > 0 {
		if err := config.DB.CreateInBatches(itemPesananList, 100).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to save order items"))
		}
	}

	// Kosongkan keranjang
	config.DB.Where("keranjang_id = ?", keranjang.ID).Delete(&models.ItemKeranjang{})
	keranjang.TotalSementara = 0
	keranjang.JumlahBerat = 0
	config.DB.Save(&keranjang)

	return c.JSON(http.StatusOK, utils.SuccessResponse("Order created successfully", map[string]interface{}{
		"order_id": pesanan.ID,
	}))
}
