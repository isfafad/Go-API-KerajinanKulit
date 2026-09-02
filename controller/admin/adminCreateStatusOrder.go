package admin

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

//func AdminCreateStatusOrder(c echo.Context) error {
//	adminID := c.Get("user_id").(uint)
//
//	orderIDStr := c.Param("order_id")
//	if orderIDStr == "" {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Order ID is required"))
//	}
//
//	orderID, err := strconv.Atoi(orderIDStr)
//	if err != nil {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid order ID, must be a number"))
//	}
//
//	var orderReq DTO.AdminCreateStatusOrderRequest
//	if err := c.Bind(&orderReq); err != nil {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request order"))
//	}
//
//	// Pastikan keranjang milik user ini
//	var pesanan models.Pesanan
//	if err := config.DB.Where("id = ?", orderID).First(&pesanan).Error; err != nil {
//		if errors.Is(err, gorm.ErrRecordNotFound) {
//			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Order not found"))
//		}
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load Order"))
//	}
//
//	// Ambil semua item di keranjang
//	var orderItems []models.ItemPesanan
//	if err := config.DB.Where("pesanan_id = ?", pesanan.ID).Preload("Produk").Find(&orderItems).Error; err != nil {
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load order items"))
//	}
//
//	if len(orderItems) == 0 {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Order is empty"))
//	}
//
//
//	// Buat item pesanan
//	var itemPesananList []models.ItemPesanan
//	for _, item := range pesanan.ItemPesanan {
//		itemCreateOrder = append(itemCreateOrder, models.ItemPesananSelesai{
//			TotalHarga  : itemPesananList,
//			Jumlah      int       `gorm:"not null"`
//			HargaSatuan int64     `gorm:"not null"`
//			Subtotal    int64     `gorm:"not null"`
//			CreatedAt   time.Time `gorm:"autoCreateTime"`
//			UpdatedAt   time.Time `gorm:"autoUpdateTime"`
//
//			RiwayatPesananID uint `gorm:"column:riwayat_pesanan_id"`
//			ProdukID         uint `gorm:"column:produk_id"`
//		})
//	}
//
//	// Simpan semua ItemPesanan
//	if len(itemPesananList) > 0 {
//		if err := config.DB.CreateInBatches(itemPesananList, 100).Error; err != nil {
//			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to save order items"))
//		}
//	}
//
//	// SELALU BUAT PESANAN BARU SAAT CHECKOUT
//	riwayatPesanan := models.RiwayatPesanan{
//		TotalBarang:      pesanan.TotalBarang,
//		TotalOngkir:      pesanan.TotalOngkir,
//		TotalBayar:       pesanan.TotalBayar,
//		MetodePembayaran: pesanan.MetodePembayaran,
//		BuktiTransfer:    pesanan.BuktiTransfer,
//		Status:           "Diterima",
//		NoResi:           pesanan.NoResi,
//		FotoResi:         pesanan.FotoResi,
//		UserIDAsAdmin:    adminID,
//		UserIDAsUser:     pesanan.UserID,
//		OngkirID:         pesanan.OngkirID,
//		ItemPesananSelesai:
//	}
//
//	if err := config.DB.Create(&riwayatPesanan).Error; err != nil {
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to change status order"))
//	}
//
//}

// Ada Satu order yang masuk seperti ini
//func AdminCreateStatusOrder(c echo.Context) error {
//	adminID := c.Get("user_id").(uint)
//
//	orderIDStr := c.Param("order_id")
//	if orderIDStr == "" {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Order ID is required"))
//	}
//
//	orderID, err := strconv.Atoi(orderIDStr)
//	if err != nil {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid order ID, must be a number"))
//	}
//
//	var statusOrderReq DTO.AdminCreateStatusOrderRequest
//	if err := c.Bind(&statusOrderReq); err != nil {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
//	}
//
//	// Mulai transaksi
//	tx := config.DB.Begin()
//	if tx.Error != nil {
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to start transaction"))
//	}
//	defer func() {
//		if r := recover(); r != nil {
//			tx.Rollback()
//		}
//	}()
//
//	// Ambil pesanan
//	var pesanan models.Pesanan
//	if err := tx.Preload("ItemPesanan.Produk").Where("id = ?", orderID).First(&pesanan).Error; err != nil {
//		tx.Rollback()
//		if errors.Is(err, gorm.ErrRecordNotFound) {
//			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Order not found"))
//		}
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load order"))
//	}
//
//	if len(pesanan.ItemPesanan) == 0 {
//		tx.Rollback()
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Order is empty"))
//	}
//
//	var newStatus string
//	switch statusOrderReq.Status {
//	case "Gagal":
//		newStatus = "Gagal"
//	case "Diterima":
//		newStatus = "Diterima"
//	default:
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Status tidak valid. Harus 'Gagal' atau 'Diterima'"))
//	}
//
//	// Buat RiwayatPesanan
//	riwayatPesanan := models.RiwayatPesanan{
//		TotalBarang:      pesanan.TotalBarang,
//		TotalOngkir:      pesanan.TotalOngkir,
//		TotalBayar:       pesanan.TotalBayar,
//		MetodePembayaran: pesanan.MetodePembayaran,
//		BuktiTransfer:    pesanan.BuktiTransfer,
//		Status:           newStatus,
//		NoResi:           pesanan.NoResi,
//		FotoResi:         pesanan.FotoResi,
//		UserIDAsAdmin:    adminID,
//		UserIDAsUser:     pesanan.UserID,
//		OngkirID:         pesanan.OngkirID,
//		PesananID:        pesanan.ID,
//	}
//
//	// Simpan riwayat pesanan
//	if err := tx.Create(&riwayatPesanan).Error; err != nil {
//		tx.Rollback()
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create order history"))
//	}
//
//	// Konversi ItemPesanan → ItemPesananSelesai
//	var itemPesananSelesaiList []models.ItemPesananSelesai
//	for _, item := range pesanan.ItemPesanan {
//		itemPesananSelesaiList = append(itemPesananSelesaiList, models.ItemPesananSelesai{
//			Jumlah:           item.Jumlah,
//			HargaSatuan:      item.HargaSatuan,
//			Subtotal:         item.Subtotal,
//			RiwayatPesananID: riwayatPesanan.ID,
//			ProdukID:         item.ProdukID,
//		})
//	}
//
//	// Simpan item selesai
//	if len(itemPesananSelesaiList) > 0 {
//		if err := tx.CreateInBatches(itemPesananSelesaiList, 100).Error; err != nil {
//			tx.Rollback()
//			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to save completed order items"))
//		}
//	}
//
//	// HAPUS item pesanan lama
//	if err := tx.Where("pesanan_id = ?", pesanan.ID).Delete(&models.ItemPesanan{}).Error; err != nil {
//		tx.Rollback()
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to delete old order items"))
//	}
//
//	// UPDATE status pesanan jadi "moved_to_history"
//	pesanan.Status = "moved_to_history"
//	if err := tx.Save(&pesanan).Error; err != nil {
//		tx.Rollback()
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update order status"))
//	}
//
//	// Commit transaksi
//	if err := tx.Commit().Error; err != nil {
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to commit transaction"))
//	}
//
//	return c.JSON(http.StatusOK, utils.SuccessResponse("Order status updated and moved to history", map[string]interface{}{
//		"riwayat_id": riwayatPesanan.ID,
//	}))
//}

func AdminCreateStatusOrder(c echo.Context) error {
	adminID := c.Get("user_id").(uint)

	orderIDStr := c.Param("order_id")
	if orderIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Order ID is required"))
	}

	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid order ID, must be a number"))
	}

	var statusOrderReq DTO.AdminCreateStatusOrderRequest
	if err := c.Bind(&statusOrderReq); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	newStatus := statusOrderReq.Status
	if newStatus != "Diterima" && newStatus != "scp " {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Status tidak valid. Harus 'Gagal' atau 'Diterima'"))
	}

	tx := config.DB.Begin()
	if tx.Error != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to start transaction"))
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var pesanan models.Pesanan
	if err := tx.Preload("ItemPesanan").Where("id = ?", orderID).First(&pesanan).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Order not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load order"))
	}

	// Buat riwayat untuk SEMUA status akhir
	riwayatPesanan := models.RiwayatPesanan{
		PesananID:        pesanan.ID,
		TotalBarang:      pesanan.TotalBarang,
		TotalOngkir:      pesanan.TotalOngkir,
		TotalBayar:       pesanan.TotalBayar,
		MetodePembayaran: pesanan.MetodePembayaran,
		BuktiTransfer:    pesanan.BuktiTransfer,
		Status:           newStatus,
		NoResi:           pesanan.NoResi,
		FotoResi:         pesanan.FotoResi,
		UserIDAsAdmin:    adminID,
		UserIDAsUser:     pesanan.UserID,
		OngkirID:         pesanan.OngkirID,
	}

	if err := tx.Create(&riwayatPesanan).Error; err != nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create order history"))
	}

	// Hanya pindahkan item ke ItemPesananSelesai jika DITERIMA
	if newStatus == "Diterima" {
		var itemSelesaiList []models.ItemPesananSelesai
		for _, item := range pesanan.ItemPesanan {
			itemSelesaiList = append(itemSelesaiList, models.ItemPesananSelesai{
				RiwayatPesananID: riwayatPesanan.ID,
				ProdukID:         item.ProdukID,
				Jumlah:           item.Jumlah,
				HargaSatuan:      item.HargaSatuan,
				Subtotal:         item.Subtotal,
			})
		}

		if len(itemSelesaiList) > 0 {
			if err := tx.CreateInBatches(itemSelesaiList, 100).Error; err != nil {
				tx.Rollback()
				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to save completed items"))
			}
		}
	}

	// Update status pesanan asli
	pesanan.Status = newStatus
	if err := tx.Save(&pesanan).Error; err != nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update order status"))
	}

	if err := tx.Commit().Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to commit transaction"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Order status updated", map[string]interface{}{
		"riwayat_id": riwayatPesanan.ID,
		"status":     newStatus,
	}))
}
