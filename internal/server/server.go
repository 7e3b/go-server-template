package server

import (
	"context"
	"errors"
	"fmt"

	"github.com/7e3b/go-server-template/internal/config"
	"github.com/7e3b/go-server-template/internal/middleware"
	"github.com/7e3b/go-server-template/internal/postgres"
	"github.com/7e3b/go-server-template/internal/redis"
	"github.com/7e3b/go-server-template/internal/user"
	"github.com/gofiber/contrib/otelfiber/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type server struct {
	conf *config.ServerConfig
	app  *fiber.App
}

func New(conf *config.ServerConfig) (*server, error) {
	app := fiber.New()
	app.Use(otelfiber.Middleware())
	app.Use(recover.New())
	app.Use(cors.New())
	app.Use(compress.New())
	server := &server{conf: conf, app: app}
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
	userCache, err := user.NewCache(ctx, redis)
	if err != nil {
		err = fmt.Errorf("user.NewCache: %w", err)
		return err
	}
	userPrimary, err := user.NewPrimary(ctx, postgres)
	if err != nil {
		err = fmt.Errorf("user.NewPrimary: %w", err)
		return err
	}
	userRepository := user.NewRepository(userPrimary, userCache)
	userService := user.NewService(userRepository)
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
