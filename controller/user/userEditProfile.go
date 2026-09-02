package user

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
)

func UserEditProfile(c echo.Context) error {
	var user DTO.UserEditProfile

	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	userID := c.Get("user_id").(uint)

	var userDB models.User
	if err := config.DB.First(&userDB, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("User not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to retrieve user"))
	}

	// Siapkan map untuk update hanya field yang diisi
	updates := make(map[string]interface{})

	// Update field hanya jika berubah
	if user.Email != "" && user.Email != userDB.Email {
		updates["email"] = user.Email
	}

	if user.Username != "" && user.Username != userDB.Username {
		updates["username"] = user.Username
	}

	// Karena DTO non-null, string kosong berarti "hapus nama"
	updates["fullname"] = utils.StringPtr(user.FullName)
	updates["no_hp"] = utils.StringPtr(user.NoHP)

	if len(updates) == 0 {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("No fields to update"))
	}

	if err := config.DB.Model(&userDB).Updates(updates).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				if pgErr.ConstraintName == "uni_User_email" {
					return c.JSON(http.StatusConflict, utils.ErrorResponse("Email already registered"))
				}
				if pgErr.ConstraintName == "uni_User_username" {
					return c.JSON(http.StatusConflict, utils.ErrorResponse("Username already taken"))
				}
				if pgErr.ConstraintName == "uni_User_fullname" {
					return c.JSON(http.StatusConflict, utils.ErrorResponse("Fullname already taken"))
				}
				if pgErr.ConstraintName == "uni_User_no_hp" {
					return c.JSON(http.StatusConflict, utils.ErrorResponse("Nomor Hp already taken"))
				}
				return c.JSON(http.StatusConflict, utils.ErrorResponse("Email or username already registered"))
			}
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update user data"))
	}

	response := DTO.UserEditProfileResponse{
		Email:    userDB.Email,
		Username: userDB.Username,
		Fullname: utils.StringValue(userDB.FullName),
		NoHp:     utils.StringValue(userDB.NoHP),
	}

	if newEmail, ok := updates["email"]; ok {
		response.Email = newEmail.(string)
	}
	if newUsername, ok := updates["username"]; ok {
		response.Username = newUsername.(string)
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Profile updated successfully", response))
}
