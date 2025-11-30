package user

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"errors"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
)

func UserGetCart(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var keranjang models.Keranjang
	if err := config.DB.Preload("Items.Produk").Where("user_id = ?", userID).First(&keranjang).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Buat keranjang baru jika belum ada
			keranjang = models.Keranjang{
				UserID:         userID,
				TotalSementara: 0,
				JumlahBerat:    0,
			}
			if err := config.DB.Create(&keranjang).Error; err != nil {
				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create new cart"))
			}
			// Reload dengan preload agar relasi Items (jika ada) juga terisi
			if err := config.DB.Preload("Items.Produk").Where("id = ?", keranjang.ID).First(&keranjang).Error; err != nil {
				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load new cart"))
			}
		} else {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load cart"))
		}
	}

	// Mapping ke DTO response
	cartResponse := DTO.UserGetCartResponse{
		ID:             keranjang.ID,
		UserID:         keranjang.UserID,
		TotalSementara: keranjang.TotalSementara,
		JumlahBerat:    keranjang.JumlahBerat,
		Items:          []DTO.CartItemResponse{},
	}

	for _, item := range keranjang.Items {
		cartResponse.Items = append(cartResponse.Items, DTO.CartItemResponse{
			ID:          item.ID,
			ProdukID:    item.ProdukID,
			JumlahItem:  item.JumlahItem,
			KeranjangID: item.KeranjangID,
			Produk: DTO.CartProductResponse{
				ID:        item.Produk.ID,
				Nama:      item.Produk.Nama,
				Harga:     item.Produk.Harga,
				BeratGram: item.Produk.BeratGram,
				Gambar:    item.Produk.Gambar,
				Stok:      item.Produk.Stok,
			},
		})
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Successfully retrieved user cart", cartResponse))
}
