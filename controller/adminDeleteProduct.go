package controller

import (
	"app/config"
	"app/models"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
)

func AdminDeleteProduct(c echo.Context) error {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid product ID"))
	}

	// Hapus data produk dari database berdasarkan ID
	if err := config.DB.Unscoped().Where("id = ?", productID).Delete(&models.Produk{}).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to delete product"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Product has been deleted", nil))
}
