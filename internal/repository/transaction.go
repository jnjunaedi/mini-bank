package repository

import (
	"context"
	"database/sql"
	"mini-bank/internal/domain"
	"mini-bank/pkg/utils"
	"mini-bank/pkg/utils/apperror"
)

type TransactionRepository struct {
	db          *sql.DB
	idGenerator utils.IDGenerator
}

func NewTransactionRepository(db *sql.DB, idGenerator utils.IDGenerator) domain.TransactionRepository {
	return &TransactionRepository{db: db, idGenerator: idGenerator}
}

func (r *TransactionRepository) SaveTransaction(ctx context.Context, transaction domain.Transaction) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var accountBalance int64
	queryCheckAccount := `SELECT balance FROM accounts WHERE account_number = ? FOR UPDATE`
	err = tx.QueryRowContext(ctx, queryCheckAccount, transaction.AccountNumber).Scan(&accountBalance)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, apperror.New(apperror.ErrNotFound, "no rekening yang anda masukkan tidak valid")
		}
		return 0, err
	}

	queryUpdateBalance := `UPDATE accounts SET balance = balance + ? WHERE account_number = ?`
	_, err = tx.ExecContext(ctx, queryUpdateBalance, transaction.Amount, transaction.AccountNumber)
	if err != nil {
		return 0, err
	}

	totalBalance := transaction.Amount + accountBalance
	queryInsertHistory := `INSERT INTO transactions (id, reference_id, account_number, transaction_type, transaction_category, amount, destination_account_number, total_balance, description) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err = tx.ExecContext(ctx, queryInsertHistory, transaction.ID, transaction.ReferenceID, transaction.AccountNumber, transaction.TransactionType, transaction.TransactionCategory, transaction.Amount, nil, totalBalance, transaction.Description)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return totalBalance, nil
}

func (r *TransactionRepository) CashWithdrawal(ctx context.Context, transaction domain.Transaction) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var accountBalance int64
	queryCheckBalance := `SELECT balance FROM accounts WHERE account_number = ? FOR UPDATE`
	err = tx.QueryRowContext(ctx, queryCheckBalance, transaction.AccountNumber).Scan(&accountBalance)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, apperror.New(apperror.ErrNotFound, "no rekening yang anda masukkan tidak valid")
		}
		return 0, err
	}

	if accountBalance < transaction.Amount {
		return 0, apperror.New(apperror.ErrBadRequest, "tidak bisa melakukan penarikan, saldo anda kurang")
	}

	queryUpdateBalance := `UPDATE accounts SET balance = balance - ? WHERE account_number = ?`
	_, err = tx.ExecContext(ctx, queryUpdateBalance, transaction.Amount, transaction.AccountNumber)
	if err != nil {
		return 0, err
	}

	transaction.TotalBalance = accountBalance - transaction.Amount
	queryInsertHistory := `INSERT INTO transactions (id, reference_id, account_number, transaction_type, transaction_category, amount, destination_account_number, total_balance, description) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err = tx.ExecContext(ctx, queryInsertHistory, transaction.ID, transaction.ReferenceID, transaction.AccountNumber, transaction.TransactionType, transaction.TransactionCategory, transaction.Amount, nil, transaction.TotalBalance, transaction.Description)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return transaction.TotalBalance, nil
}

func (r *TransactionRepository) Transfer(ctx context.Context, txSender, txReceiver domain.Transaction) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	firstLock := txSender.AccountNumber
	secondLock := txReceiver.AccountNumber

	if txSender.AccountNumber > txReceiver.AccountNumber {
		firstLock = txReceiver.AccountNumber
		secondLock = txSender.AccountNumber
	}

	var balance1, balance2 int64
	queryLock := `SELECT balance FROM accounts WHERE account_number = ? FOR UPDATE`
	err = tx.QueryRowContext(ctx, queryLock, firstLock).Scan(&balance1)
	if err != nil {
		if err == sql.ErrNoRows {
			if firstLock == txSender.AccountNumber {
				return 0, apperror.New(apperror.ErrNotFound, "Nomor rekening pengirim tidak ditemukan")
			}
			return 0, apperror.New(apperror.ErrNotFound, "Nomor rekening tujuan tidak ditemukan")
		}
		return 0, err
	}

	err = tx.QueryRowContext(ctx, queryLock, secondLock).Scan(&balance2)
	if err != nil {
		if err == sql.ErrNoRows {
			if secondLock == txSender.AccountNumber {
				return 0, apperror.New(apperror.ErrNotFound, "Nomor rekening pengirim tidak ditemukan")
			}
			return 0, apperror.New(apperror.ErrNotFound, "Nomor rekening tujuan tidak ditemukan")
		}
		return 0, err
	}

	var initialSenderBalance, initialReceiverBalance int64
	if txSender.AccountNumber == firstLock {
		initialSenderBalance = balance1
		initialReceiverBalance = balance2
	} else {
		initialSenderBalance = balance2
		initialReceiverBalance = balance1
	}

	if initialSenderBalance < txSender.Amount {
		return 0, apperror.New(apperror.ErrBadRequest, "tidak bisa melakukan transfer, saldo anda kurang")
	}

	finalSenderBalance := initialSenderBalance - txSender.Amount
	finalReceiverBalance := initialReceiverBalance + txReceiver.Amount

	queryUpdate := `UPDATE accounts SET balance = ? WHERE account_number = ?`

	_, err = tx.ExecContext(ctx, queryUpdate, finalSenderBalance, txSender.AccountNumber)
	if err != nil {
		return 0, err
	}

	_, err = tx.ExecContext(ctx, queryUpdate, finalReceiverBalance, txReceiver.AccountNumber)
	if err != nil {
		return 0, err
	}

	queryInsertHistory := `INSERT INTO transactions (id, reference_id, account_number, transaction_type, transaction_category, amount, destination_account_number, total_balance, description) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = tx.ExecContext(ctx, queryInsertHistory, txSender.ID, txSender.ReferenceID, txSender.AccountNumber, txSender.TransactionType, txSender.TransactionCategory, txSender.Amount, txReceiver.DestinationAccountNumber, finalSenderBalance, txSender.Description)
	if err != nil {
		return 0, err
	}

	_, err = tx.ExecContext(ctx, queryInsertHistory, txReceiver.ID, txReceiver.ReferenceID, txReceiver.AccountNumber, txReceiver.TransactionType, txReceiver.TransactionCategory, txReceiver.Amount, txSender.DestinationAccountNumber, finalReceiverBalance, txReceiver.Description)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return finalSenderBalance, nil
}

func (r *TransactionRepository) SaveBatchSalary(ctx context.Context, companyAccountNumber string, totalSalaryFunds int64, listTx []domain.Transaction) (int32, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var companyBalance int64
	queryCheckCompanyBalance := `SELECT balance FROM accounts WHERE account_number = ? FOR UPDATE`
	err = tx.QueryRowContext(ctx, queryCheckCompanyBalance, companyAccountNumber).Scan(&companyBalance)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, apperror.New(apperror.ErrNotFound, "No rekening perusahaan tidak ditemukan")
		}
		return 0, err
	}

	if companyBalance < totalSalaryFunds {
		return 0, apperror.New(apperror.ErrBadRequest, "Saldo perusahaan tidak mencukupi untuk batch payroll")
	}

	queryUpdateEmployeeBalance := `UPDATE accounts SET balance = balance + ? WHERE account_number = ?`
	stmtUpdateEmployee, err := tx.PrepareContext(ctx, queryUpdateEmployeeBalance)
	if err != nil {
		return 0, err
	}
	defer stmtUpdateEmployee.Close()

	queryInsertHistory := `INSERT INTO transactions (id, reference_id, account_number, transaction_type, transaction_category, amount, destination_account_number, total_balance, description) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	stmtInsertHistory, err := tx.PrepareContext(ctx, queryInsertHistory)
	if err != nil {
		return 0, err
	}
	defer stmtInsertHistory.Close()

	var successCount int32
	runningCompanyBalance := companyBalance

	for _, list := range listTx {
		res, err := stmtUpdateEmployee.ExecContext(ctx, list.Amount, list.AccountNumber)
		if err != nil {
			return 0, err
		}

		rowsAffected, _ := res.RowsAffected()
		if rowsAffected == 0 {
			return 0, apperror.New(apperror.ErrNotFound, "No rekening karyawan "+list.AccountNumber+" tidak ditemukan")
		}

		runningCompanyBalance -= list.Amount

		_, err = stmtInsertHistory.ExecContext(ctx, list.ID, list.ReferenceID, list.AccountNumber, list.TransactionType, list.TransactionCategory, list.Amount, companyAccountNumber, 0, list.Description)
		if err != nil {
			return 0, err
		}

		companyTxID, err := r.idGenerator.GenerateUUID()
		if err != nil {
			return 0, err
		}
		officeDesc := "Transfer Gaji ke " + list.AccountNumber

		_, err = stmtInsertHistory.ExecContext(ctx, companyTxID, list.ReferenceID, companyAccountNumber, "OUT", "SALARY", list.Amount, list.AccountNumber, runningCompanyBalance, officeDesc)
		if err != nil {
			return 0, err
		}

		successCount++
	}

	queryDeductCompanyBalance := `UPDATE accounts SET balance = balance - ? WHERE account_number = ?`
	_, err = tx.ExecContext(ctx, queryDeductCompanyBalance, totalSalaryFunds, companyAccountNumber)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return successCount, nil
}
