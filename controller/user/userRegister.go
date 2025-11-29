package user

import (
	"app/config"
	"app/middleware"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"
	"net/http"
)

func UserRegister(c echo.Context) error {
	var user DTO.UserRegisterRequest

	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	userDb := PassBody(user)
	userDb.Username = user.Username
	userDb.Email = user.Email
	userDb.Role = "user"
	userDb.Password = middleware.HashPassword(userDb.Password)

	// Assign pointer values langsung
	userDb.FullName = user.FullName
	userDb.NoHP = user.NoHP

	if err := config.DB.Create(&userDb).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				if pgErr.ConstraintName == "uni_User_email" {
					return c.JSON(http.StatusConflict, utils.ErrorResponse("Email already registered"))
				}
				if pgErr.ConstraintName == "uni_User_username" {
					return c.JSON(http.StatusConflict, utils.ErrorResponse("Username already taken"))
				}
				return c.JSON(http.StatusConflict, utils.ErrorResponse("Email or username already registered"))
			}
		}

		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to store user data"))
	}

	response := DTO.UserRegisterResponse{
		Email:    user.Email,
		Username: user.Username,
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Register successful", response))
}

func PassBody(users DTO.UserRegisterRequest) *models.User {
	return &models.User{
		Email:    users.Email,
		Password: users.Password,
	}
}
