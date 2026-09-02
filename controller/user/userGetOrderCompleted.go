package user

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
)

func UserGetOrderCompleted(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var all_riwayat []models.RiwayatPesanan
	if err := config.DB.Preload("UserCustomer").Preload("ItemPesananSelesai.Produk").Preload("OngkosKirim").Where("user_id_as_user = ?", userID).Where("status = ? OR status = ?", "Diterima", "Gagal").Find(&all_riwayat).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load history order"))
	}
	//Catatan: gorm.ErrRecordNotFound tidak akan pernah muncul dari Find() — karena Find() mengembalikan slice kosong (bukan error) jika tidak ada data. Error hanya muncul jika ada masalah koneksi/query.

	// Buat slice untuk menampung semua response
	var responses []DTO.UserAllOrdersResponse

	for _, riwayat_pesanan := range all_riwayat {
		// Buat slice untuk item pesanan
		var itemResponses []DTO.ItemOrderResponse

		// Loop melalui setiap item pesanan
		for _, item := range riwayat_pesanan.ItemPesananSelesai {
			itemResponses = append(itemResponses, DTO.ItemOrderResponse{
				Name:        item.Produk.Nama,
				Jumlah:      item.Jumlah,
				HargaSatuan: item.HargaSatuan,
			})
		}

		// Buat response untuk pesanan ini
		response := DTO.UserAllOrdersResponse{
			ID:               riwayat_pesanan.ID,
			Date:             riwayat_pesanan.CreatedAt.Format("02-01-2006"),
			Name:             utils.StringValue(riwayat_pesanan.UserCustomer.FullName),
			NoHp:             utils.StringValue(riwayat_pesanan.UserCustomer.NoHP),
			MetodePembayaran: riwayat_pesanan.MetodePembayaran,
			TotalOngkir:      riwayat_pesanan.TotalOngkir,
			TotalBayar:       riwayat_pesanan.TotalBayar,
			Status:           riwayat_pesanan.Status,
			Alamat:           riwayat_pesanan.OngkosKirim.AlamatLengkap,
			ItemPesanan:      itemResponses,
		}

		// Tambahkan response ke slice
		responses = append(responses, response)
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("History retrieved successfully", responses))
}
