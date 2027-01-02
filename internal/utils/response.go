package utils

import "github.com/gin-gonic/gin"

type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Errors  any    `json:"errors"`
}

func Success(c *gin.Context, status int, message string, data any) {
	c.JSON(status, SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(c *gin.Context, status int, message string, errs any) {
	c.JSON(status, ErrorResponse{
		Success: false,
		Message: message,
		Errors:  errs,
	})
}