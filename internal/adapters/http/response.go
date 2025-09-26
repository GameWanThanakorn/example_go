package http

import (
	"github.com/gin-gonic/gin"
)

// APIResponse represents standardized API response format
type APIResponse struct {
	Status StatusInfo  `json:"status"`
	Data   interface{} `json:"data,omitempty"`
}

// APIResponseWithPagination represents API response with pagination metadata
type APIResponseWithPagination struct {
	Status     StatusInfo  `json:"status"`
	Data       interface{} `json:"data,omitempty"`
	Pagination interface{} `json:"pagination,omitempty"`
}

// StatusInfo contains status information
type StatusInfo struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// SuccessResponse creates a successful response
func SuccessResponse(code int, message string, data interface{}) APIResponse {
	return APIResponse{
		Status: StatusInfo{
			Code:    code,
			Message: message,
		},
		Data: data,
	}
}

// ErrorResponse creates an error response
func ErrorResponse(code int, message string) APIResponse {
	return APIResponse{
		Status: StatusInfo{
			Code:    code,
			Message: message,
		},
	}
}

// SuccessResponseWithPagination creates a successful response with pagination
func SuccessResponseWithPagination(code int, message string, data interface{}, pagination interface{}) APIResponseWithPagination {
	return APIResponseWithPagination{
		Status: StatusInfo{
			Code:    code,
			Message: message,
		},
		Data:       data,
		Pagination: pagination,
	}
}

// SendSuccess sends success response
func SendSuccess(c *gin.Context, code int, message string, data interface{}) {
	c.JSON(code, SuccessResponse(code, message, data))
}

// SendSuccessWithPagination sends success response with pagination metadata
func SendSuccessWithPagination(c *gin.Context, code int, message string, data interface{}, pagination interface{}) {
	c.JSON(code, SuccessResponseWithPagination(code, message, data, pagination))
}

// SendError sends error response
func SendError(c *gin.Context, code int, message string) {
	c.JSON(code, ErrorResponse(code, message))
}
