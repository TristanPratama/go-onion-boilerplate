package crypto

import (
	"context"

	"golang.org/x/crypto/bcrypt"
)

type HashService interface {
	CreatePasswordHash(ctx context.Context, plainPassword string) (hashedPassword string, err error)
	ValidatePassword(ctx context.Context, hashedPassword, plainPassword string) (isValid bool)
}

const HashingCost int = 4 // if under 4, it will return error, see golang.org/x/crypto/bcrypt/bcrypt.go:289

type hashService struct {
	bcryptHashingCost int
}

func NewHashService() HashService {
	return &hashService{
		bcryptHashingCost: HashingCost,
	}
}

// CreatePasswordHash creates a password hash of given `plainPassword`
func (s *hashService) CreatePasswordHash(ctx context.Context, plainPassword string) (hashedPassword string, err error) {
	passwordHashInBytes, err := bcrypt.GenerateFromPassword([]byte(plainPassword), s.bcryptHashingCost)
	if err != nil {
		return
	}
	hashedPassword = string(passwordHashInBytes)
	return
}

// ValidatePassword validates given `hashedPassword` against `plainPassword`. It returns true if given passwords are matched.
func (s *hashService) ValidatePassword(ctx context.Context, hashedPassword, plainPassword string) (isValid bool) {
	hashedPasswordInBytes := []byte(hashedPassword)
	plainPasswordInBytes := []byte(plainPassword)
	err := bcrypt.CompareHashAndPassword(hashedPasswordInBytes, plainPasswordInBytes)
	isValid = err == nil
	return
}
