package repository

import (
	"simplebank/internal/domain"

	"gorm.io/gorm"
)

type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) TransferTx(fromID, toID, amount int64) error {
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
