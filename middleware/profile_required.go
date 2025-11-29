package middleware

import (
	"app/config"
	"app/models"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
)

func ProfileRequired() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Ambil user ID dari JWT
			userID := c.Get("user_id").(uint)

			var user models.User
			if err := config.DB.First(&user, userID).Error; err != nil {
				return c.JSON(http.StatusUnauthorized, utils.ErrorResponse("User tidak ditemukan"))
			}

			// Cek apakah profile sudah lengkap
			if user.FullName == nil || *user.FullName == "" ||
				user.NoHP == nil || *user.NoHP == "" {
				return c.JSON(http.StatusForbidden, utils.ErrorResponse("Lengkapi profil dengan menekan tombol edit profil terlebih dahulu"))
			}

			return next(c)
		}
	}
}
