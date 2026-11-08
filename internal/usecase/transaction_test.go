package usecase_test

import (
	"context"
	"fmt"
	"mini-bank/internal/domain"
	mRepoAccount "mini-bank/internal/repository/mocks"
	mRepoTx "mini-bank/internal/repository/mocks"
	"mini-bank/internal/usecase"
	mPassword "mini-bank/pkg/security/mocks"
	mID "mini-bank/pkg/utils/mocks"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestTransactionUsecase_CashDeposit(t *testing.T) {
	mockRepoTx := mRepoTx.NewTransactionRepository(t)
	mockRepoAccount := mRepoAccount.NewAccountRepository(t)
	mockID := mID.NewIDGenerator(t)
	mockPassword := mPassword.NewPassword(t)

	refID := "ref-uuid-123"
	txID := "tx-uuid-123"
	pin := "pin-123"
	accountNumber := "gen-account-number-123"
	var amount int64 = 1000000

	dummyCashTxReq := domain.CashTransactionRequest{
		AccountNumber: accountNumber,
		PIN:           pin,
		Amount:        amount,
	}

	dummyTx := domain.Transaction{
		ID:                  txID,
		ReferenceID:         refID,
		AccountNumber:       accountNumber,
		TransactionType:     "IN",
		TransactionCategory: "DEPOSIT",
		Amount:              amount,
		Description:         "Setor Tunai Mandiri",
	}

	dummyCashTxRes := domain.CashTransactionResponse{
		TransactionID: txID,
		AccountNumber: accountNumber,
		TotalBalance:  amount,
		Message:       "Setor tunai berhasil diproses",
	}

	mockRepoAccount.On("VerifyAccount", mock.Anything, mock.Anything, mock.Anything).Return(true, nil)

	mockID.On("GenerateUUID").Return(txID, nil).Once()

	mockID.On("GenerateUUID").Return(refID, nil).Once()

	mockRepoTx.On("SaveTransaction", mock.Anything, mock.MatchedBy(func(t domain.Transaction) bool {
		return t.ID == dummyTx.ID && t.ReferenceID == dummyTx.ReferenceID && t.AccountNumber == dummyTx.AccountNumber && t.TransactionType == dummyTx.TransactionType && t.TransactionCategory == dummyTx.TransactionCategory && t.Amount == dummyTx.Amount && t.Description == dummyTx.Description
	})).Return(amount, nil)

	uc := usecase.NewTransactionUsecase(mockRepoTx, mockRepoAccount, mockID, mockPassword)
	ctx := context.Background()

	res, err := uc.CashDeposit(ctx, dummyCashTxReq)

	assert.NoError(t, err)
	assert.Equal(t, dummyCashTxRes, res)

	mockRepoTx.AssertExpectations(t)
	mockRepoAccount.AssertExpectations(t)
	mockID.AssertExpectations(t)
	mockPassword.AssertExpectations(t)
}

func TestTransactionUsecase_CashWithdrawal(t *testing.T) {
	mockRepoTx := mRepoTx.NewTransactionRepository(t)
	mockRepoAccount := mRepoAccount.NewAccountRepository(t)
	mockID := mID.NewIDGenerator(t)
	mockPassword := mPassword.NewPassword(t)

	refID := "ref-uuid-123"
	txID := "tx-uuid-123"
	pin := "pin-123"
	accountNumber := "gen-account-number-123"
	var amount int64 = 1000000

	dummyCashTxReq := domain.CashTransactionRequest{
		AccountNumber: accountNumber,
		PIN:           pin,
		Amount:        amount,
	}

	dummyTx := domain.Transaction{
		ID:                  txID,
		ReferenceID:         refID,
		AccountNumber:       accountNumber,
		TransactionType:     "OUT",
		TransactionCategory: "WITHDRAWAL",
		Amount:              amount,
		Description:         "Tarik Tunai Mandiri",
	}

	var totalBalance int64 = amount * 1

	dummyCashTxRes := domain.CashTransactionResponse{
		TransactionID: txID,
		AccountNumber: accountNumber,
		TotalBalance:  totalBalance,
		Message:       "Tarik tunai berhasil diproses",
	}

	mockRepoAccount.On("VerifyAccount", mock.Anything, mock.Anything, mock.Anything).Return(true, nil)

	mockID.On("GenerateUUID").Return(txID, nil).Once()

	mockID.On("GenerateUUID").Return(refID, nil).Once()

	mockRepoTx.On("CashWithdrawal", mock.Anything, mock.MatchedBy(func(t domain.Transaction) bool {
		return t.ID == dummyTx.ID && t.ReferenceID == dummyTx.ReferenceID && t.AccountNumber == dummyTx.AccountNumber && t.TransactionType == dummyTx.TransactionType && t.TransactionCategory == dummyTx.TransactionCategory && t.Amount == dummyTx.Amount && t.Description == dummyTx.Description
	})).Return(totalBalance, nil)

	uc := usecase.NewTransactionUsecase(mockRepoTx, mockRepoAccount, mockID, mockPassword)
	ctx := context.Background()

	res, err := uc.CashWithdrawal(ctx, dummyCashTxReq)

	assert.NoError(t, err)
	assert.Equal(t, dummyCashTxRes, res)

	mockRepoTx.AssertExpectations(t)
	mockRepoAccount.AssertExpectations(t)
	mockID.AssertExpectations(t)
	mockPassword.AssertExpectations(t)
}

func TestTransactionUsecase_Transfer(t *testing.T) {
	mockRepoTx := mRepoTx.NewTransactionRepository(t)
	mockRepoAccount := mRepoAccount.NewAccountRepository(t)
	mockID := mID.NewIDGenerator(t)
	mockPassword := mPassword.NewPassword(t)

	senderAccountNumber := "12345678910"
	receiverAccountNumber := "1234567898"

	senderID := "sender-uuid-123"
	receiverID := "recv-uuid-123"

	refID := "ref-uuid-123"
	accountID := "account-uuid-123"
	receiverPin := "recv-pin-123"
	senderPin := "sender-pin-123"

	stringPtr := func(str string) *string {
		return &str
	}

	tfReq := domain.TransferRequest{
		SenderAccountNumber:   senderAccountNumber,
		PIN:                   senderPin,
		ReceiverAccountNumber: receiverAccountNumber,
		Amount:                50000000,
	}

	dummySenderCustomer := domain.Customer{
		CustomerType:    "INDIVIDUAL",
		IdentityNumber:  "3171012345670001",
		Name:            "Budi Santoso",
		PhoneNumber:     "081234567890",
		Email:           "budi.santoso@email.com",
		Pin:             senderPin,
		Occupation:      stringPtr("Karyawan Swasta"),
		CustomerAddress: stringPtr("Jl. Kebon Jeruk No. 12, Jakarta Barat"),
		TaxID:           nil,
		OfficeAddress:   nil,
	}

	dummySenderAccount := domain.Account{
		ID:             accountID,
		AccountNumber:  senderAccountNumber,
		Balance:        500000,
		Status:         "ACTIVE",
		FailedAttempts: 0,
		IsBlocked:      false,
	}

	dummyReceiverCustomer := domain.Customer{
		CustomerType:    "INDIVIDUAL",
		IdentityNumber:  "3152397917312391",
		Name:            "Maryati",
		PhoneNumber:     "08198787665",
		Email:           "maryati@email.com",
		Pin:             receiverPin,
		Occupation:      stringPtr("Karyawan Swasta"),
		CustomerAddress: stringPtr("Jl. Jeruk No. 102, Bandung Barat"),
		TaxID:           nil,
		OfficeAddress:   nil,
	}

	dummyReceiverAccount := domain.Account{
		ID:             accountID,
		AccountNumber:  receiverAccountNumber,
		Balance:        500000,
		Status:         "ACTIVE",
		FailedAttempts: 0,
		IsBlocked:      false,
	}

	senderDescription := "Transfer ke " + receiverAccountNumber + " " + dummyReceiverCustomer.Name
	receiverDescription := "Transfer dari " + senderAccountNumber + " " + dummySenderCustomer.Name

	transactionSender := domain.Transaction{
		ID:                       senderID,
		ReferenceID:              refID,
		AccountNumber:            senderAccountNumber,
		TransactionType:          "OUT",
		TransactionCategory:      "TRANSFER",
		Amount:                   tfReq.Amount,
		DestinationAccountNumber: receiverAccountNumber,
		Description:              senderDescription,
	}

	transactionReceiver := domain.Transaction{
		ID:                       receiverID,
		ReferenceID:              refID,
		AccountNumber:            receiverAccountNumber,
		TransactionType:          "IN",
		TransactionCategory:      "TRANSFER",
		Amount:                   tfReq.Amount,
		DestinationAccountNumber: senderAccountNumber,
		Description:              receiverDescription,
	}

	var senderBalance int64 = 10000000

	tfRes := domain.TransferResponse{
		TransactionID:    refID,
		RemainingBalance: senderBalance,
		Message:          fmt.Sprintf("Transfer sukses ke %s sebesar Rp%d", dummyReceiverCustomer.Name, tfReq.Amount),
	}

	mockRepoAccount.On("VerifyAccount", mock.Anything, mock.Anything, mock.Anything).Return(true, nil)

	mockRepoAccount.On("FindByAccountNumber", mock.Anything, mock.Anything).Return(dummySenderCustomer, dummySenderAccount, nil).Once()

	mockRepoAccount.On("FindByAccountNumber", mock.Anything, mock.Anything).Return(dummyReceiverCustomer, dummyReceiverAccount, nil).Once()

	mockID.On("GenerateUUID").Return(refID, nil).Once()

	mockID.On("GenerateUUID").Return(senderID, nil).Once()

	mockID.On("GenerateUUID").Return(receiverID, nil).Once()

	mockRepoTx.On("Transfer", mock.Anything, mock.MatchedBy(func(s domain.Transaction) bool {
		return s.AccountNumber == transactionSender.AccountNumber && s.TransactionType == transactionSender.TransactionType && s.TransactionCategory == transactionSender.TransactionCategory && s.Amount == transactionSender.Amount && s.DestinationAccountNumber == transactionSender.DestinationAccountNumber
	}), mock.MatchedBy(func(r domain.Transaction) bool {
		return r.AccountNumber == transactionReceiver.AccountNumber && r.TransactionType == transactionReceiver.TransactionType && r.TransactionCategory == transactionReceiver.TransactionCategory && r.Amount == transactionReceiver.Amount && r.DestinationAccountNumber == transactionReceiver.DestinationAccountNumber
	})).Return(senderBalance, nil)

	uc := usecase.NewTransactionUsecase(mockRepoTx, mockRepoAccount, mockID, mockPassword)
	ctx := context.Background()

	res, err := uc.Transfer(ctx, tfReq)

	assert.NoError(t, err)
	assert.Equal(t, tfRes, res)

	mockRepoTx.AssertExpectations(t)
	mockRepoAccount.AssertExpectations(t)
	mockID.AssertExpectations(t)
	mockPassword.AssertExpectations(t)
}

func TestTransactionUsecase_ProcessBatchSalary(t *testing.T) {
	mockRepoTx := mRepoTx.NewTransactionRepository(t)
	mockRepoAccount := mRepoAccount.NewAccountRepository(t)
	mockID := mID.NewIDGenerator(t)
	mockPassword := mPassword.NewPassword(t)

	refID := "ref-uuid-123"
	txID1 := "tx1-uuid-123"
	txID2 := "tx2-uuid-123"
	customerID := "customer-uuid-123"
	accountID := "account-uuid-123"
	accountNumber := "account-number-123"

	stringPtr := func(str string) *string {
		return &str
	}

	dummyCustomer := domain.Customer{
		ID:              customerID,
		CustomerType:    "CORPORATE",
		TaxID:           stringPtr("012345678012000"),
		OfficeAddress:   stringPtr("Gedung Menara Mulia Lt. 15, Jl. Jend. Gatot Subroto No. 42, Jakarta Selatan"),
		IdentityNumber:  "012345678901234",
		Name:            "PT Maju Jaya Sejahtera",
		PhoneNumber:     "0215551234",
		Email:           "finance@majujayasejahtera.co.id",
		Pin:             "882026",
		Occupation:      nil,
		CustomerAddress: nil,
	}

	dummyAccount := domain.Account{
		ID:             accountID,
		AccountNumber:  accountNumber,
		Balance:        15000000,
		Status:         "ACTIVE",
		FailedAttempts: 0,
		IsBlocked:      false,
	}

	dummyBatchSalaryReq := domain.BatchSalaryRequest{
		CompanyAccountNumber: accountNumber,
		CompanyName:          "PT Maju Mundur",
		CompanyPIN:           dummyCustomer.Pin,
		EmployeeList: []domain.SalaryItem{
			domain.SalaryItem{
				EmployeeAccountNumber: "220311",
				SalaryAmount:          2000000,
			},
		},
	}

	count := len(dummyBatchSalaryReq.EmployeeList)

	txRes := domain.BatchSalaryResponse{
		Status:              "Success",
		TotalProcessed:      int32(count),
		TotalFundsWithdrawn: int64(count * 2000000),
		Message:             fmt.Sprintf("Sukses! Gaji massal telah berhasil ditransfer ke %d karyawan.", count),
	}

	mockRepoAccount.On("VerifyAccount", mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Once()

	mockID.On("GenerateUUID").Return(refID, nil).Once()

	mockRepoAccount.On("FindByAccountNumber", mock.Anything, mock.Anything).Return(dummyCustomer, dummyAccount, nil).Once()

	mockID.On("GenerateUUID").Return(txID1, nil)

	mockID.On("GenerateUUID").Return(txID2, nil)

	mockRepoTx.On("SaveBatchSalary", mock.Anything, mock.Anything, mock.AnythingOfType("int64"), mock.MatchedBy(func(l []domain.Transaction) bool {
		return len(l) > 0
	})).Return(int32(count), nil).Once()

	uc := usecase.NewTransactionUsecase(mockRepoTx, mockRepoAccount, mockID, mockPassword)
	ctx := context.Background()

	res, err := uc.ProcessBatchSalary(ctx, dummyBatchSalaryReq)

	assert.NoError(t, err)
	assert.Equal(t, txRes, res)

	mockRepoTx.AssertExpectations(t)
	mockRepoAccount.AssertExpectations(t)
	mockID.AssertExpectations(t)
	mockPassword.AssertExpectations(t)
}
