package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin_online_mall/internal/controller"
	"gin_online_mall/internal/middleware"
)

func InitRouter(r *gin.Engine) {
	r.Use(middleware.PrometheusMiddleware())

	userController := controller.NewUserController()
	productController := controller.NewProductController()
	cartController := controller.NewCartController()
	orderController := controller.NewOrderController()
	couponController := controller.NewCouponController()
	userProfileController := controller.NewUserProfileController()
	productHistoryController := controller.NewProductHistoryController()
	productFavoriteController := controller.NewProductFavoriteController()
	orderReviewController := controller.NewOrderReviewController()
	paymentController := controller.NewPaymentController()
	recommendationController := controller.NewRecommendationController()

	v1 := r.Group("/api/v1")
	{
		v1.POST("/register", userController.Register)
		v1.POST("/login", userController.Login)
	}

	auth := v1.Group("/auth")
	auth.Use(middleware.JWTAuthMiddleware())
	{
		auth.GET("/test", func(c *gin.Context) {
			username := c.MustGet("username").(string)
			c.JSON(http.StatusOK, gin.H{"message": "Welcome, " + username + "! You are authorized."})
		})
	}

	// 产品管理（需要身份验证）
	productRoutes := v1.Group("/products")
	productRoutes.Use(middleware.JWTAuthMiddleware())
	{
		productRoutes.POST("/", productController.CreateProduct)
		productRoutes.GET("/:id", productController.GetProduct)
		productRoutes.PUT("/:id", productController.UpdateProduct)
		productRoutes.DELETE("/:id", productController.DeleteProduct)
		productRoutes.GET("/", productController.GetAllProducts)
	}

	// 类别管理（需要身份验证）
	categoryRoutes := v1.Group("/categories")
	categoryRoutes.Use(middleware.JWTAuthMiddleware())
	{
		categoryRoutes.POST("/", productController.CreateCategory)
		categoryRoutes.GET("/:id", productController.GetCategory)
		categoryRoutes.GET("/", productController.GetAllCategories)
	}

	// 购物车管理（需身份验证）
	cartRoutes := v1.Group("/cart")
	cartRoutes.Use(middleware.JWTAuthMiddleware())
	{
		cartRoutes.POST("/items", cartController.AddItemToCart)
		cartRoutes.GET("/items", cartController.GetCartItems)
		cartRoutes.PUT("/items/:product_id", cartController.UpdateCartItemQuantity)
		cartRoutes.DELETE("/items/:product_id", cartController.RemoveItemFromCart)
		cartRoutes.DELETE("/clear", cartController.ClearCart)
	}

	// 订单管理（需要身份验证）
	orderRoutes := v1.Group("/orders")
	orderRoutes.Use(middleware.JWTAuthMiddleware())
	{
		orderRoutes.POST("/", orderController.CreateOrder)
		orderRoutes.GET("/:id", orderController.GetOrder)
		orderRoutes.GET("/", orderController.GetUserOrders)
		orderRoutes.PUT("/:id/status", orderController.UpdateOrderStatus)
	}

	// 优惠券管理（部分功能需身份验证，部分功能需管理员权限）
	couponRoutes := v1.Group("/coupons")
	{
		// 仅限管理员
		couponRoutes.POST("/", middleware.JWTAuthMiddleware(), couponController.CreateCoupon)
		couponRoutes.GET("/:id", middleware.JWTAuthMiddleware(), couponController.GetCoupon)
		couponRoutes.GET("/", middleware.JWTAuthMiddleware(), couponController.GetAllCoupons)

		// 用户操作（需身份验证）
		couponRoutes.POST("/distribute", middleware.JWTAuthMiddleware(), couponController.DistributeCouponToUser)
		couponRoutes.POST("/use", middleware.JWTAuthMiddleware(), couponController.UseCoupon)
		couponRoutes.GET("/my", middleware.JWTAuthMiddleware(), couponController.GetUserCoupons)
	}

	// 用户个人资料管理（需身份验证）
	userProfileRoutes := v1.Group("/profile")
	{
		userProfileRoutes.Use(middleware.JWTAuthMiddleware())
		userProfileRoutes.GET("/", userProfileController.GetUserProfile)
		userProfileRoutes.PUT("/", userProfileController.UpdateUserProfile)
		userProfileRoutes.PUT("/password", userProfileController.ChangePassword)
	}

	// 产品历史管理（需身份验证）
	productHistoryRoutes := v1.Group("/history")
	{
		productHistoryRoutes.Use(middleware.JWTAuthMiddleware())
		productHistoryRoutes.POST("/products/:product_id", productHistoryController.AddProductToHistory)
		productHistoryRoutes.GET("/products", productHistoryController.GetUserProductHistory)
	}

	// 产品收藏管理（需身份验证）
	productFavoriteRoutes := v1.Group("/favorites")
	{
		productFavoriteRoutes.Use(middleware.JWTAuthMiddleware())
		productFavoriteRoutes.POST("/products/:product_id", productFavoriteController.AddToFavorites)
		productFavoriteRoutes.DELETE("/products/:product_id", productFavoriteController.RemoveFromFavorites)
		productFavoriteRoutes.GET("/products", productFavoriteController.GetUserFavorites)
	}

	// 订单评论管理（需身份验证）
	orderReviewRoutes := v1.Group("/reviews")
	{
		orderReviewRoutes.Use(middleware.JWTAuthMiddleware())
		orderReviewRoutes.POST("/", orderReviewController.CreateOrderReview)
		orderReviewRoutes.GET("/:id", orderReviewController.GetOrderReview)
		orderReviewRoutes.GET("/product/:product_id", orderReviewController.GetProductReviews)
		orderReviewRoutes.GET("/my", orderReviewController.GetUserReviews)
	}

	// 支付管理（需身份验证）
	paymentRoutes := v1.Group("/payments")
	{
		paymentRoutes.Use(middleware.JWTAuthMiddleware())
		paymentRoutes.POST("/", paymentController.CreatePayment)
		paymentRoutes.POST("/callback", paymentController.HandlePaymentCallback) // 这可能不需要JWT，取决于网关
		paymentRoutes.GET("/order/:order_id", paymentController.GetPaymentByOrderID)
	}

	// 推荐路由
	recommendationRoutes := r.Group("/recommendations")
	recommendationRoutes.Use(middleware.JWTAuthMiddleware())
	{
		recommendationRoutes.GET("/user", recommendationController.GetUserRecommendations)
		recommendationRoutes.GET("/product/:product_id", recommendationController.GetItemRecommendations)
	}

	// 限时抢购路由
	flashSaleController := controller.NewFlashSaleController()
	flashSaleRoutes := r.Group("/flash-sales")
	flashSaleRoutes.Use(middleware.JWTAuthMiddleware())
	{
		flashSaleRoutes.POST("/", flashSaleController.CreateFlashSale)
		flashSaleRoutes.GET("/:id", flashSaleController.GetFlashSale)
		flashSaleRoutes.GET("/active", flashSaleController.GetAllActiveFlashSales)
		flashSaleRoutes.POST("/participate", flashSaleController.ParticipateInFlashSale)
	}
}
