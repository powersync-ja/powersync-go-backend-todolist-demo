package main

import (
	"fmt"
	"log"
	"time"

	"powersync-go-backend-todolist-demo/internal/config"
	"powersync-go-backend-todolist-demo/internal/handlers"
	"powersync-go-backend-todolist-demo/internal/persistence"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	factory, err := persistence.GetFactory(cfg.Database.Type)
	if err != nil {
		log.Fatalf("[FATAL] Failed to get persistence factory: %v", err)
	}

	persister, err := factory(cfg.Database.URI)
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize persistence: %v", err)
	}

	log.Printf("[INFO] Golang backend demo using %s", cfg.Database.Type)

	dataHandler := handlers.NewDataHandler(persister)
	authHandler := handlers.NewAuthHandler(cfg)

	router := gin.New()
	router.RedirectTrailingSlash = false
	router.Use(gin.Recovery())

	router.Use(func(c *gin.Context) {
		t1 := time.Now()
		c.Next()
		latency := time.Since(t1)
		log.Printf("[REQUEST] %s %s %d %s", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), latency)
	})

	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	router.Use(cors.New(corsConfig))

	router.POST("/api/data", dataHandler.PostBatch)
	router.PUT("/api/data", dataHandler.PutEvent)
	router.PATCH("/api/data", dataHandler.PatchEvent)
	router.DELETE("/api/data", dataHandler.DeleteEvent)
	router.PUT("/api/data/checkpoint", dataHandler.PutCheckpoint)

	authRoutes := router.Group("/api/auth")
	{
		authRoutes.GET("/token", authHandler.GetToken)
		authRoutes.GET("/keys", authHandler.GetKeys)
	}

	serverAddr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("[INFO] Server starting on %s with database type: %s", serverAddr, cfg.Database.Type)
	if err := router.Run(serverAddr); err != nil {
		log.Fatalf("[FATAL] Failed to start server: %v", err)
	}
}
