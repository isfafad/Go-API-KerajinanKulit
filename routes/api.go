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

	//register and login routes
	e.POST("/user/login", controller.Login)
	e.POST("/user/register", controller.UserRegister)
	e.POST("/admin/login", controller.AdminLogin)

	//user routes
	userGroup := e.Group("/user")
	userGroup.Use(middleware.AuthorizationUser)
	userGroup.GET("/getallproduct", controller.UserGetAllProduct)
	userGroup.GET("/getdetailproduct/:id", controller.UserGetDetailProduct)
	userGroup.POST("/postaddcartitem/:iduser/:idproduct", controller.UserPostAddCartItem)

	//admin routes
	adminGroup := e.Group("/admin")
	adminGroup.Use(middleware.AuthorizationAdmin)
	adminGroup.GET("/getallproduct", controller.AdminGetAllProduct)
	adminGroup.POST("/addproduct", controller.AdminAddProduct)
	adminGroup.PUT("/updateproduct/:id", controller.AdminUpdateProduct)
	adminGroup.DELETE("/deleteproduct/:id", controller.AdminDeleteProduct)

	return e
}
