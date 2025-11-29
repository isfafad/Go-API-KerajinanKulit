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

func UserGetChatHistory(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	orderIDStr := c.Param("order_id")
	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil || orderIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid order ID"))
	}

	// Validasi kepemilikan pesanan
	var exists bool
	if err := config.DB.
		Model(&models.Pesanan{}).
		Where("id = ? AND user_id = ?", orderID, userID).
		Select("1").
		Find(&exists).Error; err != nil || !exists {
		return c.JSON(http.StatusForbidden, utils.ErrorResponse("Access denied"))
	}

	// Ambil chat Tanpa preload
	var chats []models.Chat
	if err := config.DB.
		Select("id, content, created_at, sender_id_ref_user_id, receiver_id_ref_user_id").
		Where("pesanan_id = ?", orderID).
		Order("created_at ASC").
		Find(&chats).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load chat"))
	}

	// Ambil semua user ID yang terlibat (untuk optimasi: 1 query saja)
	userIDs := make(map[uint]bool)
	for _, chat := range chats {
		userIDs[chat.SenderIDRefUserID] = true
		userIDs[chat.ReceiverIDRefUserID] = true
	}

	// Query user sekali
	var users []models.User
	if err := config.DB.
		Select("id, username, fullname, email").
		Where("id IN ?", utils.MapKeys(userIDs)).
		Find(&users).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load user info"))
	}

	// Buat map user untuk lookup
	userMap := make(map[uint]models.User)
	for _, u := range users {
		userMap[u.ID] = u
	}

	// Map ke response
	var response []DTO.ChatMessageResponse
	for _, chat := range chats {
		sender := userMap[chat.SenderIDRefUserID]
		receiver := userMap[chat.ReceiverIDRefUserID]

		response = append(response, DTO.ChatMessageResponse{
			ID:        chat.ID,
			Content:   chat.Content,
			CreatedAt: chat.CreatedAt,
			Sender: DTO.ChatSenderInfo{
				ID:       sender.ID,
				Username: sender.Username,
				FullName: utils.StringValue(sender.FullName),
				Email:    sender.Email,
			},
			Receiver: DTO.ChatSenderInfo{
				ID:       receiver.ID,
				Username: receiver.Username,
				FullName: utils.StringValue(receiver.FullName),
				Email:    receiver.Email,
			},
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"order_id": orderID,
		"messages": response,
	})
}
