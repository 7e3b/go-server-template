package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/7e3b/go-otx"
)

type repository interface {
	readByUsername(context.Context, string) (*User, error)
	update(context.Context, *User) error
	readById(context.Context, string) (*User, error)
}

type streamRepository interface {
	Subscribe(context.Context) (<-chan string, error)
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type Service struct {
	cancel           context.CancelFunc
	repository       repository
	streamRepository streamRepository
}

func NewService(ctx context.Context, repository repository, streamRepository streamRepository) (*Service, error) {
	s := &Service{repository: repository, streamRepository: streamRepository}
	err := s.Subscribe(ctx)
	if err != nil {
		err = fmt.Errorf("s.Subscribe: %w", err)
		return nil, err
	}
	return s, nil
}

func (s *Service) Subscribe(ctx context.Context) error {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	ch, err := s.streamRepository.Subscribe(ctx)
	if err != nil {
		err = fmt.Errorf("s.streamRepository.Subscribe: %w", err)
		return err
	}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case id := <-ch:
				s.handle(id)
			}
		}
	}()
	return nil
}

func (s *Service) handle(id string) {}

func (s *Service) login(ctx context.Context, username string, password string) (*User, string, error) {
	log := otx.Start(ctx)
	defer log.End()
	user, err := s.repository.readByUsername(log.Ctx(), username)
	if err != nil {
		err = fmt.Errorf("s.repository.readByUsername: %w", err)
		return nil, "", err
	}
	hashed := hash(password)
	if user.Password != hashed {
		log.Error(ErrInvalidCredentials)
		return nil, "", ErrInvalidCredentials
	}
	key := ""
	user.Key = key
	if err := s.repository.update(log.Ctx(), user); err != nil {
		err = fmt.Errorf("s.repository.update: %w", err)
		log.Error(err)
		return nil, "", err
	}
	return user, "", nil
}

func (s *Service) ReadById(ctx context.Context, id string) (*User, error) {
	log := otx.Start(ctx)
	defer log.End()
	user, err := s.repository.readById(log.Ctx(), id)
	if err != nil {
		err = fmt.Errorf("s.repository.readById: %w", err)
		log.Error(err)
		return nil, err
	}
	return user, nil
}

func hash(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}

func (s *Service) Shutdown() {
	s.cancel()
}
