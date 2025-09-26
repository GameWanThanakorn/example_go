package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httphandlers "backend-challenge/internal/adapters/http"
	"backend-challenge/internal/adapters/repository"
	"backend-challenge/internal/application"
	"backend-challenge/internal/infrastructure/auth"
	"backend-challenge/internal/infrastructure/database"
	"backend-challenge/pkg/config"
	"backend-challenge/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration (Singleton)
	cfg := config.GetInstance()

	// Set Gin mode
	gin.SetMode(cfg.GinMode)

	// Setup database connection (Singleton)
	mongoDB, err := database.GetInstance(cfg.MongoURI, cfg.DBName)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := mongoDB.Close(ctx); err != nil {
			log.Printf("Error closing MongoDB connection: %v", err)
		}
	}()

	// Setup services
	userRepo := repository.NewMongoUserRepository(mongoDB.Database)
	jwtService := auth.NewJWTService(cfg.JWTSecret)
	userService := application.NewUserService(userRepo, jwtService)

	// Setup HTTP router
	router := httphandlers.NewRouter(userService, jwtService)
	router.SetupRoutes()

	// Start background task for user count monitoring
	go startUserCountMonitor(userService)

	// Setup HTTP server
	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router.GetEngine(),
	}

	// Start server in a goroutine
	go func() {
		logger.Info("🚀 Server starting on port", cfg.Port)
		logger.Info("🔗 Health check: http://localhost:" + cfg.Port + "/health")
		logger.Info("📚 API Base URL: http://localhost:" + cfg.Port + "/api/v1")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Failed to start server:", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("🛑 Server shutting down...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown:", err)
		os.Exit(1)
	}

	logger.Info("✅ Server gracefully stopped")
}

// startUserCountMonitor runs a background goroutine that logs user count every 10 seconds
func startUserCountMonitor(userService *application.UserService) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	logger.Info("📊 User count monitor started (logs every 10 seconds)")

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		count, err := userService.GetUserCount(ctx)
		cancel()

		if err != nil {
			logger.Error("❌ Error getting user count:", err)
		} else {
			logger.Info("👥 Current user count:", count)
		}
	}
}
