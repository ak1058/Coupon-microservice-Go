package main

import (
	"log"

	"github.com/ak1058/coupon-service-go/internal/config"
	"github.com/ak1058/coupon-service-go/internal/database"
	"github.com/ak1058/coupon-service-go/internal/handlers"
	"github.com/ak1058/coupon-service-go/internal/models"
	"github.com/ak1058/coupon-service-go/internal/repositories"
	"github.com/ak1058/coupon-service-go/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	if err := database.Connect(cfg.DatabaseURL); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate models
	if err := database.AutoMigrate(&models.Coupon{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Initialize dependencies
	db := database.GetDB()
	couponRepo := repositories.NewCouponRepository(db)
	couponService := services.NewCouponService(couponRepo)
	couponHandler := handlers.NewCouponHandler(couponService)

	// Setup Gin router
	router := gin.Default()

	// API routes
	api := router.Group("/api/v1")
	{
		coupons := api.Group("/coupons")
		{
			// Admin endpoints
			coupons.POST("", couponHandler.CreateCoupon)
			coupons.GET("", couponHandler.GetAllCoupons)
			coupons.GET("/:id", couponHandler.GetCoupon)
			coupons.PUT("/:id", couponHandler.UpdateCoupon)
			coupons.DELETE("/:id", couponHandler.DeleteCoupon)

			// Customer endpoints
			coupons.POST("/applicable-coupons", couponHandler.GetApplicableCoupons)
			coupons.POST("/apply-coupon/:id", couponHandler.ApplyCoupon)
		}
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "coupon-microservice",
		})
	})

	// Start server
	log.Printf("Starting server on port %s...", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
