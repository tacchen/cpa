package api

import (
	"xhl_cpa_mini/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "xhl_cpa_mini/docs"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// API v1 Group
	v1 := r.Group("/api/v1")
	{
		// Auth routes (Public)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", Register)
			auth.POST("/login", Login)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth())
		{
			feeds := protected.Group("/feeds")
			{
				feeds.POST("", CreateFeed)
				feeds.GET("", GetFeeds)
				feeds.PUT("/:id", UpdateFeed)
				feeds.DELETE("/:id", DeleteFeed)
				feeds.POST("/refresh", RefreshFeeds)
			}

			news := protected.Group("/news")
			{
				news.GET("", GetNews)
				news.GET("/:id", GetNewsDetail)
				news.POST("/:id/analyze", AnalyzeNews)
				news.DELETE("/:id", DeleteNews)
			}
		}
	}

	return r
}
