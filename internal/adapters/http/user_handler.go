package http

import (
	"net/http"
	"strings"

	"backend-challenge/internal/application"
	"backend-challenge/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserHandler handles HTTP requests for user operations
type UserHandler struct {
	userService *application.UserService
	validator   *validator.Validate
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userService *application.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
		validator:   validator.New(),
	}
}

// Register handles user registration
func (h *UserHandler) Register(c *gin.Context) {
	var req domain.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.Register(c.Request.Context(), &req)
	if err != nil {
		switch err {
		case application.ErrEmailAlreadyExists:
			SendError(c, http.StatusConflict, "This email address is already registered. Please use a different email or try logging in.")
		default:
			// Check if it's a database duplicate key error
			if strings.Contains(err.Error(), "email already exists") {
				SendError(c, http.StatusConflict, "This email address is already registered. Please use a different email or try logging in.")
			} else {
				SendError(c, http.StatusInternalServerError, "Internal server error")
			}
		}
		return
	}

	SendSuccess(c, http.StatusCreated, "Successfully", gin.H{"user": user})
}

// Login handles user authentication
func (h *UserHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	response, err := h.userService.Login(c.Request.Context(), &req)
	if err != nil {
		switch err {
		case application.ErrInvalidCredentials:
			SendError(c, http.StatusUnauthorized, "Invalid email or password")
		default:
			SendError(c, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	SendSuccess(c, http.StatusOK, "Successfully", response)
}

// CreateUser handles user creation (admin function)
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req domain.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.CreateUser(c.Request.Context(), &req)
	if err != nil {
		switch err {
		case application.ErrEmailAlreadyExists:
			SendError(c, http.StatusConflict, "This email address is already registered")
		default:
			SendError(c, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	SendSuccess(c, http.StatusCreated, "Successfully", gin.H{"user": user})
}

// GetUser handles retrieving a user by ID
func (h *UserHandler) GetUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid user ID format")
		return
	}

	user, err := h.userService.GetUserByID(c.Request.Context(), id)
	if err != nil {
		switch err {
		case application.ErrUserNotFound:
			SendError(c, http.StatusNotFound, "User not found")
		default:
			SendError(c, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	SendSuccess(c, http.StatusOK, "Successfully", gin.H{"user": user})
}

// GetAllUsers handles retrieving all users with pagination
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	var req domain.GetUsersRequest

	// Bind query parameters (optional)
	if err := c.ShouldBindQuery(&req); err != nil {
		SendError(c, http.StatusBadRequest, "Invalid query parameters")
		return
	}

	// Set defaults if not provided
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	// Validate request (only validate if values are provided)
	if req.Page > 0 || req.Limit > 0 || req.Search != "" || req.SortBy != "" || req.Order != "" {
		if err := h.validator.Struct(&req); err != nil {
			SendError(c, http.StatusBadRequest, err.Error())
			return
		}
	}

	users, pagination, err := h.userService.GetUsersWithPagination(c.Request.Context(), &req)
	if err != nil {
		SendError(c, http.StatusInternalServerError, "Internal server error")
		return
	}

	SendSuccessWithPagination(c, http.StatusOK, "Successfully", gin.H{
		"users": users,
	}, pagination)
}

// UpdateUser handles updating a user
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid user ID format")
		return
	}

	var req domain.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.UpdateUser(c.Request.Context(), id, &req)
	if err != nil {
		switch err {
		case application.ErrUserNotFound:
			SendError(c, http.StatusNotFound, "User not found")
		case application.ErrEmailAlreadyExists:
			SendError(c, http.StatusConflict, "This email address is already registered")
		default:
			SendError(c, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	SendSuccess(c, http.StatusOK, "Successfully", gin.H{"user": user})
}

// DeleteUser handles deleting a user
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		SendError(c, http.StatusBadRequest, "Invalid user ID format")
		return
	}

	err = h.userService.DeleteUser(c.Request.Context(), id)
	if err != nil {
		switch err {
		case application.ErrUserNotFound:
			SendError(c, http.StatusNotFound, "User not found")
		default:
			SendError(c, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	SendSuccess(c, http.StatusOK, "Successfully", nil)
}
