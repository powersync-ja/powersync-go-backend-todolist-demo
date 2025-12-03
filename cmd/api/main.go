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
	// Load configuration
	cfg := config.Load()

	// Initialize persistence layer
	factory, err := persistence.GetFactory(cfg.Database.Type)
	if err != nil {
		log.Fatalf("[FATAL] Failed to get persistence factory: %v", err)
	}

	persister, err := factory(cfg.Database.URI)
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize persistence: %v", err)
	}

	// Initialize handlers
	dataHandler := handlers.NewDataHandler(persister)
	authHandler := handlers.NewAuthHandler(cfg)

	// Setup router
	router := gin.New() // Use gin.New() instead of gin.Default() to have more control over middleware
	router.RedirectTrailingSlash = false // Do not redirect for trailing slashes
	router.Use(gin.Recovery()) // Add the recovery middleware

	// Custom logger middleware
	router.Use(func(c *gin.Context) {
		t1 := time.Now()
		c.Next()
		latency := time.Since(t1)
		log.Printf("[REQUEST] %s %s %d %s", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), latency)
	})
	// Allow all CORS for development purposes
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	router.Use(cors.New(corsConfig))

	// Data routes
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

	// Start server
	serverAddr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("[INFO] Server starting on %s with database type: %s", serverAddr, cfg.Database.Type)
	if err := router.Run(serverAddr); err != nil {
		log.Fatalf("[FATAL] Failed to start server: %v", err)
	}
}
