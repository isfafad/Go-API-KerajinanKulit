package controller

import (
	"app/config"
	"app/models"
	"app/models/web"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
)

func AdminAddProduct(c echo.Context) error {
	var addProductRequest web.AdminAddOrUpdateProductRequest

	if err := c.Bind(&addProductRequest); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	produkDB := &models.Produk{
		Nama:       addProductRequest.Nama,
		Deskripsi:  addProductRequest.Deskripsi,
		Stok:       addProductRequest.Stok,
		BeratGram:  addProductRequest.BeratGram,
		Gambar:     addProductRequest.Gambar,
		Harga:      addProductRequest.Harga,
		KategoriID: addProductRequest.KategoriID,
	}

	if err := config.DB.Create(&produkDB).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to add data product"))
	}

	response := web.AdminAddOrUpdateProductResponse{
		Nama:       produkDB.Nama,
		Harga:      produkDB.Harga,
		Stok:       produkDB.Stok,
		KategoriID: produkDB.KategoriID,
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Product Added successfully", response))
}
