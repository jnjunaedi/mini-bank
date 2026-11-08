package usecase

import (
	"context"
	"mini-bank/internal/domain"
	"mini-bank/pkg/security"
	"mini-bank/pkg/utils"
	"mini-bank/pkg/utils/apperror"
)

type AccountUsecase struct {
	repo          domain.AccountRepository
	idGenerator   utils.IDGenerator
	accountNumber utils.AccountNumber
	password      security.Password
}

func NewAccountUsecase(repo domain.AccountRepository, idGenerator utils.IDGenerator, accountNumber utils.AccountNumber, password security.Password) domain.AccountUsecase {
	return &AccountUsecase{repo: repo, idGenerator: idGenerator, accountNumber: accountNumber, password: password}
}

func (u *AccountUsecase) Register(ctx context.Context, req domain.RegisterRequest) (domain.RegisterResponse, error) {
	customerID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.RegisterResponse{}, err
	}

	refID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.RegisterResponse{}, err
	}

	txID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.RegisterResponse{}, err
	}

	accountID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.RegisterResponse{}, err
	}

	pinHash, err := u.password.HashPassword(req.Pin)
	if err != nil {
		return domain.RegisterResponse{}, err
	}

	accountNumber := u.accountNumber.GenerateAccountNumber()

	var customer domain.Customer
	var account domain.Account
	var regResp domain.RegisterResponse

	if req.CustomerType == "CORPORATE" {
		if req.OfficeAddress == "" {
			return domain.RegisterResponse{}, apperror.New(apperror.ErrBadRequest, "kolom alamat_kantor wajib diisi untuk registrasi perusahaan")
		}
		customer = domain.Customer{
			ID:              customerID,
			CustomerType:    req.CustomerType,
			IdentityNumber:  req.IdentityNumber,
			TaxID:           &req.TaxID,
			Name:            req.Name,
			PhoneNumber:     req.PhoneNumber,
			Email:           req.Email,
			OfficeAddress:   &req.OfficeAddress,
			Pin:             pinHash,
			Occupation:      nil,
			CustomerAddress: nil,
		}
		account = domain.Account{ID: accountID, AccountNumber: accountNumber, CustomerID: customerID, Status: "ACTIVE", Balance: req.InitialDeposit}

		regResp = domain.RegisterResponse{
			Name:           req.Name,
			AccountNumber:  account.AccountNumber,
			InitialBalance: req.InitialDeposit,
		}

	} else if req.CustomerType == "INDIVIDUAL" {
		if req.CustomerAddress == "" {
			return domain.RegisterResponse{}, apperror.New(apperror.ErrBadRequest, "kolom alamat_nasabah wajib diisi untuk registrasi akun nasabah")
		}
		customer = domain.Customer{
			ID:              customerID,
			CustomerType:    req.CustomerType,
			IdentityNumber:  req.IdentityNumber,
			Name:            req.Name,
			PhoneNumber:     req.PhoneNumber,
			Email:           req.Email,
			Occupation:      &req.Occupation,
			CustomerAddress: &req.CustomerAddress,
			Pin:             pinHash,
			TaxID:           nil,
			OfficeAddress:   nil,
		}
		account = domain.Account{ID: accountID, AccountNumber: accountNumber, CustomerID: customerID, Status: "ACTIVE", Balance: req.InitialDeposit}

		regResp = domain.RegisterResponse{
			Name:           req.Name,
			AccountNumber:  account.AccountNumber,
			InitialBalance: req.InitialDeposit,
		}
	}

	err = u.repo.CreateWithTransaction(ctx, customer, account, refID, txID)
	if err != nil {
		return domain.RegisterResponse{}, err
	}

	return regResp, nil
}

func (u *AccountUsecase) CheckProfile(ctx context.Context, accountNumber string) (domain.AccountDetailResponse, error) {
	customer, account, err := u.repo.FindByAccountNumber(ctx, accountNumber)
	if err != nil {
		return domain.AccountDetailResponse{}, err
	}

	res := domain.AccountDetailResponse{
		CustomerID:    customer.ID,
		AccountNumber: account.AccountNumber,
		Name:          customer.Name,
		Balance:       account.Balance,
		Status:        account.Status,
	}

	return res, nil
}
