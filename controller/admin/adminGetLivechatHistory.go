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

func AdminGetLivechatHistory(c echo.Context) error {
	roomIDStr := c.Param("room_id")
	if roomIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Room ID is required"))
	}

	roomID, err := strconv.ParseUint(roomIDStr, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid room ID, must be a positive integer"))
	}

	// Validasi: pastikan room ada
	var exists bool
	if err := config.DB.
		Model(&models.LivechatRooms{}).
		Where("id = ?", roomID).
		Select("1").
		Limit(1).
		Find(&exists).Error; err != nil || !exists {
		return c.JSON(http.StatusNotFound, utils.ErrorResponse("Room not found"))
	}

	// Ambil pesan livechat tanpa relasi berlebihan
	var livechats []models.Livechat
	if err := config.DB.
		Select("id, content, created_at, user_id").
		Where("livechatroom_id = ?", roomID).
		Order("created_at ASC").
		Find(&livechats).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load chat history"))
	}

	// Kumpulkan semua user ID yang mengirim pesan
	userIDs := make(map[uint]bool)
	for _, lc := range livechats {
		userIDs[lc.UserID] = true
	}

	// Ambil data user yang relevan (hanya 1 query)
	var users []models.User
	if len(userIDs) > 0 {
		if err := config.DB.
			Select("id, username, fullname, email").
			Where("id IN ?", utils.MapKeys(userIDs)).
			Find(&users).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to load user info"))
		}
	}

	// Buat map lookup user
	userMap := make(map[uint]models.User)
	for _, u := range users {
		userMap[u.ID] = u
	}

	// Mapping ke response DTO
	var response []DTO.LivechatMessageResponse
	for _, lc := range livechats {
		senderInfo := DTO.ChatSenderInfo{
			ID: lc.UserID,
		}
		if user, ok := userMap[lc.UserID]; ok {
			senderInfo.Username = user.Username
			senderInfo.FullName = utils.StringValue(user.FullName)
			senderInfo.Email = user.Email
		}

		response = append(response, DTO.LivechatMessageResponse{
			ID:        lc.ID,
			Content:   lc.Content,
			CreatedAt: lc.CreatedAt,
			Sender:    senderInfo,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"room_id":  roomID,
		"messages": response,
	})
}
