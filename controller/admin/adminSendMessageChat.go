package admin

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"errors"
	"fmt"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"log"
	"net/http"
	"strconv"
	"time"
)

func AdminSendMessageChat(c echo.Context) error {
	adminID := c.Get("user_id").(uint)

	orderIDStr := c.Param("order_id")
	if orderIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Order ID is required"))
	}

	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid order ID, must be a number"))
	}

	var req DTO.ChatMessage
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}
	if req.Message == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Message can not be empty"))
	}

	// Validasi: apakah pesanan ini valid dan admin berhak mengakses
	var pesanan models.Pesanan
	if err := config.DB.Select("user_id").Where("id = ?", orderID).First(&pesanan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Order not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error"))
	}

	// Penerima = user yang membuat pesanan
	receiverID := pesanan.UserID

	chat := models.Chat{
		Content:             req.Message,
		SenderIDRefUserID:   adminID,
		ReceiverIDRefUserID: receiverID,
		PesananID:           uint(orderID),
	}

	if err := config.DB.Create(&chat).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to save message"))
	}

	// Kirim notifikasi ke user via Pusher
	data := map[string]interface{}{
		"message":  req.Message,
		"from":     adminID,
		"order_id": orderID,
		"sent_at":  time.Now().Format(time.RFC3339),
	}

	channelName := fmt.Sprintf("chat_channel_%d", receiverID)
	if err := config.PusherClient.Trigger(channelName, "new_message", data); err != nil {
		log.Printf("Pusher error: %v", err)
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status": "message sent",
	})
}
