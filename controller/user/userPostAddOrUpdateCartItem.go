package user

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"errors"
	"fmt"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
)

func UserPostAddOrUpdateCartItem(c echo.Context) error {

	userID := c.Get("user_id").(uint) // dari middleware auth
	var produkReq DTO.UserAddOrUpdateCartItemRequest

	if err := c.Bind(&produkReq); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request, Product ID must be a number and minimum quantity is 1"))
	}

	// Validasi Quantity
	if produkReq.Quantity <= 0 {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Quantity must be at least 1"))
	}

	// Cari atau buat keranjang
	var keranjang models.Keranjang
	if err := config.DB.Where("user_id = ?", userID).First(&keranjang).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			keranjang = models.Keranjang{
				UserID:         userID,
				TotalSementara: 0,
				JumlahBerat:    0,
			}
			if err := config.DB.Create(&keranjang).Error; err != nil {
				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create cart"))
			}
		} else {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error"))
		}
	}

	// Cari item
	var item models.ItemKeranjang
	err := config.DB.Where("keranjang_id = ? AND produk_id = ?", keranjang.ID, produkReq.ProductID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Buat baru jika item belum ada
		item = models.ItemKeranjang{
			KeranjangID: keranjang.ID,
			ProdukID:    produkReq.ProductID,
			JumlahItem:  produkReq.Quantity,
		}
		if err := config.DB.Create(&item).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to add item"))
		}
	} else if err != nil {
		// Error database lainnya
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error"))
	} else {
		// Item sudah ada → ganti jumlahnya (replace)
		oldQty := item.JumlahItem
		item.JumlahItem = produkReq.Quantity

		fmt.Printf("[DEBUG] Updating item %d: old=%d, new=%d\n", item.ID, oldQty, item.JumlahItem)

		if item.JumlahItem <= 0 {
			// hapus item jika quantity <= 0
			if err := config.DB.Delete(&item).Error; err != nil {
				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to delete item"))
			}
		} else {
			if err := config.DB.Save(&item).Error; err != nil {
				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update item"))
			}
		}
	}

	// Hitung ulang total & berat
	var items []models.ItemKeranjang
	config.DB.Where("keranjang_id = ?", keranjang.ID).Preload("Produk").Find(&items)

	total := int64(0)
	berat := 0
	for _, it := range items {
		total += int64(it.JumlahItem) * it.Produk.Harga
		berat += int(it.JumlahItem) * it.Produk.BeratGram
	}

	keranjang.TotalSementara = total
	keranjang.JumlahBerat = berat
	if err := config.DB.Save(&keranjang).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update cart totals"))
	}

	// Ambil ulang keranjang dengan relasi Items dan Produk
	var updatedCart models.Keranjang
	if err := config.DB.Preload("Items.Produk").Where("id = ?", keranjang.ID).First(&updatedCart).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load updated cart"))
	}

	// Mapping ke DTO response
	cartResponse := DTO.UserGetCartResponse{
		ID:             updatedCart.ID,
		UserID:         updatedCart.UserID,
		TotalSementara: updatedCart.TotalSementara,
		JumlahBerat:    updatedCart.JumlahBerat,
		Items:          []DTO.CartItemResponse{},
	}

	for _, item := range updatedCart.Items {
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

	return c.JSON(http.StatusOK, utils.SuccessResponse("Cart updated", cartResponse))
}
