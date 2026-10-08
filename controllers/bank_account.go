package controllers

import (
	"net/http"
	"sampay-bank/dto"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (c *Controllers) GetBankAccount() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		id := ctx.Param("id")
		parsedID, errP := uuid.Parse(id)
		if errP != nil {
			dto.Fail(
				ctx,
				http.StatusBadRequest,
				"PARSING_ERROR",
				errP.Error(),
			)
			return
		}

		bankAccount, errBA := c.Services.GetBankAccount(ctx, parsedID)
		if errBA != nil {
			dto.Fail(
				ctx,
				http.StatusInternalServerError,
				"ERROR_FETCHING_BANK_ACCOUNT",
				errBA.Error(),
			)
			return
		}

		dto.Respond(
			ctx,
			http.StatusOK,
			bankAccount,
		)
	}
}

func (c *Controllers) GetBankAccountsByIDs() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		var request []uuid.UUID
		if err := ctx.ShouldBindJSON(&request); err != nil {
			dto.Fail(
				ctx,
				http.StatusBadRequest,
				"INVALID_REQUEST",
				err.Error(),
			)
			return
		}

		bankAccounts, errBA := c.Services.GetBankAccountsByIDs(ctx, request)
		if errBA != nil {
			dto.Fail(
				ctx,
				http.StatusInternalServerError,
				"ERROR_FETCHING_BANK_ACCOUNTS",
				errBA.Error(),
			)
			return
		}
		dto.Respond(
			ctx,
			http.StatusOK,
			bankAccounts,
		)
	}
}

func (c *Controllers) GetBankAccounts() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		bankAccounts, errBA := c.Services.ListBankAccounts(ctx)
		if errBA != nil {
			dto.Fail(
				ctx,
				http.StatusInternalServerError,
				"ERROR_FETCHING_BANK_ACCOUNTS",
				errBA.Error(),
			)
			return
		}

		dto.Respond(
			ctx,
			http.StatusOK,
			bankAccounts,
		)
	}
}