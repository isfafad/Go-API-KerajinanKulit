package admin

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"fmt"
	"github.com/labstack/echo/v4"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func AdminUploadReceiptShipping(c echo.Context) error {
	var uploadReceiptRequest DTO.AdminUploadReceiptRequest

	if err := c.Bind(&uploadReceiptRequest); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	orderIDStr := c.Param("order_id")
	if orderIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Order ID is required"))
	}

	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid order ID, must be a number"))
	}

	// Ambil file dari form-data dengan key "gambar"
	file, err := c.FormFile("foto_resi")
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Foto wajib diupload"))
	}

	// Validasi ekstensi file
	allowedExtensions := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedExtensions[ext] {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Hanya file jpg, jpeg, png, gif yang diperbolehkan"))
	}

	//Validasi ukuran
	if file.Size > 3*1024*1024 {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Ukuran file maksimal 3MB"))
	}

	// Buat nama file unik (gunakan timestamp + original filename)
	filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), file.Filename)
	uploadPath := filepath.Join("uploads", "receipt", filename)

	// Pastikan folder uploads/products ada
	if err := os.MkdirAll(filepath.Dir(uploadPath), 0755); err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal membuat folder upload"))
	}

	// Buka file untuk ditulis
	dst, err := os.Create(uploadPath)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal menyimpan gambar"))
	}
	defer dst.Close()

	// Buka file upload
	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal membuka file upload"))
	}
	defer src.Close()

	// Copy file
	if _, err = io.Copy(dst, src); err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal menyalin file"))
	}

	// Simpan path relatif ke database
	gambarPath := filepath.ToSlash(filepath.Join("receipt", filename))

	log.Printf("Gambar disimpan di: %s", uploadPath)
	log.Printf("Path yang disimpan ke DB: %s", gambarPath)

	// Cari pesanan
	var pesanan models.Pesanan
	if err := config.DB.Where("id = ?", orderID).First(&pesanan).Error; err != nil {
		return c.JSON(http.StatusNotFound, utils.ErrorResponse("Order not found"))
	}

	// Update dan SIMPAN ke database
	pesanan.NoResi = uploadReceiptRequest.NoResi
	pesanan.FotoResi = &gambarPath
	pesanan.Status = "Pengiriman"

	if err := config.DB.Save(&pesanan).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update order"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Proof uploaded successfully", map[string]interface{}{
		"order_id": orderID,
		"NoResi":   pesanan.NoResi,
		"FotoResi": gambarPath,
		"status":   pesanan.Status,
	}))
}
