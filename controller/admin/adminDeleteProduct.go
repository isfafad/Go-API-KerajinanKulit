package admin

import (
	"app/config"
	"app/models"
	"app/utils"
	"github.com/labstack/echo/v4"
	"log"
	"net/http"
	"strconv"
)

func AdminDeleteProduct(c echo.Context) error {
	idStr := c.Param("id")
	if idStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Product ID is required"))
	}

	productID, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid product ID, Product ID must be a number"))
	}

	// Hapus data produk dari database berdasarkan ID
	if err := config.DB.Unscoped().Where("id = ?", productID).Delete(&models.Produk{}).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to delete product"))
	}

	log.Println("Menjalankan sync-tfidf")
	if err := utils.SyncTFIDF(); err != nil {
		log.Printf("Gagal sync TF-IDF saat startup: %v", err)
	} else {
		log.Println("TF-IDF berhasil disinkronkan saat startup")
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Product has been deleted", nil))
}
