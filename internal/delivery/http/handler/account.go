package handler

import (
	"mini-bank/internal/delivery/http/request"
	"mini-bank/internal/domain"
	"mini-bank/pkg/utils"
	"mini-bank/pkg/validator"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type AccountHandler struct {
	uc domain.AccountUsecase
}

func NewAccountHandler(uc domain.AccountUsecase) *AccountHandler {
	return &AccountHandler{uc: uc}
}

func (h *AccountHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var accountReq request.AccountRequest

	if err := utils.ReadJSON(r, &accountReq); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format JSON tidak valid"})
		return
	}

	if errs := validator.ValidateStruct(accountReq); errs != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]any{
			"message": "validasi payload gagal",
			"error":   errs,
		})
		return
	}

	registerReq := domain.RegisterRequest{
		CustomerType:    accountReq.CustomerType,
		Name:            accountReq.Name,
		PhoneNumber:     accountReq.PhoneNumber,
		Email:           accountReq.Email,
		Pin:             accountReq.Pin,
		InitialDeposit:  accountReq.InitialDeposit,
		IdentityNumber:  accountReq.IdentityNumber,
		TaxID:           accountReq.TaxID,
		Occupation:      accountReq.Occupation,
		OfficeAddress:   accountReq.OfficeAddress,
		CustomerAddress: accountReq.CustomerAddress,
	}

	regRes, err := h.uc.Register(ctx, registerReq)
	if err != nil {
		utils.ErrorMapper(w, err)
		return
	}

	var res = struct {
		Name           string `json:"name"`
		AccountNumber  string `json:"account_number"`
		InitialBalance int64  `json:"initial_balance"`
	}{
		Name:           regRes.Name,
		AccountNumber:  regRes.AccountNumber,
		InitialBalance: regRes.InitialBalance,
	}

	utils.WriteJSON(w, http.StatusCreated, map[string]any{
		"data": res,
	})
}

func (h *AccountHandler) CheckProfileHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	accountNumber := chi.URLParam(r, "account_number")

	profileRes, err := h.uc.CheckProfile(ctx, accountNumber)
	if err != nil {
		utils.ErrorMapper(w, err)
		return
	}

	var res = struct {
		CustomerID    string `json:"customer_id"`
		AccountNumber string `json:"account_number"`
		Name          string `json:"name"`
		Balance       int64  `json:"balance"`
		Status        string `json:"status"`
	}{
		CustomerID:    profileRes.CustomerID,
		AccountNumber: profileRes.AccountNumber,
		Name:          profileRes.Name,
		Balance:       profileRes.Balance,
		Status:        profileRes.Status,
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"data": res,
	})
}
