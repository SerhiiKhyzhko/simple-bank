package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/SerhiiKhyzhko/simplebank/db/sqlc"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type transferRequest struct {
	FromAccountID int64  `form:"from_account_id" binding:"required,min=1"`
	ToAccountID   int64  `form:"to_account_id" binding:"required,min=1"`
	Amount        int64  `form:"amount" binding:"required,gt=0"`
	Curency       string `json:"curency" binding:"required,currency"`
}

func (server *Server) createTransfer(ctx *gin.Context) {
	var req transferRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponce(err))
		return
	}

	if !server.validateAccount(ctx, req.FromAccountID, req.Curency) {
		return
	}

	if !server.validateAccount(ctx, req.ToAccountID, req.Curency) {
		return
	}

	arg := sqlc.TransferTxParams{
		FromAccountID: req.FromAccountID,
		ToAccountID:   req.ToAccountID,
		Amount:        req.Amount,
	}

	account, err := server.store.TransferTx(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponce(err))
		return
	}

	ctx.JSON(http.StatusOK, account)
}

func (server *Server) validateAccount(ctx *gin.Context, accountID int64, currency string) bool {
	account, err := server.store.GetAccount(ctx, accountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			ctx.JSON(http.StatusNotFound, errorResponce(err))
			return false
		}

		ctx.JSON(http.StatusInternalServerError, errorResponce(err))
		return false
	}

	if account.Currency != currency {
		err := fmt.Errorf("account [%d] currency missmatch %s vs %s", accountID, account.Currency, currency)
		ctx.JSON(http.StatusBadRequest, err)
		return false
	}

	return true
}
