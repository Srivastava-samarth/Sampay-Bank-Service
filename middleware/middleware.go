package middleware

import (
	"context"
	"sampay-bank/config"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	config *config.InternalConfig
}

func NewAuthMiddleware(cfg *config.InternalConfig) *AuthMiddleware {
	return &AuthMiddleware{
		config: cfg,
	}
}

func(m *AuthMiddleware) RequestTimeout(timeout time.Duration) gin.HandlerFunc {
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

func(m *AuthMiddleware) ValidateXApiKey() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ctx.GetHeader("X-API-Key") != m.config.XAPIKey {
			ctx.AbortWithStatus(401)
			return
		}
		ctx.Next()
	}
}
