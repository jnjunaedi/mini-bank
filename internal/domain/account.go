package domain

import (
	"context"
	"time"
)

type Customer struct {
	ID              string    `json:"id"`
	CustomerType    string    `json:"customer_type"`
	TaxID           *string   `json:"tax_id"`
	OfficeAddress   *string   `json:"office_address"`
	IdentityNumber  string    `json:"identity_number"`
	Name            string    `json:"name"`
	PhoneNumber     string    `json:"phone_number"`
	Email           string    `json:"email"`
	Occupation      *string   `json:"occupation"`
	CustomerAddress *string   `json:"customer_address"`
	Pin             string    `json:"-"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Account struct {
	ID             string    `json:"id"`
	AccountNumber  string    `json:"account_number"`
	CustomerID     string    `json:"customer_id"`
	Balance        int64     `json:"balance"`
	Status         string    `json:"status"`
	FailedAttempts int       `json:"failed_attempts"`
	IsBlocked      bool      `json:"is_blocked"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type RegisterRequest struct {
	TaxID           string
	OfficeAddress   string
	IdentityNumber  string
	Name            string
	PhoneNumber     string
	Email           string
	Occupation      string
	CustomerAddress string
	Pin             string
	InitialDeposit  int64
	CustomerType    string
}

type RegisterResponse struct {
	Name           string
	AccountNumber  string
	InitialBalance int64
}

type AccountDetailResponse struct {
	CustomerID    string
	AccountNumber string
	Name          string
	Balance       int64
	Status        string
}

type AccountRepository interface {
	CreateWithTransaction(ctx context.Context, customer Customer, account Account, refID string, rwTxID string) error
	FindByAccountNumber(ctx context.Context, accountNumber string) (Customer, Account, error)
	UpdateStatusAndAttempts(ctx context.Context, accountNumber string, status string, attempts int) error
	VerifyAccount(ctx context.Context, accountNumber, pin string) (bool, error)
}

type AccountUsecase interface {
	Register(ctx context.Context, req RegisterRequest) (RegisterResponse, error)
	CheckProfile(ctx context.Context, accountNumber string) (AccountDetailResponse, error)
}
