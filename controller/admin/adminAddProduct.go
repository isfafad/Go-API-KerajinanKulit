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
	"strings"
	"time"
)

func AdminAddProduct(c echo.Context) error {
	var addProductRequest DTO.AdminAddOrUpdateProductRequest

	if err := c.Bind(&addProductRequest); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	// Ambil file dari form-data dengan key "gambar"
	file, err := c.FormFile("gambar")
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Gambar wajib diupload"))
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

	// Validasi ukuran file (max 3MB)
	if file.Size > 3*1024*1024 {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Ukuran file maksimal 3MB"))
	}

	// Buat nama file unik (gunakan timestamp + original filename)
	filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), file.Filename)
	uploadPath := filepath.Join("uploads", "products", filename)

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

	gambarPath := filepath.ToSlash(filepath.Join("products", filename))

	log.Printf("Gambar disimpan di: %s", uploadPath)
	log.Printf("Path yang disimpan ke DB: %s", gambarPath)

	produkDB := &models.Produk{
		Nama:       addProductRequest.Nama,
		Deskripsi:  addProductRequest.Deskripsi,
		Stok:       addProductRequest.Stok,
		BeratGram:  addProductRequest.BeratGram,
		Gambar:     gambarPath,
		Harga:      addProductRequest.Harga,
		KategoriID: addProductRequest.KategoriID,
	}

	if err := config.DB.Create(&produkDB).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to add data product"))
	}

	go func() {
		if err := utils.SyncTFIDF(); err != nil {
			log.Printf("Gagal sync TF-IDF : %v", err)
		}
	}()

	//Kirim Notifikasi FCM
	go func() {
		// Ambil semua device tokens dari user aktif
		var deviceTokens []models.DeviceToken
		if err := config.DB.Where("device_token IS NOT NULL AND device_token != ''").
			Find(&deviceTokens).Error; err != nil {
			log.Printf("Error fetching device tokens: %v", err)
			return
		}

		// Extract token strings
		var tokens []string
		for _, dt := range deviceTokens {
			if dt.DeviceToken != "" {
				tokens = append(tokens, dt.DeviceToken)
			}
		}

		if len(tokens) > 0 {
			title := "Produk Baru Tersedia! 🎉"
			body := fmt.Sprintf("%s - Rp %.0f", produkDB.Nama, produkDB.Harga)
			productID := fmt.Sprintf("%d", produkDB.ID)

			if err := config.SendNotificationToMultipleDevices(tokens, title, body, productID); err != nil {
				log.Printf("Error sending notification: %v", err)
			}
		} else {
			log.Println("No device tokens to send notification")
		}
	}()

	response := DTO.AdminAddOrUpdateProductResponse{
		Nama:       produkDB.Nama,
		Harga:      produkDB.Harga,
		Gambar:     produkDB.Gambar,
		Stok:       produkDB.Stok,
		KategoriID: produkDB.KategoriID,
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Product Added successfully", response))
}
