package controller

import (
	"app/config"
	"app/models"
	"app/models/web"
	"app/utils"
	"errors"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
)

func AdminUpdateProduct(c echo.Context) error {
	// Ambil ID produk dari parameter URL
	productID := c.Param("id")
	if productID == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Product ID is required"))
	}

	var updateProductRequest web.AdminAddOrUpdateProductRequest

	if err := c.Bind(&updateProductRequest); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	// Cari produk berdasarkan ID
	var produkDB models.Produk
	if err := config.DB.First(&produkDB, "id = ?", productID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Product not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to retrieve product"))
	}

	// Update hanya field yang disediakan
	// menggunakan map untuk partial update
	updates := make(map[string]interface{})

	if updateProductRequest.Nama != "" {
		updates["nama"] = updateProductRequest.Nama
	}
	if updateProductRequest.Deskripsi != "" {
		updates["deskripsi"] = updateProductRequest.Deskripsi
	}
	if updateProductRequest.Stok != 0 {
		updates["stok"] = updateProductRequest.Stok
	}
	if updateProductRequest.BeratGram != 0 {
		updates["berat_gram"] = updateProductRequest.BeratGram
	}
	if updateProductRequest.Gambar != "" {
		updates["gambar"] = updateProductRequest.Gambar
	}
	if updateProductRequest.Harga != 0 {
		updates["harga"] = updateProductRequest.Harga
	}
	if updateProductRequest.KategoriID != 0 {
		updates["kategori_id"] = updateProductRequest.KategoriID
	}

	if len(updates) == 0 {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("No fields to update"))
	}

	// Lakukan update
	if err := config.DB.Model(&produkDB).Updates(updates).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update product"))
	}

	// Refresh data dari database (opsional, jika ingin mengembalikan data terbaru)
	if err := config.DB.First(&produkDB, produkDB.ID).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to fetch updated product"))
	}

	response := web.AdminAddOrUpdateProductResponse{
		Nama:       produkDB.Nama,
		Harga:      produkDB.Harga,
		Stok:       produkDB.Stok,
		KategoriID: produkDB.KategoriID,
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Product updated successfully", response))
}
