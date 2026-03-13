package repository

import (
	"simplebank/internal/domain"

	"gorm.io/gorm"
)

type Stock struct {
	db *gorm.DB
}

func NewStock(db *gorm.DB) *Stock {
	return &Stock{db: db}
}

func (s *Stock) TransferTx(fromID, toID, amount int64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		s.db.Create(
			&domain.Transfer{
				FromAccountID: fromID,
				ToAccountID:   toID,
				Amount:        amount,
			},
		)
		return nil
	})
}
