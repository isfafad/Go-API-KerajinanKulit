package user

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

func UserSendMessageChat(c echo.Context) error {
	senderID := c.Get("user_id").(uint)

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

	// Validasi: apakah order ini milik user ini
	var pesanan models.Pesanan
	if err := config.DB.Where("id = ? AND user_id = ?", orderID, senderID).First(&pesanan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusForbidden, utils.ErrorResponse("Order not found or access denied"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error"))
	}

	var receiverID uint = 1

	chat := models.Chat{
		Content:             req.Message,
		SenderIDRefUserID:   senderID,
		ReceiverIDRefUserID: receiverID,
		PesananID:           uint(orderID),
	}

	if err := config.DB.Create(&chat).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to save message"))
	}

	data := map[string]interface{}{
		"message":  req.Message,
		"from":     senderID,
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
