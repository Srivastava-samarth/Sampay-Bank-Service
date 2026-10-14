package routes

import (
	"github.com/gin-gonic/gin"
)

func (r *Router) RegisterRoutes(
	router *gin.RouterGroup,
	authMiddleware gin.HandlerFunc,
) {
	bankAccountGroup := router.Group("/bank-accounts")

	bankAccountGroup.GET(
		"/:id",
		r.Middlewares.ValidateXApiKey(),
		r.Controller.GetBankAccount(),
	)

	bankAccountGroup.GET("/", r.Controller.GetBankAccounts(),
		r.Middlewares.ValidateXApiKey(),
	)

	bankAccountGroup.GET("/merchant", r.Controller.GetBankAccountsByIDs(),
		r.Middlewares.ValidateXApiKey(),
	)

	bankAccountGroup.PATCH("/:bank_account_id/status",
		r.Middlewares.ValidateXApiKey(),
		r.Controller.UpdateBankAccountStatus(),
	)

	bankAccountGroup.PATCH("/:bank_account_id/balance",
		r.Middlewares.ValidateXApiKey(),
		r.Controller.UpdateBankAccountBalance(),
	)

}
