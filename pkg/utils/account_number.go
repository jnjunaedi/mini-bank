package utils

import (
	"fmt"
	"math/rand"
	"time"
)

type AccountNumber interface {
	GenerateAccountNumber() string
}

type AccountNumberImpl struct{}

func NewAccountNumber() AccountNumber {
	return &AccountNumberImpl{}
}

func (a *AccountNumberImpl) GenerateAccountNumber() string {
	now := time.Now().Format("01")

	randomNumber := rand.Intn(90000) + 10000

	return fmt.Sprintf("110%s%d", now, randomNumber)
}
