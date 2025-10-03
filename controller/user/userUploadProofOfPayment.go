package user

import (
	"app/config"
	"app/models"
	"app/utils"
	"fmt"
	"github.com/labstack/echo/v4"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

func UserUploadProofOfPayment(c echo.Context) error {
	orderID, _ := strconv.ParseUint(c.FormValue("order_id"), 10, 64)

	// Ambil file dari request
	file, err := c.FormFile("bukti_transfer")
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("No file uploaded"))
	}

	// Simpan file ke storage (misalnya: local, S3, dll)
	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to open file"))
	}
	defer src.Close()

	// Buat nama file unik
	filename := fmt.Sprintf("proof_%d_%s", orderID, file.Filename)
	dst, err := os.Create(filepath.Join("uploads", filename))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to save file"))
	}
	defer dst.Close()

	// Copy file
	if _, err = io.Copy(dst, src); err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to copy file"))
	}

	// Update pesanan di database
	var pesanan models.Pesanan
	if err := config.DB.Where("id = ?", orderID).First(&pesanan).Error; err != nil {
		return c.JSON(http.StatusNotFound, utils.ErrorResponse("Order not found"))
	}

	pesanan.BuktiTransfer = filename // simpan nama file ke kolom bukti_transfer
	if err := config.DB.Save(&pesanan).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update order"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Proof uploaded successfully", map[string]interface{}{
		"order_id": orderID,
		"file_url": "/uploads/" + filename,
	}))
}
