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

func AdminGetIncomingAllOrder(c echo.Context) error {

	var all_pesanan []models.Pesanan
	if err := config.DB.Preload("User").Preload("ItemPesanan.Produk").Preload("OngkosKirim").Where("status != ?", "moved_to_history").Find(&all_pesanan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("No order found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load orders"))
	}

	// Buat slice untuk menampung semua response
	var responses []DTO.AdminGetIncomingAllOrdersResponse

	for _, pesanan := range all_pesanan {
		// Buat slice untuk item pesanan
		var itemResponses []DTO.ItemIncomingOrderResponse

		// Loop melalui setiap item pesanan
		for _, item := range pesanan.ItemPesanan {
			itemResponses = append(itemResponses, DTO.ItemIncomingOrderResponse{
				Name:        item.Produk.Nama,
				Jumlah:      item.Jumlah,
				HargaSatuan: item.HargaSatuan,
			})
		}

		// Buat response untuk pesanan ini
		response := DTO.AdminGetIncomingAllOrdersResponse{
			ID:               pesanan.ID,
			Date:             pesanan.CreatedAt.Format("02-01-2006"),
			Name:             utils.StringValue(pesanan.User.FullName),
			NoHp:             utils.StringValue(pesanan.User.NoHP),
			MetodePembayaran: pesanan.MetodePembayaran,
			TotalOngkir:      pesanan.TotalOngkir,
			TotalBayar:       pesanan.TotalBayar,
			Alamat:           pesanan.OngkosKirim.AlamatLengkap,
			Status:           pesanan.Status,
			ItemPesanan:      itemResponses,
		}

		// Tambahkan response ke slice
		responses = append(responses, response)
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Orders retrieved successfully", responses))
}
