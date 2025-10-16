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

func AdminGetUpdateProduct(c echo.Context) error {
	idStr := c.Param("id")
	if idStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Product ID is required"))
	}

	productID, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid product ID, Product ID must be a number"))
	}

	var produk models.Produk
	if err := config.DB.Where("id = ?", productID).First(&produk).Error; err != nil {
		return c.JSON(http.StatusNotFound, utils.ErrorResponse("product not found"))
	}

	response := DTO.AdminGetUpdateProductResponse{
		Nama:       produk.Nama,
		Deskripsi:  produk.Deskripsi,
		Stok:       produk.StokTotal,
		BeratGram:  produk.BeratGram,
		Gambar:     produk.Gambar,
		Harga:      produk.Harga,
		KategoriID: produk.KategoriID,
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Get Update Product successful", response))
}
