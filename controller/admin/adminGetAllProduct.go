package admin

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
)

func AdminGetAllProduct(c echo.Context) error {
	// Mengambil semua produk dari database
	var produk []DTO.AdminGetAllProductsResponse

	if err := config.DB.Model(&models.Produk{}).
		Select("id, nama, gambar, harga, stok, kategori_id").
		Find(&produk).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to retrieve product data"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Successfully retrieved product data", produk))
}
