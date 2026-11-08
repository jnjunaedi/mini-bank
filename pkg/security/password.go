package security

import (
	"mini-bank/pkg/utils/apperror"

	"golang.org/x/crypto/bcrypt"
)

type Password interface {
	HashPassword(password string) (string, error)
	ComparePassword(plainPassword string, hashPassword string) bool
}

type PasswordImpl struct{}

func NewPassword() Password {
	return &PasswordImpl{}
}

func (p *PasswordImpl) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", apperror.New(apperror.ErrInternalServer, "terjadi kesalahan internal server")
	}

	return string(bytes), nil
}

func (p *PasswordImpl) ComparePassword(plainPassword string, hashPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(plainPassword))
	return err == nil
}
