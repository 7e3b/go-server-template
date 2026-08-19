package server

import (
	"context"
	"errors"
	"fmt"

	"github.com/7e3b/go-server-template/internal/config"
	"github.com/7e3b/go-server-template/internal/http"
	"github.com/7e3b/go-server-template/internal/http/middleware"
	"github.com/7e3b/go-server-template/internal/postgres"
	"github.com/7e3b/go-server-template/internal/redis"
	"github.com/7e3b/go-server-template/internal/user"
	"github.com/gofiber/fiber/v2"
)

type server struct {
	conf *config.ServerConfig
	app  *fiber.App
}

func New(conf *config.ServerConfig) (*server, error) {
	app := http.New()
	server := &server{
		conf: conf,
		app:  app,
	}
	if err := server.setup(); err != nil {
		err = fmt.Errorf("setup: %w", err)
		return nil, err
	}
	return server, nil
}

func (s *server) shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.conf.ShutdownTimeout.Value)
	defer cancel()
	if err := s.app.ShutdownWithContext(ctx); err != nil {
		err = fmt.Errorf("app.ShutdownWithContext: %w", err)
		return err
	}
	return nil
}

func (s *server) setup() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.conf.StartupTimeout.Value)
	defer cancel()
	timeout := middleware.WithTimeout(s.conf.HandlerTimeout.Value)
	redis, err := redis.New(ctx)
	if err != nil {
		err = fmt.Errorf("redis.New: %w", err)
		return err
	}
	postgres, err := postgres.New(ctx)
	if err != nil {
		err = fmt.Errorf("postgres.New: %w", err)
		return err
	}
	userCache := user.NewCache(ctx, redis)
	userPrimary := user.NewPrimary(ctx, postgres)
	userRepository, err := user.NewRepository(ctx, userPrimary, userCache)
	if err != nil {
		err = fmt.Errorf("user.NewRepository: %w", err)
		return err
	}
	userService := user.NewService(ctx, userRepository)
	user.Mount(s.app, userService, timeout)
	return nil
}

func (s *server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		defer close(errCh)
		if err := s.app.Listen(s.conf.Addr); err != nil {
			err = fmt.Errorf("app.Listen: %w", err)
			errCh <- err
		}
	}()
	errs := []error{}
	select {
	case err := <-errCh:
		errs = append(errs, err)
	case <-ctx.Done():
	}
	if err := s.shutdown(); err != nil {
		err = fmt.Errorf("shutdown: %w", err)
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
