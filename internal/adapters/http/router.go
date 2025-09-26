package http

import (
	"backend-challenge/internal/application"
	"backend-challenge/internal/infrastructure/auth"
	"backend-challenge/pkg/middleware"

	"github.com/gin-gonic/gin"
)

// Router sets up HTTP routes
type Router struct {
	engine      *gin.Engine
	userHandler *UserHandler
	jwtService  *auth.JWTService
}

// NewRouter creates a new router instance
func NewRouter(userService *application.UserService, jwtService *auth.JWTService) *Router {
	engine := gin.New()

	// Global middleware
	engine.Use(middleware.Logger())
	engine.Use(middleware.CORS())
	engine.Use(middleware.ErrorHandler())

	userHandler := NewUserHandler(userService)

	return &Router{
		engine:      engine,
		userHandler: userHandler,
		jwtService:  jwtService,
	}
}

// SetupRoutes configures all routes
func (r *Router) SetupRoutes() {
	// Health check
	r.engine.GET("/health", func(c *gin.Context) {
		SendSuccess(c, 200, "Backend Challenge API is running", gin.H{
			"service":   "backend-challenge",
			"version":   "1.0.0",
			"timestamp": "2025-09-26T15:00:00Z",
		})
	})

	// API v1 routes
	v1 := r.engine.Group("/api/v1")
	{
		// Public routes (no authentication required)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", r.userHandler.Register)
			auth.POST("/login", r.userHandler.Login)
		}

		// Protected routes (authentication required)
		protected := v1.Group("/")
		protected.Use(middleware.JWTAuth(r.jwtService))
		{
			// User management
			users := protected.Group("/users")
			{
				users.POST("", r.userHandler.CreateUser)
				users.GET("", r.userHandler.GetAllUsers)
				users.GET("/:id", r.userHandler.GetUser)
				users.PUT("/:id", r.userHandler.UpdateUser)
				users.DELETE("/:id", r.userHandler.DeleteUser)
			}
		}
	}
}

// GetEngine returns the Gin engine instance
func (r *Router) GetEngine() *gin.Engine {
	return r.engine
}
