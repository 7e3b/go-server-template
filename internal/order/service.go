package order

import (
	"context"
	"fmt"

	"github.com/7e3b/go-otx"
	"github.com/7e3b/go-server-template/internal/user"

	"github.com/google/uuid"
)

type userService interface {
	ReadById(context.Context, string) (*user.User, error)
}

type streamRepository interface {
	Publish(context.Context, string) error
}

type repository interface {
	create(context.Context, *Order) error
}

type Service struct {
	repository       repository
	userService      userService
	streamRepository streamRepository
}

func NewService(repository repository, streamRepository streamRepository, userService userService) *Service {
	return &Service{repository: repository, streamRepository: streamRepository, userService: userService}
}

func (s *Service) create(ctx context.Context, userId string, value string) (string, error) {
	log := otx.Start(ctx)
	defer log.End()
	user, err := s.userService.ReadById(log.Ctx(), userId)
	if err != nil {
		err = fmt.Errorf("s.userService.ReadById: %w", err)
		log.Error(err)
		return "", err
	}
	order := &Order{
		CreatedBy: user.Id,
		Value:     value,
	}
	order.Id = uuid.New().String()
	err = s.repository.create(log.Ctx(), order)
	if err != nil {
		err = fmt.Errorf("s.repository.create: %w", err)
		log.Error(err)
		return "", err
	}
	err = s.streamRepository.Publish(log.Ctx(), order.Id)
	if err != nil {
		err = fmt.Errorf("s.streamRepository.Publish: %w", err)
		log.Error(err)
		return "", err
	}
	return order.Id, nil
}
