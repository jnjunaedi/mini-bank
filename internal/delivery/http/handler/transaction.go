package handler

import (
	"mini-bank/internal/delivery/http/request"
	"mini-bank/internal/domain"
	"mini-bank/pkg/utils"
	"mini-bank/pkg/validator"
	"net/http"
)

type TransactionHandler struct {
	uc domain.TransactionUsecase
}

func NewTransactionHandler(uc domain.TransactionUsecase) *TransactionHandler {
	return &TransactionHandler{uc: uc}
}

func (h *TransactionHandler) CashDepositHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req request.CashTransactionRequest
	if err := utils.ReadJSON(r, &req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format JSON tidak valid"})
		return
	}

	if errs := validator.ValidateStruct(req); errs != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]any{
			"message": "validasi payload gagal",
			"error":   errs,
		})
		return
	}

	resDeposit, err := h.uc.CashDeposit(ctx, domain.CashTransactionRequest{
		AccountNumber: req.AccountNumber,
		PIN:           req.PIN,
		Amount:        req.Amount,
		Description:   req.Description,
	})
	if err != nil {
		utils.ErrorMapper(w, err)
		return
	}

	var res = struct {
		TransactionID string `json:"transaction_id"`
		AccountNumber string `json:"account_number"`
		TotalBalance  int64  `json:"total_balance"`
		Message       string `json:"message"`
	}{
		TransactionID: resDeposit.TransactionID,
		AccountNumber: resDeposit.AccountNumber,
		TotalBalance:  resDeposit.TotalBalance,
		Message:       resDeposit.Message,
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"data": res,
	})
}

func (h *TransactionHandler) CashWithdrawalHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req request.CashTransactionRequest
	if err := utils.ReadJSON(r, &req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format JSON tidak valid"})
		return
	}

	if errs := validator.ValidateStruct(req); errs != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]any{
			"message": "validasi payload gagal",
			"error":   errs,
		})
		return
	}

	resWithdrawal, err := h.uc.CashWithdrawal(ctx, domain.CashTransactionRequest{
		AccountNumber: req.AccountNumber,
		PIN:           req.PIN,
		Amount:        req.Amount,
		Description:   req.Description,
	})
	if err != nil {
		utils.ErrorMapper(w, err)
		return
	}

	var res = struct {
		TransactionID string `json:"transaction_id"`
		AccountNumber string `json:"account_number"`
		TotalBalance  int64  `json:"total_balance"`
		Message       string `json:"message"`
	}{
		TransactionID: resWithdrawal.TransactionID,
		AccountNumber: resWithdrawal.AccountNumber,
		TotalBalance:  resWithdrawal.TotalBalance,
		Message:       resWithdrawal.Message,
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"data": res,
	})
}

func (h *TransactionHandler) TransferHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req request.TransferRequest
	if err := utils.ReadJSON(r, &req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format JSON tidak valid"})
		return
	}

	if errs := validator.ValidateStruct(req); errs != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]any{
			"message": "validasi payload gagal",
			"error":   errs,
		})
		return
	}

	resTransfer, err := h.uc.Transfer(ctx, domain.TransferRequest{
		SenderAccountNumber:   req.SenderAccountNumber,
		PIN:                   req.PIN,
		ReceiverAccountNumber: req.ReceiverAccountNumber,
		Amount:                req.Amount,
	})
	if err != nil {
		utils.ErrorMapper(w, err)
		return
	}

	var res = struct {
		TransactionID    string `json:"transaction_id"`
		RemainingBalance int64  `json:"remaining_balance"`
		Message          string `json:"message"`
	}{
		TransactionID:    resTransfer.TransactionID,
		RemainingBalance: resTransfer.RemainingBalance,
		Message:          resTransfer.Message,
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"data": res,
	})
}

func (h *TransactionHandler) BatchDepositGajiHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req request.BatchSalaryRequest
	if err := utils.ReadJSON(r, &req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format JSON tidak valid"})
		return
	}

	if errs := validator.ValidateStruct(req); errs != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]any{
			"message": "validasi payload gagal",
			"error":   errs,
		})
		return
	}

	txConvert := make([]domain.SalaryItem, 0, len(req.EmployeeList))

	for _, salary := range req.EmployeeList {
		item := domain.SalaryItem{
			EmployeeAccountNumber: salary.EmployeeAccountNumber,
			SalaryAmount:          salary.SalaryAmount,
		}

		txConvert = append(txConvert, item)
	}

	resSalary, err := h.uc.ProcessBatchSalary(ctx, domain.BatchSalaryRequest{
		CompanyAccountNumber: req.CompanyAccountNumber,
		CompanyName:          req.CompanyName,
		CompanyPIN:           req.CompanyPIN,
		EmployeeList:         txConvert,
	})
	if err != nil {
		utils.ErrorMapper(w, err)
		return
	}

	var res = struct {
		Status              string `json:"status"`
		TotalProcessed      int32  `json:"total_processed"`
		TotalFundsWithdrawn int64  `json:"total_funds_withdrawn"`
		Message             string `json:"message"`
	}{
		Status:              resSalary.Status,
		TotalProcessed:      resSalary.TotalProcessed,
		TotalFundsWithdrawn: resSalary.TotalFundsWithdrawn,
		Message:             resSalary.Message,
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"data": res,
	})
}
