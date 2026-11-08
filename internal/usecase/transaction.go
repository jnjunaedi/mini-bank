package usecase

import (
	"context"
	"fmt"
	"mini-bank/internal/domain"
	"mini-bank/pkg/security"
	"mini-bank/pkg/utils"
	"mini-bank/pkg/utils/apperror"
)

type TransactionUsecase struct {
	repoTx      domain.TransactionRepository
	repoAccount domain.AccountRepository
	idGenerator utils.IDGenerator
	password    security.Password
}

func NewTransactionUsecase(repoTx domain.TransactionRepository, repoAccount domain.AccountRepository, idGenerator utils.IDGenerator, password security.Password) domain.TransactionUsecase {
	return &TransactionUsecase{repoTx: repoTx, repoAccount: repoAccount, idGenerator: idGenerator, password: password}
}

func (u *TransactionUsecase) CashDeposit(ctx context.Context, req domain.CashTransactionRequest) (domain.CashTransactionResponse, error) {
	isValid, err := u.repoAccount.VerifyAccount(ctx, req.AccountNumber, req.PIN)
	if err != nil {
		return domain.CashTransactionResponse{}, err
	}

	if !isValid {
		return domain.CashTransactionResponse{}, apperror.New(apperror.ErrForbidden, err.Error())
	}

	txID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.CashTransactionResponse{}, err
	}

	refID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.CashTransactionResponse{}, err
	}

	remainingBalance, err := u.repoTx.SaveTransaction(ctx, domain.Transaction{
		ID:                  txID,
		ReferenceID:         refID,
		AccountNumber:       req.AccountNumber,
		TransactionType:     "IN",
		TransactionCategory: "DEPOSIT",
		Amount:              req.Amount,
		Description:         "Setor Tunai Mandiri",
	})

	if err != nil {
		return domain.CashTransactionResponse{}, err
	}

	resTx := domain.CashTransactionResponse{
		TransactionID: txID,
		AccountNumber: req.AccountNumber,
		TotalBalance:  remainingBalance,
		Message:       "Setor tunai berhasil diproses",
	}

	return resTx, nil
}

func (u *TransactionUsecase) CashWithdrawal(ctx context.Context, req domain.CashTransactionRequest) (domain.CashTransactionResponse, error) {
	isValid, err := u.repoAccount.VerifyAccount(ctx, req.AccountNumber, req.PIN)

	if err != nil {
		return domain.CashTransactionResponse{}, err
	}

	if !isValid {
		return domain.CashTransactionResponse{}, apperror.New(apperror.ErrForbidden, err.Error())
	}

	txID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.CashTransactionResponse{}, err
	}

	refID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.CashTransactionResponse{}, err
	}

	remainingBalance, err := u.repoTx.CashWithdrawal(ctx, domain.Transaction{
		ID:                  txID,
		ReferenceID:         refID,
		AccountNumber:       req.AccountNumber,
		TransactionType:     "OUT",
		TransactionCategory: "WITHDRAWAL",
		Amount:              req.Amount,
		Description:         "Tarik Tunai Mandiri",
	})
	if err != nil {
		return domain.CashTransactionResponse{}, err
	}

	resTx := domain.CashTransactionResponse{
		TransactionID: txID,
		AccountNumber: req.AccountNumber,
		TotalBalance:  remainingBalance,
		Message:       "Tarik tunai berhasil diproses",
	}

	return resTx, nil
}

func (u *TransactionUsecase) Transfer(ctx context.Context, req domain.TransferRequest) (domain.TransferResponse, error) {
	isValid, err := u.repoAccount.VerifyAccount(ctx, req.SenderAccountNumber, req.PIN)
	if err != nil {
		return domain.TransferResponse{}, err
	}
	if !isValid {
		return domain.TransferResponse{}, apperror.New(apperror.ErrForbidden, err.Error())
	}

	customerSender, accountSender, err := u.repoAccount.FindByAccountNumber(ctx, req.SenderAccountNumber)
	if err != nil {
		return domain.TransferResponse{}, err
	}

	customerReceiver, accountReceiver, err := u.repoAccount.FindByAccountNumber(ctx, req.ReceiverAccountNumber)
	if err != nil {
		return domain.TransferResponse{}, apperror.New(apperror.ErrNotFound, "Rekening tujuan/penerima tidak ditemukan")
	}

	if accountReceiver.Status == "BLOCKED" {
		return domain.TransferResponse{}, apperror.New(apperror.ErrForbidden, "Rekening tujuan sedang diblokir, tidak bisa menerima dana")
	}

	if accountReceiver.Status == "INACTIVE" {
		return domain.TransferResponse{}, apperror.New(apperror.ErrForbidden, "Status akun nomor rekening tujuan sedang pasif, tidak bisa melakukan transfer. Silakan hubungi layanan pelanggan.")
	}

	descriptionSender := "Transfer ke " + accountSender.AccountNumber + " " + customerSender.Name
	descriptionReceiver := "Transfer dari " + accountSender.AccountNumber + " " + customerSender.Name

	refID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.TransferResponse{}, err
	}

	senderID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.TransferResponse{}, err
	}

	receiverID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.TransferResponse{}, err
	}

	senderBalance, err := u.repoTx.Transfer(ctx,
		domain.Transaction{
			ID:                       senderID,
			ReferenceID:              refID,
			AccountNumber:            req.SenderAccountNumber,
			TransactionType:          "OUT",
			TransactionCategory:      "TRANSFER",
			Amount:                   req.Amount,
			DestinationAccountNumber: req.ReceiverAccountNumber,
			Description:              descriptionSender,
		},
		domain.Transaction{
			ID:                       receiverID,
			ReferenceID:              refID,
			AccountNumber:            req.ReceiverAccountNumber,
			TransactionType:          "IN",
			TransactionCategory:      "TRANSFER",
			Amount:                   req.Amount,
			DestinationAccountNumber: req.SenderAccountNumber,
			Description:              descriptionReceiver,
		},
	)
	if err != nil {
		return domain.TransferResponse{}, err
	}

	return domain.TransferResponse{
		TransactionID:    refID,
		RemainingBalance: senderBalance,
		Message:          fmt.Sprintf("Transfer sukses ke %s sebesar Rp%d", customerReceiver.Name, req.Amount),
	}, nil
}

func (u *TransactionUsecase) ProcessBatchSalary(ctx context.Context, req domain.BatchSalaryRequest) (domain.BatchSalaryResponse, error) {
	isValid, err := u.repoAccount.VerifyAccount(ctx, req.CompanyAccountNumber, req.CompanyPIN)
	if err != nil {
		return domain.BatchSalaryResponse{}, err
	}
	if !isValid {
		return domain.BatchSalaryResponse{}, apperror.New(apperror.ErrForbidden, err.Error())
	}

	refID, err := u.idGenerator.GenerateUUID()
	if err != nil {
		return domain.BatchSalaryResponse{}, err
	}

	var totalFundsWithdrawn int64
	employeeList := make([]domain.Transaction, 0, len(req.EmployeeList))

	for _, employee := range req.EmployeeList {

		_, employeeAccount, err := u.repoAccount.FindByAccountNumber(ctx, employee.EmployeeAccountNumber)
		if err != nil {
			return domain.BatchSalaryResponse{}, err
		}

		if employeeAccount.Status == "BLOCKED" {
			return domain.BatchSalaryResponse{}, apperror.New(apperror.ErrForbidden, "Rekening tujuan sedang diblokir")
		}

		if employeeAccount.Status == "INACTIVE" {
			return domain.BatchSalaryResponse{}, apperror.New(apperror.ErrForbidden, "Rekening tujuan berstatus pasif")
		}

		txID, err := u.idGenerator.GenerateUUID()
		if err != nil {
			return domain.BatchSalaryResponse{}, err
		}

		employeeDescription := "Payroll Gaji " + req.CompanyName

		tx := domain.Transaction{
			ID:                       txID,
			ReferenceID:              refID,
			AccountNumber:            employee.EmployeeAccountNumber,
			TransactionType:          "IN",
			TransactionCategory:      "SALARY",
			Amount:                   employee.SalaryAmount,
			DestinationAccountNumber: req.CompanyAccountNumber,
			Description:              employeeDescription,
		}

		employeeList = append(employeeList, tx)
		totalFundsWithdrawn += employee.SalaryAmount
	}

	successCount, err := u.repoTx.SaveBatchSalary(ctx, req.CompanyAccountNumber, totalFundsWithdrawn, employeeList)
	if err != nil {
		return domain.BatchSalaryResponse{}, err
	}

	return domain.BatchSalaryResponse{
		Status:              "Success",
		TotalProcessed:      successCount,
		TotalFundsWithdrawn: totalFundsWithdrawn,
		Message:             fmt.Sprintf("Sukses! Gaji massal telah berhasil ditransfer ke %d karyawan.", successCount),
	}, nil
}
