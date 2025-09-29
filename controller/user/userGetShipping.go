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
	"strconv"
)

func UserGetShipping(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	keranjangIDStr := c.Param("keranjang_id")
	if keranjangIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Keranjang ID is required"))
	}

	keranjangID, err := strconv.Atoi(keranjangIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid keranjang ID, must be a number"))
	}

	// Pastikan keranjang milik user ini
	var keranjang models.Keranjang
	if err := config.DB.Where("id = ? AND user_id = ?", keranjangID, userID).First(&keranjang).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Keranjang not found or not owned by you"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load keranjang"))
	}

	// Cari ongkos kirim berdasarkan keranjang_id
	var ongkosKirim models.OngkosKirim
	err = config.DB.Where("keranjang_id = ? AND user_id = ?", keranjangID, userID).First(&ongkosKirim).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ongkosKirim = models.OngkosKirim{
				UserID:        userID,
				KeranjangID:   uint(keranjangID),
				TotalBiaya:    0,
				BiayaOngkir:   0,
				Provinsi:      "",
				Kota:          "",
				Kurir:         "",
				AlamatLengkap: "",
			}
			if err := config.DB.Create(&ongkosKirim).Error; err != nil {
				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create new shipping"))
			}
		} else {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load shipping"))
		}
	}

	shippingResponse := DTO.UserShippingResponse{
		ID:            ongkosKirim.ID,
		UserID:        ongkosKirim.UserID,
		Provinsi:      ongkosKirim.Provinsi,
		Kota:          ongkosKirim.Kota,
		Kurir:         ongkosKirim.Kurir,
		AlamatLengkap: ongkosKirim.AlamatLengkap,
		TotalBiaya:    ongkosKirim.TotalBiaya,
		BiayaOngkir:   ongkosKirim.BiayaOngkir,
		TotalWeightAndTemporaryCost: DTO.TWTCResponse{
			ID:             keranjang.ID,
			TotalSementara: keranjang.TotalSementara,
			JumlahBerat:    keranjang.JumlahBerat,
		},
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Successfully retrieved user shipping", shippingResponse))
}
