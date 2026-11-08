package request

type CashTransactionRequest struct {
	AccountNumber string `json:"account_number" validate:"required,numeric,len=10"`
	PIN           string `json:"pin" validate:"required,numeric,len=6"`
	Amount        int64  `json:"amount" validate:"required,min=50000"`
	Description   string `json:"description" validate:"omitempty"`
}

type TransferRequest struct {
	SenderAccountNumber   string `json:"sender_account_number" validate:"required,numeric,len=10"`
	PIN                   string `json:"pin" validate:"required,numeric,len=6"`
	ReceiverAccountNumber string `json:"receiver_account_number" validate:"required,numeric,len=10"`
	Amount                int64  `json:"amount" validate:"required,min=50000"`
}

type SalaryItem struct {
	EmployeeAccountNumber string `json:"employee_account_number" validate:"required,numeric,len=10"`
	SalaryAmount          int64  `json:"salary_amount" validate:"required,gt=0"`
}

type BatchSalaryRequest struct {
	CompanyAccountNumber string       `json:"company_account_number" validate:"required,numeric,len=10"`
	CompanyName          string       `json:"company_name" validate:"required"`
	CompanyPIN           string       `json:"company_pin" validate:"required,numeric,len=6"`
	EmployeeList         []SalaryItem `json:"employee_list" validate:"required,dive"`
}
