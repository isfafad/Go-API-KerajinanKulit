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

func UserGetProfile(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var user models.User
	if err := config.DB.First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("User not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to retrieve user"))
	}

	response := DTO.UserProfileResponse{
		Email:    user.Email,
		Username: user.Username,
		FullName: utils.StringValue(user.FullName),
		NoHP:     utils.StringValue(user.NoHP),
		Password: user.Password,
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Successfully retrieved user data", response))
}
