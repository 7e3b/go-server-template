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
	update(context.Context, *User) error
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type Service struct {
	repository repository
}

func NewService(repository repository) *Service {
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
	key := ""
	user.Key = key
	if err := s.repository.update(ctx, user); err != nil {
		err = fmt.Errorf("repository.update: %w", err)
		return nil, "", err
	}
	return user, "", nil
}

func hash(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}
