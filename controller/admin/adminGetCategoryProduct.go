package admin

import (
	"app/config"
	"app/models"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
)

func AdminGetCategoryProduct(c echo.Context) error {
	var kategori []models.Kategori

	if err := config.DB.Find(&kategori).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to retrieve categories"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Successfully retrieved categories", kategori))
}
