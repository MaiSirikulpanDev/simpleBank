package main

import (
	"simplebank/internal/delivery/http"
	"simplebank/internal/repository"
	"simplebank/internal/usecase"
	"simplebank/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	db := database.Connect()
	stock := repository.NewStock(db)
	transferUC := usecase.NewTransferUsecase(stock)
	accountUC := usecase.NewAccountUsecase(repository.NewAccount(db))
	handlerAccount := &http.AccountHandler{UC: *accountUC}
	handlerTransfer := &http.TransferHandler{UC: *transferUC}

	const accountPath = "/accounts/:id"
	r := gin.Default()
	r.POST("/transfers", handlerTransfer.CreateTransfer)
	r.GET(accountPath, handlerAccount.GetAccount)
	r.GET("/accounts", handlerAccount.AllAccount)
	r.POST("/accounts", handlerAccount.CreateAccount)
	r.PUT(accountPath, handlerAccount.UpdateAccount)
	r.DELETE(accountPath, handlerAccount.DeleteAccount)
	r.Run(":8080")
}
