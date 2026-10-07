package controllers

import "github.com/gin-gonic/gin"

func (c *Controllers) GetBankAccount() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		// Example of using the configuration
		xAPIKey := c.cfg.Internal.XAPIKey
		_ = xAPIKey // Do something with the API key, e.g., validate it

		ctx.JSON(200, gin.H{
			"message": "GetBankAccount",
		})
	}
}

func (c *Controllers) GetBankAccounts() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		// Example of using the configuration
		xAPIKey := c.cfg.Internal.XAPIKey
		_ = xAPIKey // Do something with the API key, e.g., validate it

		ctx.JSON(200, gin.H{
			"message": "GetBankAccounts",
		})
	}
}