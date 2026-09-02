package routes

import (
	"app/controller/admin"
	"app/controller/user"
	"app/middleware"
	"github.com/labstack/echo/v4"
	"net/http"
)

func Init() *echo.Echo {

	e := echo.New()

	e.Use(middleware.NotFoundHandler)

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Selamat Datang di API Sistem Kerajinan Kulit !!!")
	})

	//user routes
	e.POST("/user/login", user.Login)
	e.POST("/user/register", user.UserRegister)
	e.POST("/test/pusher", user.TestPusher)

	userGroup := e.Group("/user")
	userGroup.Use(middleware.AuthorizationUser)
	userGroup.GET("/getprofile", user.UserGetProfile)
	userGroup.POST("/getprofile/changepassword", user.UserChangePassword)
	userGroup.POST("/getprofile/edit", user.UserEditProfile)
	userGroup.GET("/getallproduct", user.UserGetAllProduct)
	userGroup.GET("/getallproduct/filter/:category_id", user.UserGetFilterCategoryProduct)
	userGroup.GET("/getdetailproduct/:id", user.UserGetDetailProduct)
	userGroup.POST("/postaddcart/items", user.UserPostAddOrUpdateCartItem)
	userGroup.GET("/getcart/items", user.UserGetCart)
	userGroup.DELETE("/deletecart/items/:product_id", user.UserDeleteCartItem)
	userGroup.POST("/postcod/order/:keranjang_id", user.UserCreateOrderWithCod, middleware.ProfileRequired())
	userGroup.GET("/getshipping/order/:keranjang_id", user.UserGetShipping, middleware.ProfileRequired())
	userGroup.POST("/postshipping/order/:keranjang_id", user.UserCreateOrderWithShipping)
	userGroup.GET("/getallorder", user.UserGetAllOrder)
	userGroup.GET("/getallorder/completed", user.UserGetOrderCompleted)
	userGroup.GET("/getallorder/order/proofoftransfer/:order_id", user.UserGetProofOfPayment)
	userGroup.GET("/getallorder/order/receiptshipping/:order_id", user.UserGetReceiptShipping)
	userGroup.POST("/post/order/proofoftransfer/:order_id", user.UserUploadProofOfPayment)
	userGroup.POST("/send/message/:order_id", user.UserSendMessageChat)
	userGroup.GET("/chat/history/:order_id", user.UserGetChatHistory)
	userGroup.POST("/send/messagelivechat/:room_id", user.UserSendMessageLivechat)
	userGroup.GET("/livechat/history/:room_id", user.UserGetLivechatHistory)
	userGroup.POST("/device-token", user.SaveDeviceToken)
	userGroup.DELETE("/device-token", user.RemoveDeviceToken)

	//admin routes
	e.POST("/admin/login", admin.AdminLogin)

	adminGroup := e.Group("/admin")
	adminGroup.Use(middleware.AuthorizationAdmin)
	adminGroup.GET("/getallproduct", admin.AdminGetAllProduct)
	adminGroup.GET("/getallproduct/filter/:category_id", admin.AdminGetFilterCategoryProduct)
	adminGroup.POST("/addproduct", admin.AdminAddProduct)
	adminGroup.GET("/getupdateproduct/:id", admin.AdminGetUpdateProduct)
	adminGroup.PUT("/updateproduct/:id", admin.AdminUpdateProduct)
	adminGroup.DELETE("/deleteproduct/:id", admin.AdminDeleteProduct)
	adminGroup.GET("/getincoming/order", admin.AdminGetIncomingAllOrder)
	adminGroup.GET("/getincoming/order/getproof/:order_id", admin.AdminGetProofOfPayment)
	adminGroup.POST("/getincoming/order/confirmpayment/:order_id", admin.AdminConfirmPayment)
	adminGroup.POST("/getincoming/order/uploadreceiptshipping/:order_id", admin.AdminUploadReceiptShipping)
	adminGroup.GET("/getincoming/order/getreceiptshipping/:order_id", admin.AdminGetReceiptShipping)
	adminGroup.GET("/getincoming/order/getgivestatus/:order_id", admin.AdminGetStatusOrder)
	adminGroup.POST("/getincoming/order/createstatus/:order_id", admin.AdminCreateStatusOrder)
	adminGroup.GET("/gethistory/order", admin.AdminGetHistoryOrder)
	adminGroup.GET("/gethistory/order/getreceipt/:history_id", admin.AdminGetOneReceiptOrder)
	adminGroup.GET("/gethistory/order/pdf", admin.AdminGenerateHistoryPDF)
	adminGroup.GET("/category/product", admin.AdminGetCategoryProduct)
	adminGroup.POST("/send/message/:order_id", admin.AdminSendMessageChat)
	adminGroup.GET("/chat/history/:order_id", admin.AdminGetChatHistory)
	adminGroup.POST("/send/messagelivechat/:room_id", admin.AdminSendMessageLivechat)
	adminGroup.GET("/livechat/history/:room_id", admin.AdminGetLivechatHistory)
	return e
}
