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

func AdminSendMessageLivechat(c echo.Context) error {
	adminID := c.Get("user_id").(uint)

	roomIDStr := c.Param("room_id")
	if roomIDStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Room ID is required"))
	}

	roomID, err := strconv.ParseUint(roomIDStr, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid room ID, must be a positive integer"))
	}

	var req DTO.LivechatMessage
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request body"))
	}
	if req.Message == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Message cannot be empty"))
	}

	// Validasi: apakah room tersebut ada?
	var room models.LivechatRooms
	if err := config.DB.Select("id").Where("id = ?", roomID).First(&room).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Room not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error"))
	}

	// Simpan pesan ke database
	livechat := models.Livechat{
		Content:        req.Message,
		UserID:         adminID,
		LivechatRoomID: uint(roomID),
	}

	if err := config.DB.Create(&livechat).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to save message"))
	}

	// Kirim notifikasi real-time ke semua anggota room via Pusher
	data := map[string]interface{}{
		"message": req.Message,
		"user_id": adminID,
		"room_id": roomID,
		"sent_at": time.Now().Format(time.RFC3339),
	}

	channelName := fmt.Sprintf("chat-room-%d", roomID)
	if err := config.PusherClient.Trigger(channelName, "new_message", data); err != nil {
		log.Printf("Pusher trigger error for room %d: %v", roomID, err)
		// Tidak menghentikan respons HTTP hanya karena Pusher gagal
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":  "message sent to room",
		"room_id": roomID,
	})
}
