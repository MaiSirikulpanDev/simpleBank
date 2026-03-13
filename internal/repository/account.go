package repository

import (
	"errors"
	"simplebank/internal/domain"

	"gorm.io/gorm"
)

type Account struct {
	db *gorm.DB
}

func (a *Account) AllAccount() []domain.Account {
	var accounts []domain.Account
	a.db.Find(&accounts)
	return accounts
}

func NewAccount(db *gorm.DB) *Account {
	return &Account{db: db}
}

func (a *Account) CreateAccount(owner string, balance int64, currency string) error {
	return a.db.Create(&domain.Account{Owner: owner, Balance: balance, Currency: currency}).Error
}

func (a *Account) GetAccount(id int64) (*domain.Account, error) {
	var account domain.Account
	if err := a.db.First(&account, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("account not found")
		}
		return nil, err
	}
	return &account, nil
}

func (a *Account) UpdateAccount(id int64, owner string, balance int64, currency string) error {
	return a.db.Model(&domain.Account{}).Where("id = ?", id).Updates(domain.Account{Owner: owner, Balance: balance, Currency: currency}).Error
}

func (a *Account) DeleteAccount(id int64) error {
	return a.db.Delete(&domain.Account{}, id).Error
}
