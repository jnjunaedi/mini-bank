package usecase_test

import (
	"context"
	"mini-bank/internal/domain"
	mRepo "mini-bank/internal/repository/mocks"
	"mini-bank/internal/usecase"
	mPassword "mini-bank/pkg/security/mocks"
	mAccountNumber "mini-bank/pkg/utils/mocks"
	mID "mini-bank/pkg/utils/mocks"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAccountUsecase_Register_Corporate(t *testing.T) {
	mockRepo := mRepo.NewAccountRepository(t)
	mockID := mID.NewIDGenerator(t)
	mockPassword := mPassword.NewPassword(t)
	mockAccountNumber := mAccountNumber.NewAccountNumber(t)

	customerID := "cust-uuid-123"
	refID := "ref-uuid-123"
	txID := "tx-uuid-123"
	accountID := "account-uuid-123"
	hashPin := "hash-pin-123"
	genAccountNumber := "gen-account-number-123"

	stringPtr := func(str string) *string {
		return &str
	}

	dummyCorporate := domain.RegisterRequest{
		CustomerType:    "CORPORATE",
		Name:            "PT Maju Jaya Sejahtera",
		PhoneNumber:     "0215551234",
		Email:           "finance@majujayasejahtera.co.id",
		Pin:             "882026",
		InitialDeposit:  150000000,
		IdentityNumber:  "012345678901234",
		TaxID:           "012345678012000",
		OfficeAddress:   "Gedung Menara Mulia Lt. 15, Jl. Jend. Gatot Subroto No. 42, Jakarta Selatan",
		Occupation:      "",
		CustomerAddress: "",
	}

	dummyCustomer := domain.Customer{
		ID:              customerID,
		CustomerType:    dummyCorporate.CustomerType,
		TaxID:           stringPtr(dummyCorporate.TaxID),
		OfficeAddress:   stringPtr(dummyCorporate.OfficeAddress),
		IdentityNumber:  dummyCorporate.IdentityNumber,
		Name:            dummyCorporate.Name,
		PhoneNumber:     dummyCorporate.PhoneNumber,
		Email:           dummyCorporate.Email,
		Pin:             hashPin,
		Occupation:      nil,
		CustomerAddress: nil,
	}

	dummyAccount := domain.Account{
		ID:             accountID,
		AccountNumber:  genAccountNumber,
		CustomerID:     dummyCustomer.ID,
		Balance:        150000000,
		Status:         "ACTIVE",
		FailedAttempts: 0,
		IsBlocked:      false,
	}

	dummyRegRes := domain.RegisterResponse{
		Name:           dummyCustomer.Name,
		AccountNumber:  dummyAccount.AccountNumber,
		InitialBalance: dummyCorporate.InitialDeposit,
	}

	mockID.On("GenerateUUID").Return(customerID, nil).Once()

	mockID.On("GenerateUUID").Return(refID, nil).Once()

	mockID.On("GenerateUUID").Return(txID, nil).Once()

	mockID.On("GenerateUUID").Return(accountID, nil).Once()

	mockPassword.On("HashPassword", mock.Anything).Return(hashPin, nil)

	mockAccountNumber.On("GenerateAccountNumber").Return(genAccountNumber)

	mockRepo.On("CreateWithTransaction", mock.Anything, mock.MatchedBy(func(c domain.Customer) bool {
		taxIDMatch := c.TaxID != nil && dummyCustomer.TaxID != nil && *c.TaxID == *dummyCustomer.TaxID
		officeMatch := c.OfficeAddress != nil && dummyCustomer.OfficeAddress != nil && *c.OfficeAddress == *dummyCustomer.OfficeAddress

		return c.ID == dummyCustomer.ID && c.CustomerType == dummyCustomer.CustomerType && c.IdentityNumber == dummyCustomer.IdentityNumber && c.Name == dummyCustomer.Name && c.PhoneNumber == dummyCustomer.PhoneNumber && c.Email == dummyCustomer.Email && c.Pin == hashPin && taxIDMatch && officeMatch
	}), mock.MatchedBy(func(a domain.Account) bool {
		return a.ID == dummyAccount.ID && a.AccountNumber == dummyAccount.AccountNumber && a.CustomerID == dummyAccount.CustomerID && a.Balance == dummyAccount.Balance && a.Status == dummyAccount.Status && a.FailedAttempts == dummyAccount.FailedAttempts && a.IsBlocked == dummyAccount.IsBlocked
	}), mock.Anything, mock.Anything).Return(nil)

	uc := usecase.NewAccountUsecase(mockRepo, mockID, mockAccountNumber, mockPassword)
	ctx := context.Background()

	res, err := uc.Register(ctx, dummyCorporate)

	assert.NoError(t, err)
	assert.Equal(t, dummyRegRes, res)

	mockRepo.AssertExpectations(t)
	mockID.AssertExpectations(t)
	mockPassword.AssertExpectations(t)
	mockAccountNumber.AssertExpectations(t)
}

func TestAccountUsecase_Register_Individual(t *testing.T) {
	mockRepo := mRepo.NewAccountRepository(t)
	mockID := mID.NewIDGenerator(t)
	mockPassword := mPassword.NewPassword(t)
	mockAccountNumber := mAccountNumber.NewAccountNumber(t)

	customerID := "cust-uuid-123"
	refID := "ref-uuid-123"
	txID := "tx-uuid-123"
	accountID := "account-uuid-123"
	hashPin := "hash-pin-123"
	genAccountNumber := "gen-account-number-123"

	stringPtr := func(str string) *string {
		return &str
	}

	dummyIndividual := domain.RegisterRequest{
		CustomerType:    "INDIVIDUAL",
		Name:            "Budi Santoso",
		PhoneNumber:     "081234567890",
		Email:           "budi.santoso@email.com",
		Pin:             "123456",
		InitialDeposit:  500000,
		IdentityNumber:  "3171012345670001",
		Occupation:      "Karyawan Swasta",
		CustomerAddress: "Jl. Kebon Jeruk No. 12, Jakarta Barat",
		TaxID:           "",
		OfficeAddress:   "",
	}

	dummyCustomer := domain.Customer{
		ID:              customerID,
		CustomerType:    dummyIndividual.CustomerType,
		IdentityNumber:  dummyIndividual.IdentityNumber,
		Name:            dummyIndividual.Name,
		PhoneNumber:     dummyIndividual.PhoneNumber,
		Email:           dummyIndividual.Email,
		Pin:             hashPin,
		Occupation:      stringPtr(dummyIndividual.Occupation),
		CustomerAddress: stringPtr(dummyIndividual.CustomerAddress),
		TaxID:           nil,
		OfficeAddress:   nil,
	}

	dummyAccount := domain.Account{
		ID:             accountID,
		AccountNumber:  genAccountNumber,
		CustomerID:     dummyCustomer.ID,
		Balance:        500000,
		Status:         "ACTIVE",
		FailedAttempts: 0,
		IsBlocked:      false,
	}

	dummyRegRes := domain.RegisterResponse{
		Name:           dummyCustomer.Name,
		AccountNumber:  dummyAccount.AccountNumber,
		InitialBalance: dummyIndividual.InitialDeposit,
	}

	mockID.On("GenerateUUID").Return(customerID, nil).Once()

	mockID.On("GenerateUUID").Return(refID, nil).Once()

	mockID.On("GenerateUUID").Return(txID, nil).Once()

	mockID.On("GenerateUUID").Return(accountID, nil).Once()

	mockPassword.On("HashPassword", mock.Anything).Return(hashPin, nil)

	mockAccountNumber.On("GenerateAccountNumber").Return(genAccountNumber)

	mockRepo.On("CreateWithTransaction", mock.Anything, mock.MatchedBy(func(c domain.Customer) bool {
		occupationMatch := c.Occupation != nil && dummyCustomer.Occupation != nil && *c.Occupation == *dummyCustomer.Occupation
		addressMatch := c.CustomerAddress != nil && dummyCustomer.CustomerAddress != nil && *c.CustomerAddress == *dummyCustomer.CustomerAddress

		return c.ID == dummyCustomer.ID && c.CustomerType == dummyCustomer.CustomerType && c.IdentityNumber == dummyCustomer.IdentityNumber && c.Name == dummyCustomer.Name && c.PhoneNumber == dummyCustomer.PhoneNumber && c.Email == dummyCustomer.Email && c.Pin == hashPin && occupationMatch && addressMatch
	}), mock.MatchedBy(func(a domain.Account) bool {
		return a.ID == dummyAccount.ID && a.AccountNumber == dummyAccount.AccountNumber && a.CustomerID == dummyAccount.CustomerID && a.Balance == dummyAccount.Balance && a.Status == dummyAccount.Status && a.FailedAttempts == dummyAccount.FailedAttempts && a.IsBlocked == dummyAccount.IsBlocked
	}), mock.Anything, mock.Anything).Return(nil)

	uc := usecase.NewAccountUsecase(mockRepo, mockID, mockAccountNumber, mockPassword)
	ctx := context.Background()

	res, err := uc.Register(ctx, dummyIndividual)

	assert.NoError(t, err)
	assert.Equal(t, dummyRegRes, res)

	mockRepo.AssertExpectations(t)
	mockID.AssertExpectations(t)
	mockPassword.AssertExpectations(t)
	mockAccountNumber.AssertExpectations(t)
}

func TestAccountUsecase_CheckProfile(t *testing.T) {
	mockRepo := mRepo.NewAccountRepository(t)
	mockID := mID.NewIDGenerator(t)
	mockPassword := mPassword.NewPassword(t)
	mockAccountNumber := mAccountNumber.NewAccountNumber(t)

	customerID := "cust-uuid-123"
	accountID := "account-uuid-123"
	hashPin := "hash-pin-123"
	genAccountNumber := "gen-account-number-123"

	stringPtr := func(str string) *string {
		return &str
	}

	dummyCustomer := domain.Customer{
		ID:              customerID,
		CustomerType:    "INDIVIDUAL",
		IdentityNumber:  "3171012345670001",
		Name:            "Budi Santoso",
		PhoneNumber:     "081234567890",
		Email:           "budi.santoso@email.com",
		Pin:             hashPin,
		Occupation:      stringPtr("Karyawan Swasta"),
		CustomerAddress: stringPtr("Jl. Kebon Jeruk No. 12, Jakarta Barat"),
		TaxID:           nil,
		OfficeAddress:   nil,
	}

	dummyAccount := domain.Account{
		ID:             accountID,
		AccountNumber:  genAccountNumber,
		CustomerID:     dummyCustomer.ID,
		Balance:        500000,
		Status:         "ACTIVE",
		FailedAttempts: 0,
		IsBlocked:      false,
	}

	dummyAccountRes := domain.AccountDetailResponse{
		CustomerID:    customerID,
		AccountNumber: genAccountNumber,
		Name:          dummyCustomer.Name,
		Balance:       dummyAccount.Balance,
		Status:        dummyAccount.Status,
	}

	mockRepo.On("FindByAccountNumber", mock.Anything, mock.Anything).Return(dummyCustomer, dummyAccount, nil)

	uc := usecase.NewAccountUsecase(mockRepo, mockID, mockAccountNumber, mockPassword)
	ctx := context.Background()

	res, err := uc.CheckProfile(ctx, genAccountNumber)

	assert.NoError(t, err)
	assert.Equal(t, dummyAccountRes, res)

	mockRepo.AssertExpectations(t)
	mockID.AssertExpectations(t)
	mockPassword.AssertExpectations(t)
	mockAccountNumber.AssertExpectations(t)
}
