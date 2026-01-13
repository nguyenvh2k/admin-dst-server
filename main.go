package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"meocoder.me/dst/config"
	_ "meocoder.me/dst/docs"
	"meocoder.me/dst/handler"
	"meocoder.me/dst/middleware"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title DST Admin API
// @version 1.0
// @description Admin API điều khiển DST server
// @BasePath /
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
func main() {
	gin.ForceConsoleColor()
	// gin.SetMode(gin.ReleaseMode)
	_ = godotenv.Load()
	config.Load()

	r := gin.Default()

	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	admin := r.Group("/admin/dst", middleware.ApiKeyAuth())
	{
		admin.GET("/announce", handler.Announce)
		admin.GET("/player_count", handler.PlayerCount)
		admin.GET("/players", handler.Players)
		admin.GET("/status", handler.ServerStatus)
	}

	log.Println("API running on :8186")
	r.Run(":8186")
}
