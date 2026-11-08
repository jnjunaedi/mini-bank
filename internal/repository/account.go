package repository

import (
	"context"
	"database/sql"
	"errors"
	"mini-bank/internal/domain"
	"mini-bank/pkg/security"
	"mini-bank/pkg/utils/apperror"
	"time"

	"github.com/go-sql-driver/mysql"
)

type AccountRepository struct {
	db       *sql.DB
	password security.Password
}

func NewAccountRepository(db *sql.DB, password security.Password) domain.AccountRepository {
	return &AccountRepository{db: db, password: password}
}

func (r *AccountRepository) CreateWithTransaction(ctx context.Context, customer domain.Customer, account domain.Account, refID string, txID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	queryCustomer := `INSERT INTO customers (id, customer_type, tax_id, office_address, identity_number, name, phone_number, email, occupation, customer_address, pin) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err = tx.ExecContext(ctx, queryCustomer, customer.ID, customer.CustomerType, customer.TaxID, customer.OfficeAddress, customer.IdentityNumber, customer.Name, customer.PhoneNumber, customer.Email, customer.Occupation, customer.CustomerAddress, customer.Pin)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 {
				if customer.CustomerType == "CORPORATE" {
					return apperror.New(apperror.ErrBadRequest, "nik / nohp / npwp / email sudah digunakan, silahkan gunakan yang lain")
				}
				return apperror.New(apperror.ErrBadRequest, "nik / nohp / email sudah digunakan, silahkan gunakan yang lain")
			}
		}
		return err
	}

	queryAccount := `INSERT INTO accounts (id, account_number, customer_id, balance, status) VALUES (?, ?, ?, ?, ?)`
	_, err = tx.ExecContext(ctx, queryAccount, account.ID, account.AccountNumber, account.CustomerID, account.Balance, account.Status)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 {
				return apperror.New(apperror.ErrBadRequest, "nik / nohp / email sudah digunakan, silahkan gunakan yang lain")
			}
		}
		return err
	}

	queryHistory := `INSERT INTO transactions (id, reference_id, account_number, transaction_type, transaction_category, amount, destination_account_number, total_balance, description) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err = tx.ExecContext(ctx, queryHistory, txID, refID, account.AccountNumber, "IN", "DEPOSIT", account.Balance, nil, account.Balance, "Setoran Awal Pendaftaran")
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

func (r *AccountRepository) FindByAccountNumber(ctx context.Context, accountNumber string) (domain.Customer, domain.Account, error) {
	query := `SELECT c.id, c.identity_number, c.name, c.pin, c.customer_type, a.account_number, a.balance, a.status, a.failed_attempts FROM accounts a INNER JOIN customers c ON a.customer_id = c.id WHERE a.account_number = ?`

	var customer domain.Customer
	var account domain.Account

	err := r.db.QueryRowContext(ctx, query, accountNumber).Scan(&customer.ID, &customer.IdentityNumber, &customer.Name, &customer.Pin, &customer.CustomerType, &account.AccountNumber, &account.Balance, &account.Status, &account.FailedAttempts)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Customer{}, domain.Account{}, apperror.New(apperror.ErrNotFound, "Nomor rekening tidak ditemukan")
		}
		return domain.Customer{}, domain.Account{}, err
	}

	return customer, account, nil
}

func (r *AccountRepository) UpdateStatusAndAttempts(ctx context.Context, accountNumber string, status string, attempts int) error {
	query := `UPDATE accounts SET status = ?, failed_attempts = ?, updated_at = ? WHERE account_number = ?`
	_, err := r.db.ExecContext(ctx, query, status, attempts, time.Now(), accountNumber)
	if err != nil {
		return err
	}

	return nil
}

func (r *AccountRepository) VerifyAccount(ctx context.Context, accountNumber, pin string) (bool, error) {
	customer, account, err := r.FindByAccountNumber(ctx, accountNumber)
	if err != nil {
		return false, err
	}

	if account.Status == "BLOCKED" {
		return false, apperror.New(apperror.ErrForbidden, "rekening Anda sedang DIBLOKIR. Hubungi CS")
	}

	if account.Status == "INACTIVE" {
		return false, apperror.New(apperror.ErrForbidden, "rekening berstatus PASIF. Silakan aktivasi dahulu")
	}

	isMatch := r.password.ComparePassword(pin, customer.Pin)
	if !isMatch {
		nextAttempts := account.FailedAttempts + 1
		if nextAttempts >= 3 {
			err = r.UpdateStatusAndAttempts(ctx, accountNumber, "BLOCKED", nextAttempts)
			if err != nil {
				return false, err
			}
			return false, apperror.New(apperror.ErrForbidden, "rekening Anda otomatis DIBLOKIR karena 3x salah memasukkan PIN")
		}
		err = r.UpdateStatusAndAttempts(ctx, accountNumber, account.Status, nextAttempts)
		if err != nil {
			return false, err
		}
		return false, apperror.New(apperror.ErrUnauthorized, "PIN yang Anda masukkan salah")
	}

	if account.FailedAttempts > 0 {
		err = r.UpdateStatusAndAttempts(ctx, accountNumber, "ACTIVE", 0)
		if err != nil {
			return false, err
		}
	}

	return true, nil
}
