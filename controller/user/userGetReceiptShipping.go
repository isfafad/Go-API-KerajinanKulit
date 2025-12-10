package user

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
)

func UserGetReceiptShipping(c echo.Context) error {
	orderIDStr := c.Param("order_id")
	if orderIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Order ID is required"))
	}

	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid, Order ID must be a number"))
	}

	var pesanan models.Pesanan
	if err := config.DB.Preload("User").Where("id = ?", orderID).First(&pesanan).Error; err != nil {
		return c.JSON(http.StatusNotFound, utils.ErrorResponse("Order not found"))
	}

	response := DTO.UserReceiptShippingResponse{
		Fullname:   utils.StringValue(pesanan.User.FullName),
		TotalHarga: pesanan.TotalBayar,
		Tanggal:    pesanan.CreatedAt.Format("02-01-2006"),
		NoResi:     utils.StringValue(pesanan.NoResi),
		FotoResi:   utils.StringValue(pesanan.FotoResi),
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Order info for receipt shipping", response))
}
