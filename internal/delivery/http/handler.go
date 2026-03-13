package http

import (
	"net/http"
	"simplebank/internal/usecase"

	"github.com/gin-gonic/gin"
)

type TransferHandler struct {
	UC usecase.TransferUsecase
}

type AccountHandler struct {
	UC usecase.AccountUsecase
}

func (h *TransferHandler) CreateTransfer(c *gin.Context) {
	var req struct {
		FromAccountID int64 `json:"from_account_id" binding:"required"`
		ToAccountID   int64 `json:"to_account_id" binding:"required"`
		Amount        int64 `json:"amount" binding:"required,gt=0"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.UC.ExecuteTransfer(req.FromAccountID, req.ToAccountID, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h *AccountHandler) AllAccount(c *gin.Context) {
	accounts := h.UC.AllAccount()
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": accounts})
}

func (h *AccountHandler) GetAccount(c *gin.Context) {
	var req struct {
		ID int64 `uri:"id" binding:"required"`
	}

	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account, err := h.UC.GetAccount(req.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": account})
}

func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var req struct {
		Owner    string `json:"owner" binding:"required"`
		Balance  int64  `json:"balance" binding:"required"`
		Currency string `json:"currency" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.UC.CreateAccount(req.Owner, req.Balance, req.Currency)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h *AccountHandler) UpdateAccount(c *gin.Context) {
	var reqURI struct {
		ID int64 `uri:"id" binding:"required"`
	}
	if err := c.ShouldBindUri(&reqURI); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var reqBody struct {
		Owner    string `json:"owner" binding:"required"`
		Balance  int64  `json:"balance" binding:"required"`
		Currency string `json:"currency" binding:"required"`
	}
	if err := c.ShouldBindJSON(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.UC.UpdateAccount(reqURI.ID, reqBody.Owner, reqBody.Balance, reqBody.Currency)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h *AccountHandler) DeleteAccount(c *gin.Context) {
	var req struct {
		ID int64 `uri:"id" binding:"required"`
	}

	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.UC.DeleteAccount(req.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}
