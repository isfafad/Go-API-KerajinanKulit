package admin

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
)

func AdminGetReceiptOrder(c echo.Context) error {
	historyIDStr := c.Param("history_id")
	if historyIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("History Id is required"))
	}

	historyID, err := strconv.Atoi(historyIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid, History Id must be a number"))
	}

	var history models.RiwayatPesanan
	if err := config.DB.Preload("UserCustomer").Preload("ItemPesananSelesai.Produk").Preload("OngkosKirim").Where("id = ?", historyID).First(&history).Error; err != nil {
		return c.JSON(http.StatusNotFound, utils.ErrorResponse("History order not found"))
	}

	receiptResponse := DTO.AdminGetHistoryOrderResponse{
		ID:                 history.ID,
		Date:               history.CreatedAt.Format("02-01-2006"),
		Name:               utils.StringValue(history.UserCustomer.FullName),
		NoHp:               utils.StringValue(history.UserCustomer.NoHP),
		MetodePembayaran:   history.MetodePembayaran,
		TotalOngkir:        history.TotalOngkir,
		TotalBayar:         history.TotalBayar,
		TotalBarang:        history.TotalBarang,
		Alamat:             history.OngkosKirim.AlamatLengkap,
		ItemPesananSelesai: []DTO.ItemHistoryOrderResponse{},
	}

	for _, item := range history.ItemPesananSelesai {
		receiptResponse.ItemPesananSelesai = append(receiptResponse.ItemPesananSelesai, DTO.ItemHistoryOrderResponse{
			Name:        item.Produk.Nama,
			Jumlah:      item.Jumlah,
			HargaSatuan: item.HargaSatuan,
		})
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("History Order for receipt", receiptResponse))
}
