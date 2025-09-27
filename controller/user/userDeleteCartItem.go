package user

import (
	"app/config"
	"app/models"
	"app/utils"
	"errors"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
	"strconv"
)

func UserDeleteCartItem(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	productIDStr := c.Param("product_id")
	if productIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Product ID is required"))
	}

	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid product ID, must be a number"))
	}

	// Cari keranjang user
	var keranjang models.Keranjang
	if err := config.DB.Where("user_id = ?", userID).First(&keranjang).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Cart not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error"))
	}

	// Cari item berdasarkan keranjang_id dan produk_id
	var item models.ItemKeranjang
	if err := config.DB.Where("keranjang_id = ? AND produk_id = ?", keranjang.ID, productID).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Cart item not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error"))
	}

	// Hapus item
	if err := config.DB.Delete(&item).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to delete cart item"))
	}

	// Opsional: update total & berat keranjang (jika kamu butuhkan)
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

	return c.JSON(http.StatusOK, utils.SuccessResponse("Product has been removed from cart", nil))
}
