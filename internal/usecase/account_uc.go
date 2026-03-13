package usecase

import (
	"simplebank/internal/domain"
	"simplebank/internal/repository"
)

type AccountUsecase struct {
	account *repository.Account
}

func NewAccountUsecase(account *repository.Account) *AccountUsecase {
	return &AccountUsecase{account: account}
}

func (u *AccountUsecase) AllAccount() []domain.Account {
	return u.account.AllAccount()
}

func (u *AccountUsecase) CreateAccount(owner string, balance int64, currency string) error {
	return u.account.CreateAccount(owner, balance, currency)
}

func (u *AccountUsecase) GetAccount(id int64) (*domain.Account, error) {
	return u.account.GetAccount(id)
}

func (u *AccountUsecase) UpdateAccount(id int64, owner string, balance int64, currency string) error {
	return u.account.UpdateAccount(id, owner, balance, currency)
}

func (u *AccountUsecase) DeleteAccount(id int64) error {
	return u.account.DeleteAccount(id)
}
