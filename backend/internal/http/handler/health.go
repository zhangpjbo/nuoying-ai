package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"nuoying-ai/backend/internal/http/response"
)

func Health(ctx *gin.Context) {
	response.Success(ctx, gin.H{
		"service": "nuoying-api",
		"status":  "ok",
		"time":    time.Now().Format(time.RFC3339),
	})
}
