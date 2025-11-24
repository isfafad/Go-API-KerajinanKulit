package user

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
)

func UserGetFilterCategoryProduct(c echo.Context) error {
	// Mengambil semua stok darah dari database
	var produk []DTO.UserGetAllProductsResponse

	categoryIDStr := c.Param("category_id")
	if categoryIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Category ID is required"))
	}

	categoryID, err := strconv.Atoi(categoryIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid category ID, must be a number"))
	}

	if err := config.DB.Model(&models.Produk{}).Where("kategori_id = ?", categoryID).
		Select("id, nama, gambar, harga, stok, kategori_id").
		Find(&produk).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to retrieve product data"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Successfully retrieved product data", produk))
}
