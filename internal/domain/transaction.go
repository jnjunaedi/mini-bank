package domain

import (
	"context"
	"time"
)

type Transaction struct {
	ID                       string
	ReferenceID              string
	AccountNumber            string
	TransactionType          string
	TransactionCategory      string
	Amount                   int64
	DestinationAccountNumber string
	TotalBalance             int64
	Description              string
	CreatedAt                time.Time
}

type AccountProfileResult struct {
	AccountNumber string
	Name          string
	Status        string
}

type VerifyPINResult struct {
	IsValid    bool
	CustomerID string
	Message    string
}

type CashTransactionRequest struct {
	AccountNumber string
	PIN           string
	Amount        int64
	Description   string
}

type TransferRequest struct {
	SenderAccountNumber   string
	PIN                   string
	ReceiverAccountNumber string
	Amount                int64
}

type SalaryItem struct {
	EmployeeAccountNumber string
	SalaryAmount          int64
}

type BatchSalaryRequest struct {
	CompanyAccountNumber string
	CompanyName          string
	CompanyPIN           string
	EmployeeList         []SalaryItem
}

type CashTransactionResponse struct {
	TransactionID string
	AccountNumber string
	TotalBalance  int64
	Message       string
}

type BatchSalaryResponse struct {
	Status              string
	TotalProcessed      int32
	TotalFundsWithdrawn int64
	Message             string
}

type TransferResponse struct {
	TransactionID    string
	RemainingBalance int64
	Message          string
}

type TransactionRepository interface {
	SaveTransaction(ctx context.Context, transaction Transaction) (int64, error)
	CashWithdrawal(ctx context.Context, transaction Transaction) (int64, error)
	Transfer(ctx context.Context, senderTransaction, receiverTransaction Transaction) (int64, error)
	SaveBatchSalary(ctx context.Context, companyAccountNumber string, totalSalaryFunds int64, listTx []Transaction) (int32, error)
}

type TransactionUsecase interface {
	CashDeposit(ctx context.Context, req CashTransactionRequest) (CashTransactionResponse, error)
	CashWithdrawal(ctx context.Context, req CashTransactionRequest) (CashTransactionResponse, error)
	Transfer(ctx context.Context, req TransferRequest) (TransferResponse, error)
	ProcessBatchSalary(ctx context.Context, req BatchSalaryRequest) (BatchSalaryResponse, error)
}
