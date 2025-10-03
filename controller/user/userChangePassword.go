package user

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"errors"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"net/http"
)

func UserChangePassword(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	// Bind request body
	var req DTO.UserChangePasswordRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	// Validasi input
	if req.OldPassword == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Old password is required"))
	}
	if len(req.NewPassword) < 6 {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("New password must be at least 6 characters"))
	}
	if req.NewPassword != req.ConfirmPassword {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Passwords do not match"))
	}

	// Cari user
	var user models.User
	if err := config.DB.First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("User not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to retrieve user"))
	}

	// Verifikasi password lama
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Old password is incorrect"))
	}

	// Hash password baru
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to hash new password"))
	}

	// Update password
	if err := config.DB.Model(&user).Update("password", string(hashedPassword)).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update password"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Password updated successfully", nil))
}
