package admin

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"errors"
	"fmt"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func AdminUpdateProduct(c echo.Context) error {
	// Ambil ID produk dari parameter URL
	idStr := c.Param("id")
	if idStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Product ID is required"))
	}

	productID, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid product ID, Product ID must be a number"))
	}

	var updateProductRequest DTO.AdminAddOrUpdateProductRequest
	if err := c.Bind(&updateProductRequest); err != nil {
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

	//Validasi ukuran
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

	// Simpan path relatif ke database
	gambarPath := filepath.Join("products", filename)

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
		updates["gambar"] = gambarPath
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

	log.Println("Menjalankan sync-tfidf")
	if err := utils.SyncTFIDF(); err != nil {
		log.Printf("Gagal sync TF-IDF saat startup: %v", err)
	} else {
		log.Println("TF-IDF berhasil disinkronkan saat startup")
	}

	response := DTO.AdminAddOrUpdateProductResponse{
		Nama:       produkDB.Nama,
		Harga:      produkDB.Harga,
		Stok:       produkDB.Stok,
		KategoriID: produkDB.KategoriID,
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Product updated successfully", response))
}
