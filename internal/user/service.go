package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

type repository interface {
	readByUsername(context.Context, string) (*User, error)
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type Service struct {
	repository repository
}

func NewService(ctx context.Context, repository repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) login(ctx context.Context, username string, password string) (*User, string, error) {
	user, err := s.repository.readByUsername(ctx, username)
	if err != nil {
		err = fmt.Errorf("repository.readByUsername: %w", err)
		return nil, "", err
	}
	hashed := hash(password)
	if user.Password != hashed {
		return nil, "", ErrInvalidCredentials
	}
	return user, "", nil
}

func hash(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}
