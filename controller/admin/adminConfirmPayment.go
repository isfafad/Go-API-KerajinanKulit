package admin

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
)

func AdminConfirmPayment(c echo.Context) error {
	orderIDStr := c.Param("order_id")
	if orderIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Order ID is required"))
	}

	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid, Order ID must be a number"))
	}

	var confirmPaymentReq DTO.AdminConfirmPaymentRequest
	if err := c.Bind(&confirmPaymentReq); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}

	// Cari pesanan pada database
	var pesanan models.Pesanan
	if err := config.DB.Where("id = ?", orderID).First(&pesanan).Error; err != nil {
		return c.JSON(http.StatusNotFound, utils.ErrorResponse("Order not found"))
	}

	// Map nilai request ke status bisnis yang sesuai
	var newStatus string
	switch confirmPaymentReq.Status {
	case "Palsu":
		newStatus = "Pembayaran Gagal"
	case "Valid":
		newStatus = "Sedang Dikemas"
	default:
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Status tidak valid. Harus 'Palsu' atau 'Valid'"))
	}

	// Update status pesanan
	if err := config.DB.Model(&pesanan).Update("status", newStatus).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to update status order"))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Confirm Payment successfully", map[string]interface{}{
		"order_id": orderID,
		"status":   pesanan.Status,
	}))
}
