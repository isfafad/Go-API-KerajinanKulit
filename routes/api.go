package routes

import (
	"app/controller"
	"app/middleware"
	"net/http"

	"github.com/labstack/echo/v4"
)

func Init() *echo.Echo {

	e := echo.New()

	e.Use(middleware.NotFoundHandler)

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Selamat Datang di API Sistem Kerajinan Kulit !!!")
	})

	//user routes
	e.POST("/user/login", controller.Login)

	//admin routes
	adminGroup := e.Group("/admin")
	adminGroup.Use(middleware.AuthorizationAdmin)

	return e
}
