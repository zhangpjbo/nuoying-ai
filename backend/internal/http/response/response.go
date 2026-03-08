package response

import "github.com/gin-gonic/gin"

type Result struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(ctx *gin.Context, data interface{}) {
	ctx.JSON(200, Result{Code: 0, Message: "ok", Data: data})
}

func BadRequest(ctx *gin.Context, message string) {
	ctx.JSON(400, Result{Code: 10001, Message: message})
}

func Unauthorized(ctx *gin.Context, message string) {
	ctx.JSON(401, Result{Code: 20001, Message: message})
}

func InternalError(ctx *gin.Context, message string) {
	ctx.JSON(500, Result{Code: 70001, Message: message})
}
