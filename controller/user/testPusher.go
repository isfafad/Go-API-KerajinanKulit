package user

import (
	"app/config"
	"github.com/labstack/echo/v4"
	"net/http"
)

func TestPusher(c echo.Context) error {
	data := map[string]string{"test": "hello from server"}
	err := config.PusherClient.Trigger("test_channel", "test_event", data)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(http.StatusOK, echo.Map{"status": "triggered"})
}
