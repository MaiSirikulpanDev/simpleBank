package usecase

import (
	"errors"
	"simplebank/internal/repository"
)

type TransferUsecase struct {
	stock *repository.Stock
}

func NewTransferUsecase(stock *repository.Stock) *TransferUsecase {
	return &TransferUsecase{stock: stock}
}

func (u *TransferUsecase) ExecuteTransfer(fromID, toID, amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	return u.stock.TransferTx(fromID, toID, amount)
}
