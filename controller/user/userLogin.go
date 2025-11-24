package user

import (
	"app/config"
	"app/middleware"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"net/http"

	"github.com/labstack/echo/v4"
)

func Login(c echo.Context) error {
	var loginRequest DTO.LoginRequest

	if err := c.Bind(&loginRequest); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	var user models.User
	if err := config.DB.Where("email = ?", loginRequest.Email).First(&user).Error; err != nil {
		return c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Invalid login credentials"))
	}

	if user.Role != "user" {
		return c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Access denied: user only"))
	}

	if err := middleware.ComparePassword(user.Password, loginRequest.Password); err != nil {
		return c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Invalid login credentials"))
	}

	token := middleware.CreateToken(int(user.ID), user.Email, false)

	response := DTO.UserLoginResponse{
		Id:    user.ID,
		Email: user.Email,
		Token: token,
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Login successful", response))
}
