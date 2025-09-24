package controller

import (
	"app/config"
	"app/models"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
)

func AdminGetAllProduct(c echo.Context) error {
	// Mengambil semua stok darah dari database
	var produk []models.Produk

	if err := config.DB.Preload("Kategori").Find(&produk).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to retrieve product data"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Successfully retrieved product data", produk))
}
