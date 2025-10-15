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

	//// Ambil file dari form-data dengan key "gambar"
	//file, err := c.FormFile("gambar")
	//if err != nil {
	//	return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Gambar wajib diupload"))
	//}
	//
	//// Validasi ekstensi file
	//allowedExtensions := map[string]bool{
	//	".jpg":  true,
	//	".jpeg": true,
	//	".png":  true,
	//	".gif":  true,
	//}
	//ext := strings.ToLower(filepath.Ext(file.Filename))
	//if !allowedExtensions[ext] {
	//	return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Hanya file jpg, jpeg, png, gif yang diperbolehkan"))
	//}
	//
	////Validasi ukuran
	//if file.Size > 3*1024*1024 {
	//	return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Ukuran file maksimal 3MB"))
	//}
	//
	//// Buat nama file unik (gunakan timestamp + original filename)
	//filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), file.Filename)
	//uploadPath := filepath.Join("uploads", "products", filename)
	//
	//// Pastikan folder uploads/products ada
	//if err := os.MkdirAll(filepath.Dir(uploadPath), 0755); err != nil {
	//	return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal membuat folder upload"))
	//}
	//
	//// Buka file untuk ditulis
	//dst, err := os.Create(uploadPath)
	//if err != nil {
	//	return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal menyimpan gambar"))
	//}
	//defer dst.Close()
	//
	//// Buka file upload
	//src, err := file.Open()
	//if err != nil {
	//	return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal membuka file upload"))
	//}
	//defer src.Close()
	//
	//// Copy file
	//if _, err = io.Copy(dst, src); err != nil {
	//	return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal menyalin file"))
	//}
	//
	//// Simpan path relatif ke database
	//gambarPath := filepath.Join("products", filename)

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
