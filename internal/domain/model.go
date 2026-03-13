package domain

import "time"

type Account struct {
	ID        int64     `gorm:"primaryKey"`
	Owner     string    `gorm:"not null"`
	Balance   int64     `gorm:"not null"`
	Currency  string    `gorm:"not null"`
	CreatedAt time.Time `gorm:"default:now()"`
}

type Entry struct {
	ID        int64 `gorm:"primaryKey"`
	AccountID int64 `gorm:"not null"`
	Amount    int64 `gorm:"not null"`
	CreatedAt time.Time
}

type Transfer struct {
	ID            int64 `gorm:"primaryKey"`
	FromAccountID int64 `gorm:"not null"`
	ToAccountID   int64 `gorm:"not null"`
	Amount        int64 `gorm:"not null"`
	CreatedAt     time.Time
}