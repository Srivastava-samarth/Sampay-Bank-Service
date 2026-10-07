package routes

import (
	"github.com/gin-gonic/gin"
)

func (r *Router) RegisterRoutes(
	router *gin.RouterGroup,
	authMiddleware gin.HandlerFunc,
) {
	bankAccountGroup := router.Group("/bank-accounts")

	bankAccountGroup.GET("/:id", r.Controller.GetBankAccount(),
		r.Middlewares.ValidateXApiKey(),
	)

	bankAccountGroup.GET("/", r.Controller.GetBankAccounts(),
		r.Middlewares.ValidateXApiKey(),
	)

	bankAccountGroup.GET("/merchant", r.Controller.GetBankAccountsByIDs(),
		r.Middlewares.ValidateXApiKey(),
	)

}
