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
)

func AdminGetHistoryOrder(c echo.Context) error {
	var all_riwayat []models.RiwayatPesanan
	if err := config.DB.Preload("UserCustomer").Preload("ItemPesananSelesai.Produk").Preload("OngkosKirim").Find(&all_riwayat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("No order found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load orders"))
	}

	// Buat slice untuk menampung semua response
	var responses []DTO.AdminGetHistoryOrderResponse

	for _, riwayat := range all_riwayat {
		// Buat slice untuk item pesanan
		var itemResponses []DTO.ItemHistoryOrderResponse

		// Loop melalui setiap item pesanan
		for _, item := range riwayat.ItemPesananSelesai {
			itemResponses = append(itemResponses, DTO.ItemHistoryOrderResponse{
				Name:        item.Produk.Nama,
				Jumlah:      item.Jumlah,
				HargaSatuan: item.HargaSatuan,
			})
		}

		// Buat response untuk pesanan ini
		response := DTO.AdminGetHistoryOrderResponse{
			ID:                 riwayat.ID,
			IDPesanan:          riwayat.PesananID,
			Date:               riwayat.CreatedAt.Format("02-01-2006"),
			Name:               utils.StringValue(riwayat.UserCustomer.FullName),
			NoHp:               utils.StringValue(riwayat.UserCustomer.NoHP),
			MetodePembayaran:   riwayat.MetodePembayaran,
			TotalOngkir:        riwayat.TotalOngkir,
			TotalBayar:         riwayat.TotalBayar,
			TotalBarang:        riwayat.TotalBarang,
			Alamat:             riwayat.OngkosKirim.AlamatLengkap,
			Status:             riwayat.Status,
			ItemPesananSelesai: itemResponses,
		}

		// Tambahkan response ke slice
		responses = append(responses, response)
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Orders retrieved successfully", responses))
}
