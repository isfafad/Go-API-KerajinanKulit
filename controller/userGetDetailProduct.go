package controller

import (
	"app/config"
	"app/models"
	"app/utils"
	"errors"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
	"strconv"
)

func UserGetDetailProduct(c echo.Context) error {
	idStr := c.Param("id")
	if idStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Product ID is required"))
	}

	productID, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid product ID, Product ID must be a number"))
	}

	var produkDB models.Produk
	if err := config.DB.First(&produkDB, "id = ?", productID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Product not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to retrieve product"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Successfully retrieved product data", produkDB))
}
