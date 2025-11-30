package user

import (
	"app/config"
	"app/models"
	"app/utils"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
)

type SaveDeviceTokenRequest struct {
	DeviceToken string `json:"device_token" form:"device_token" validate:"required"`
}

func SaveDeviceToken(c echo.Context) error {
	userID := c.Get("user_id").(uint) // Dari JWT middleware

	var req SaveDeviceTokenRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request"))
	}

	// Cek apakah user sudah punya device token
	var deviceToken models.DeviceToken
	result := config.DB.Where("user_id = ?", userID).First(&deviceToken)

	if result.Error == gorm.ErrRecordNotFound {
		// Buat baru
		deviceToken = models.DeviceToken{
			UserID:      userID,
			DeviceToken: req.DeviceToken,
		}
		if err := config.DB.Create(&deviceToken).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to save device token"))
		}
	} else {
		// Update yang sudah ada
		deviceToken.DeviceToken = req.DeviceToken
		if err := config.DB.Save(&deviceToken).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update device token"))
		}
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Device token saved successfully", nil))
}

// Endpoint untuk hapus device token (saat logout)
func RemoveDeviceToken(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	if err := config.DB.Where("user_id = ?", userID).Delete(&models.DeviceToken{}).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to remove device token"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Device token removed successfully", nil))
}
