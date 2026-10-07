package middleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestTimeout(timeout time.Duration) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		requestCtx, cancel := context.WithTimeout(
			ctx.Request.Context(),
			timeout,
		)
		defer cancel()

		ctx.Request = ctx.Request.WithContext(requestCtx)

		ctx.Next()
	}
}

func ValidateXApiKey(apiKey string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ctx.GetHeader("X-API-Key") != apiKey {
			ctx.AbortWithStatus(401)
			return
		}
		ctx.Next()
	}
}
