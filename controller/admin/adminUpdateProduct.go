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
	idStr := c.Param("id")
	if idStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Product ID is required"))
	}

	productID, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid product ID"))
	}

	// Bind non-file fields
	var updateProductRequest DTO.AdminAddOrUpdateProductRequest
	if err := c.Bind(&updateProductRequest); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	// Cari produk lama
	var produkDB models.Produk
	if err := config.DB.First(&produkDB, "id = ?", productID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Product not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to retrieve product"))
	}

	updates := make(map[string]interface{})

	// Isi field non-file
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
	if updateProductRequest.Harga != 0 {
		updates["harga"] = updateProductRequest.Harga
	}
	if updateProductRequest.KategoriID != 0 {
		updates["kategori_id"] = updateProductRequest.KategoriID
	}

	// Cek apakah ada gambar baru diupload
	file, err := c.FormFile("gambar")
	if err == nil {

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

		if file.Size > 3*1024*1024 {
			return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Ukuran file maksimal 3MB"))
		}

		filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), file.Filename)
		uploadPath := filepath.Join("uploads", "products", filename)

		if err := os.MkdirAll(filepath.Dir(uploadPath), 0755); err != nil {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal membuat folder upload"))
		}

		dst, err := os.Create(uploadPath)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal menyimpan gambar"))
		}
		defer dst.Close()

		src, err := file.Open()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal membuka file upload"))
		}
		defer src.Close()

		if _, err = io.Copy(dst, src); err != nil {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal menyalin file"))
		}

		newGambarPath := filepath.ToSlash(filepath.Join("products", filename))
		updates["gambar"] = newGambarPath

		// HAPUS GAMBAR LAMA
		if produkDB.Gambar != "" {
			oldFilePath := filepath.Join("uploads", produkDB.Gambar)
			if _, statErr := os.Stat(oldFilePath); statErr == nil {
				// File ada → hapus
				if removeErr := os.Remove(oldFilePath); removeErr != nil {
					log.Printf("Gagal menghapus gambar lama: %v", removeErr)
					// Tidak dihentikan karena bukan error kritis
				} else {
					log.Printf("Gambar lama berhasil dihapus: %s", oldFilePath)
				}
			} else if !os.IsNotExist(statErr) {
				log.Printf("Error saat cek keberadaan gambar lama: %v", statErr)
			}
		}

		log.Printf("Gambar baru disimpan: %s", uploadPath)

	} else if err != http.ErrMissingFile {
		// Error selain "file tidak diupload"
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Error saat mengupload gambar"))
	}
	// Jika http.ErrMissingFile → skip (tidak upload gambar)

	if len(updates) == 0 {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("No fields to update"))
	}

	// Lakukan update di database
	if err := config.DB.Model(&produkDB).Updates(updates).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update product"))
	}

	// Reload produk setelah update agar respons akurat
	if err := config.DB.First(&produkDB, productID).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to reload updated product"))
	}

	// Sync TF-IDF
	log.Println("Menjalankan sync-tfidf")
	if err := utils.SyncTFIDF(); err != nil {
		log.Printf("Gagal sync TF-IDF: %v", err)
	} else {
		log.Println("TF-IDF berhasil disinkronkan")
	}

	response := DTO.AdminAddOrUpdateProductResponse{
		Nama:       produkDB.Nama,
		Harga:      produkDB.Harga,
		Stok:       produkDB.Stok,
		Gambar:     produkDB.Gambar,
		KategoriID: produkDB.KategoriID,
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Product updated successfully", response))
}
