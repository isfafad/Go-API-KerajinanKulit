package user

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
)

//func UserGetAllOrder(c echo.Context) error {
//	userID := c.Get("user_id").(uint)
//
//	var all_pesanan []models.Pesanan
//	if err := config.DB.Preload("ItemPesanan.Produk").Where("user_id = ?", userID).Find(&all_pesanan).Error; err != nil {
//		if errors.Is(err, gorm.ErrRecordNotFound) {
//			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Order not found"))
//			}
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load cart"))
//	}
//
//	var items []models.ItemPesanan
//	for _, item := range all_pesanan {
//		response:= DTO.UserAllOrdersResponse{
//			ID:          item.ID,
//			Date:    item.CreatedAt,
//			Name: item.User.Name,
//			NoHp: item.User.NoHp,
//			MetodePembayaran: item.MetodePembayaran,
//			TotalOngkir: item.TotalOngkir,
//			TotalBayar: item.TotalBayar,
//			ItemPesanan : for _, item := range item.Items {
//				itemOrder.Items = append(itemOrder.Items, DTO.ItemPesananOrderResponse{
//				Name : item.Produk.Nama,
//				Jumlah : item.Jumlah,
//				HargaSatuan: item.HargaSatuan,
//				}
//			}
//		}
//	}
//	return c.JSON(http.StatusOK, utils.SuccessResponse("Product Added successfully", response))
//
//}

func UserGetAllOrder(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var all_pesanan []models.Pesanan
	if err := config.DB.Preload("User").Preload("ItemPesanan.Produk").Preload("OngkosKirim").Where("user_id = ?", userID).Where("status != ?", "moved_to_history").Find(&all_pesanan).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load order"))
	}
	//Catatan: gorm.ErrRecordNotFound tidak akan pernah muncul dari Find() — karena Find() mengembalikan slice kosong (bukan error) jika tidak ada data. Error hanya muncul jika ada masalah koneksi/query.

	// Buat slice untuk menampung semua response
	var responses []DTO.UserAllOrdersResponse

	for _, pesanan := range all_pesanan {
		// Buat slice untuk item pesanan
		var itemResponses []DTO.ItemOrderResponse

		// Loop melalui setiap item pesanan
		for _, item := range pesanan.ItemPesanan {
			itemResponses = append(itemResponses, DTO.ItemOrderResponse{
				Name:        item.Produk.Nama,
				Jumlah:      item.Jumlah,
				HargaSatuan: item.HargaSatuan,
			})
		}

		// Buat response untuk pesanan ini
		response := DTO.UserAllOrdersResponse{
			ID:               pesanan.ID,
			Date:             pesanan.CreatedAt.Format("02-01-2006"),
			Name:             utils.StringValue(pesanan.User.FullName),
			NoHp:             utils.StringValue(pesanan.User.NoHP),
			MetodePembayaran: pesanan.MetodePembayaran,
			TotalOngkir:      pesanan.TotalOngkir,
			TotalBayar:       pesanan.TotalBayar,
			Status:           pesanan.Status,
			Alamat:           pesanan.OngkosKirim.AlamatLengkap,
			ItemPesanan:      itemResponses,
		}

		// Tambahkan response ke slice
		responses = append(responses, response)
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Orders retrieved successfully", responses))
}
