package controller

import (
	"app/config"
	"app/middleware"
	"app/models"
	"app/models/web"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
)

func UserRegister(c echo.Context) error {
	var user web.UserRegisterRequest

	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	userDb := PassBody(user)

	// Hash the user's password before storing it
	userDb.Password = middleware.HashPassword(userDb.Password)

	//data
	userDb.Username = user.Username
	userDb.FullName = user.FullName
	userDb.Email = user.Email
	userDb.NoHP = user.NoHP
	userDb.Role = "user"

	if err := config.DB.Create(&userDb).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to store user data"))
	}

	// Return the response without including a JWT token
	response := web.UserRegisterResponse{
		Email:    user.Email,
		Username: user.Username,
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Register successful", response))
}

func PassBody(users web.UserRegisterRequest) *models.User {
	return &models.User{
		Email:    users.Email,
		Password: users.Password,
	}
}
