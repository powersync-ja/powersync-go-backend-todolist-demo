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
		log.Fatalf("Failed to get persistence factory: %v", err)
	}

	persister, err := factory(cfg.Database.URI)
	if err != nil {
		log.Fatalf("Failed to initialize persistence: %v", err)
	}

	// Initialize handlers
	dataHandler := handlers.NewDataHandler(persister)
	authHandler := handlers.NewAuthHandler(cfg)

	// Setup router
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Data endpoints (match Node demo semantics under /api/data)
	dataRoutes := router.Group("/api/data")
	{
		dataRoutes.POST("/", dataHandler.PostBatch)
		dataRoutes.PUT("/", dataHandler.PutEvent)
		dataRoutes.PUT("/checkpoint", dataHandler.PutCheckpoint)
		dataRoutes.PATCH("/", dataHandler.PatchEvent)
		dataRoutes.DELETE("/", dataHandler.DeleteEvent)
	}

	authRoutes := router.Group("/api/auth")
	{
		authRoutes.GET("/token", authHandler.GetToken)
		authRoutes.GET("/keys", authHandler.GetKeys)
	}

	// Start server
	fmt.Printf("Server starting on :6060 with database type: %s\n", cfg.Database.Type)
	if err := router.Run(":6060"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
