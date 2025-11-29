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

func AdminGetChatHistory(c echo.Context) error {

	orderIDStr := c.Param("order_id")
	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil || orderIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid order ID"))
	}

	// Validasi: pastikan pesanan ada (admin boleh akses semua pesanan yang valid)
	var exists bool
	if err := config.DB.
		Model(&models.Pesanan{}).
		Where("id = ?", orderID).
		Select("1").
		Find(&exists).Error; err != nil || !exists {
		return c.JSON(http.StatusNotFound, utils.ErrorResponse("Order not found"))
	}

	// Ambil chat tanpa relasi berlebihan
	var chats []models.Chat
	if err := config.DB.
		Select("id, content, created_at, sender_id_ref_user_id, receiver_id_ref_user_id").
		Where("pesanan_id = ?", orderID).
		Order("created_at ASC").
		Find(&chats).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load chat"))
	}

	// Kumpulkan semua user ID yang terlibat
	userIDs := make(map[uint]bool)
	for _, chat := range chats {
		userIDs[chat.SenderIDRefUserID] = true
		userIDs[chat.ReceiverIDRefUserID] = true
	}

	// Ambil data user yang diperlukan (hanya 1 query)
	var users []models.User
	if len(userIDs) > 0 {
		if err := config.DB.
			Select("id, username, fullname, email").
			Where("id IN ?", utils.MapKeys(userIDs)).
			Find(&users).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load user info"))
		}
	}

	// Buat map lookup
	userMap := make(map[uint]models.User)
	for _, u := range users {
		userMap[u.ID] = u
	}

	// Mapping ke response
	var response []DTO.ChatMessageResponse
	for _, chat := range chats {
		sender, senderExists := userMap[chat.SenderIDRefUserID]
		receiver, receiverExists := userMap[chat.ReceiverIDRefUserID]

		// Jika user tidak ditemukan (seharusnya tidak terjadi), isi minimal
		senderInfo := DTO.ChatSenderInfo{
			ID: chat.SenderIDRefUserID,
		}
		if senderExists {
			senderInfo.Username = sender.Username
			senderInfo.FullName = utils.StringValue(sender.FullName)
			senderInfo.Email = sender.Email
		}

		receiverInfo := DTO.ChatSenderInfo{
			ID: chat.ReceiverIDRefUserID,
		}
		if receiverExists {
			receiverInfo.Username = receiver.Username
			receiverInfo.FullName = utils.StringValue(receiver.FullName)
			receiverInfo.Email = receiver.Email
		}

		response = append(response, DTO.ChatMessageResponse{
			ID:        chat.ID,
			Content:   chat.Content,
			CreatedAt: chat.CreatedAt,
			Sender:    senderInfo,
			Receiver:  receiverInfo,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"order_id": orderID,
		"messages": response,
	})
}
