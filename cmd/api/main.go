package main

import (
	"context"
	"log"
	"mini-bank/config"
	"mini-bank/internal/delivery/http/handler"
	"mini-bank/internal/repository"
	"mini-bank/internal/usecase"
	"mini-bank/pkg/security"
	"mini-bank/pkg/utils"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Gagal memuat file .env : %v\n", err)
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Gagal terhubung ke MySQL : %v\n", err)
	}
	defer db.Close()

	idGenerator := utils.NewIDGenerator()
	accountNumber := utils.NewAccountNumber()
	password := security.NewPassword()

	accountRepo := repository.NewAccountRepository(db, password)
	accountUC := usecase.NewAccountUsecase(accountRepo, idGenerator, accountNumber, password)
	accountHandler := handler.NewAccountHandler(accountUC)

	transactionRepo := repository.NewTransactionRepository(db, idGenerator)
	transactionUC := usecase.NewTransactionUsecase(transactionRepo, accountRepo, idGenerator, password)
	transactionHandler := handler.NewTransactionHandler(transactionUC)

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/customer/register", accountHandler.RegisterHandler)
		r.Get("/customer/{account_number}", accountHandler.CheckProfileHandler)
		r.Post("/transaction/cash-deposit", transactionHandler.CashDepositHandler)
		r.Post("/transaction/cash-withdrawal", transactionHandler.CashWithdrawalHandler)
		r.Post("/transaction/transfer", transactionHandler.TransferHandler)
		r.Post("/transaction/batch-salary", transactionHandler.BatchDepositGajiHandler)
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Gagal menyalakan API Gateway: %v", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Eror saat melakukan shutdown API Gateway: %v\n", err)
	}
}
