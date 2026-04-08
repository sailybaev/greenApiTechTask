package router

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/sailybaev/greenapi/internal/config"
	"github.com/sailybaev/greenapi/internal/handlers"
	"github.com/sailybaev/greenapi/internal/services"
)

func New(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{cfg.AllowedOrigin},
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
		AllowHeaders: []string{"Content-Type"},
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	svc := services.NewGreenAPIService(cfg.GreenAPIURL)
	h := handlers.NewGreenAPIHandler(svc)

	api := r.Group("/api")
	{
		api.POST("/getSettings", h.GetSettings)
		api.POST("/getStateInstance", h.GetStateInstance)
		api.POST("/sendMessage", h.SendMessage)
		api.POST("/sendFileByUrl", h.SendFileByURL)
	}

	return r
}
