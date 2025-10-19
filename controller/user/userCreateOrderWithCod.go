package user

import (
	"app/config"
	"app/models"
	"app/utils"
	"errors"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"log"
	"net/http"
	"strconv"
)

//func UserPostCod(c echo.Context) error {
//	userID := c.Get("user_id").(uint)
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
//				UserID:           userID,
//				OngkirID:         nil,
//				TotalBarang:      0,
//				TotalOngkir:      0,
//				TotalBayar:       0,
//				MetodePembayaran: "cod",
//				Status:           "proses",
//				BuktiTransfer:    "",
//				NoResi:           "",
//				FotoResi:         "",
//			}
//			if err := config.DB.Create(&pesanan).Error; err != nil {
//				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create order"))
//			}
//		} else {
//			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error while loading order"))
//		}
//	}
//
//	// Total harga di ItemPesanan = harga item + ongkir
//	totalItemPrice := keranjang.TotalSementara
//
//	// Cari ItemPesanan berdasarkan kombinasi unik: pesanan_id, keranjang_id, ongkir_id
//	var item models.ItemPesanan
//	err = config.DB.Where("pesanan_id = ? AND keranjang_id = ?", pesanan.ID, keranjangID).First(&item).Error
//	if err != nil {
//		if errors.Is(err, gorm.ErrRecordNotFound) {
//			for _, cartItem := range item {
//				config.DB.Create(&ItemPesanan{
//					PesananID:   pesanan.ID,
//					ProdukID:    cartItem.ProdukID,
//					Jumlah:      cartItem.JumlahItem,
//					HargaSatuan: cartItem.Produk.Harga,
//					Subtotal:    int64(cartItem.JumlahItem) * cartItem.Produk.Harga,
//				})
//			}
//			if err := config.DB.Create(&item).Error; err != nil {
//				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to add order item"))
//			}
//		} else {
//			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error while loading order item"))
//		}
//	} else {
//		// Jika sudah ada, update total harga (misal: jika ongkir berubah)
//		item.TotalHarga = totalItemPrice
//		if err := config.DB.Save(&item).Error; err != nil {
//			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update order item"))
//		}
//	}
//
//	// Karena satu pesanan bisa punya banyak item, kita hitung ulang jumlah item
//
//	//Mereset Item Keranjang menjadi kosong
//	if err := config.DB.Where("keranjang_id = ?", keranjang.ID).Delete(&models.ItemKeranjang{}).Error; err != nil {
//		log.Printf("Warning: failed to clear cart items after checkout: %v", err)
//	}
//	keranjang.TotalSementara = 0
//	keranjang.JumlahBerat = 0
//	config.DB.Save(&keranjang)
//
//	return c.JSON(http.StatusOK, utils.SuccessResponse("Successfully added cod to order", nil))
//}

func UserCreateOrderWithCod(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	keranjangIDStr := c.Param("keranjang_id")
	if keranjangIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Keranjang ID is required"))
	}

	keranjangID, err := strconv.Atoi(keranjangIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid keranjang ID, must be a number"))
	}

	// Transaction
	tx := config.DB.Begin()
	if tx.Error != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Transaction failed"))
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Pastikan keranjang milik user ini
	var keranjang models.Keranjang
	if err := tx.Where("id = ? AND user_id = ?", keranjangID, userID).First(&keranjang).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Keranjang not found or not owned by you"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load keranjang"))
	}

	// Ambil semua item di keranjang
	var cartItems []models.ItemKeranjang
	if err := tx.Where("keranjang_id = ?", keranjang.ID).Find(&cartItems).Error; err != nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load cart items"))
	}

	if len(cartItems) == 0 {
		tx.Rollback()
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Cart is empty"))
	}

	// SELALU BUAT PESANAN BARU SAAT CHECKOUT
	pesanan := models.Pesanan{
		UserID:           userID,
		OngkirID:         nil,
		MetodePembayaran: "cod",
		Status:           "menunggu_pertemuan_janji",
		TotalBarang:      0,
		TotalOngkir:      0,
		TotalBayar:       0,
	}

	if err := tx.Create(&pesanan).Error; err != nil {
		tx.Rollback()
		log.Printf("ERROR CREATE PESANAN: %v", err)
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create order"))
	}

	// Buat item pesanan
	var totalBarang int64
	var itemPesananList []models.ItemPesanan

	// Proses setiap item
	for _, cartItem := range cartItems {
		// LOCK produk ini untuk update agar menghindari race condition
		var produk models.Produk
		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where("id = ?", cartItem.ProdukID).
			First(&produk).Error; err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Product not found"))
			}
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load product"))
		}

		// Validasi stok
		if produk.Stok < int(cartItem.JumlahItem) {
			tx.Rollback()
			return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Insufficient stock for product: "+produk.Nama))
		}

		//Kurangi stok
		produk.Stok -= int(cartItem.JumlahItem)
		if err := tx.Save(&produk).Error; err != nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update stock"))
		}

		subtotal := int64(cartItem.JumlahItem) * produk.Harga
		totalBarang += subtotal

		itemPesananList = append(itemPesananList, models.ItemPesanan{
			PesananID:   pesanan.ID,
			ProdukID:    cartItem.ProdukID,
			Jumlah:      cartItem.JumlahItem,
			HargaSatuan: produk.Harga,
			Subtotal:    subtotal,
		})
	}
	// Simpan semua ItemPesanan
	if len(itemPesananList) > 0 {
		if err := tx.CreateInBatches(itemPesananList, 100).Error; err != nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to save order items"))
		}
	}

	// Update total pesanan, karena COD maka ongkir = 0
	pesanan.TotalBarang = totalBarang
	pesanan.TotalBayar = totalBarang
	if err := tx.Save(&pesanan).Error; err != nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update order total"))
	}

	// Kosongkan keranjang
	if err := tx.Where("keranjang_id = ?", keranjang.ID).Delete(&models.ItemKeranjang{}).Error; err != nil {
		tx.Rollback()
		log.Printf("Warning: failed to clear cart items: %v", err)
	}
	keranjang.TotalSementara = 0
	keranjang.JumlahBerat = 0
	tx.Save(&keranjang)

	if err := tx.Commit().Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to commit transaction"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("COD order created successfully", map[string]interface{}{
		"order_id": pesanan.ID,
	}))
}
