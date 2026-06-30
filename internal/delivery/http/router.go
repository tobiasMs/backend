package http

import (
	"backend/internal/delivery/http/handler"
	"backend/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	userHandler *handler.UserHandler,
	productHandler *handler.ProductHandler,
	memberHandler *handler.MemberHandler,
	discountHandler *handler.DiscountHandler,
	orderHandler *handler.OrderHandler,
	paymentHandler *handler.PaymentHandler,
) *gin.Engine {
	r := gin.Default()
	_ = r.SetTrustedProxies(nil) // Matikan warning trust proxy

	// CORS Middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	api := r.Group("/api")
	{
		// Public
		api.POST("/register", userHandler.Register)
		api.POST("/login", userHandler.Login)

		// Authenticated
		auth := api.Group("")
		auth.Use(middleware.AuthMiddleware())
		{
			auth.GET("/profile", userHandler.GetProfile)
			auth.GET("/my-orders", orderHandler.GetMyOrders)
			auth.POST("/orders", orderHandler.Create)
			auth.GET("/orders/:id", orderHandler.GetByID)
			auth.GET("/products", productHandler.GetAllProducts)
			auth.GET("/products/:id", productHandler.GetProductByID)
			auth.GET("/categories", productHandler.GetAllCategories)
			auth.GET("/categories/:id", productHandler.GetCategoryByID)
			auth.GET("/members/phone", memberHandler.GetByPhone)
		}

		// Staff / Cashier / Admin
		staff := api.Group("")
		staff.Use(middleware.AuthMiddleware("admin", "cashier"))
		{
			staff.GET("/users", userHandler.GetAll)

			staff.GET("/members", memberHandler.GetAll)
			staff.POST("/members", memberHandler.Create)
			staff.GET("/members/:id", memberHandler.GetByID)
			staff.PUT("/members/:id", memberHandler.Update)
			staff.DELETE("/members/:id", memberHandler.Delete)

			staff.GET("/discounts", discountHandler.GetAll)
			staff.POST("/discounts", discountHandler.Create)
			staff.GET("/discounts/:id", discountHandler.GetByID)
			staff.GET("/discounts/code", discountHandler.GetByCode)
			staff.PUT("/discounts/:id", discountHandler.Update)
			staff.DELETE("/discounts/:id", discountHandler.Delete)

			staff.GET("/orders", orderHandler.GetAll)
			staff.PUT("/orders/:id/status", orderHandler.UpdateStatus)

			staff.POST("/payments", paymentHandler.ProcessPayment)
			staff.GET("/payments/order/:order_id", paymentHandler.GetByOrderID)
		}

		// Admin only
		admin := api.Group("")
		admin.Use(middleware.AuthMiddleware("admin"))
		{
			admin.POST("/products", productHandler.CreateProduct)
			admin.PUT("/products/:id", productHandler.UpdateProduct)
			admin.DELETE("/products/:id", productHandler.DeleteProduct)

			admin.POST("/categories", productHandler.CreateCategory)
			admin.PUT("/categories/:id", productHandler.UpdateCategory)
			admin.DELETE("/categories/:id", productHandler.DeleteCategory)
		}
	}

	return r
}
