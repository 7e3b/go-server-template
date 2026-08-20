package server

import (
	"context"
	"errors"
	"fmt"

	"github.com/7e3b/go-server-template/internal/config"
	"github.com/7e3b/go-server-template/internal/middleware"
	"github.com/7e3b/go-server-template/internal/nats"
	"github.com/7e3b/go-server-template/internal/order"
	"github.com/7e3b/go-server-template/internal/postgres"
	"github.com/7e3b/go-server-template/internal/redis"
	"github.com/7e3b/go-server-template/internal/stream"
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
		err = fmt.Errorf("server.setup: %w", err)
		return nil, err
	}
	return server, nil
}

func (s *server) shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.conf.ShutdownTimeout.Value)
	defer cancel()
	if err := s.app.ShutdownWithContext(ctx); err != nil {
		err = fmt.Errorf("s.app.ShutdownWithContext: %w", err)
		return err
	}
	return nil
}

func (s *server) setup() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.conf.StartupTimeout.Value)
	defer cancel()
	timeout := middleware.WithTimeout(s.conf.HandlerTimeout.Value)
	err := s.conf.Otx.Connect(ctx)
	if err != nil {
		err = fmt.Errorf("s.conf.Otx.Connect: %w", err)
		return err
	}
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
	nats, err := nats.New(ctx)
	if err != nil {
		err = fmt.Errorf("nats.New: %w", err)
		return err
	}

	// Stream
	broker, err := stream.NewBroker(ctx, nats)
	if err != nil {
		err = fmt.Errorf("stream.NewBroker: %w", err)
		return err
	}
	streamRepository := stream.NewRepository(broker)

	// User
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
	userService, err := user.NewService(ctx, userRepository, streamRepository)
	if err != nil {
		err = fmt.Errorf("user.NewService: %w", err)
		return err
	}
	user.Mount(s.app, userService, timeout)

	// Order
	orderPrimary, err := order.NewPrimary(ctx, postgres)
	if err != nil {
		err = fmt.Errorf("order.NewPrimary: %w", err)
		return err
	}
	orderRepository := order.NewRepository(orderPrimary)
	orderService := order.NewService(orderRepository, streamRepository, userService)
	order.Mount(s.app, orderService, timeout)
	return nil
}

func (s *server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		defer close(errCh)
		if err := s.app.Listen(s.conf.Addr); err != nil {
			err = fmt.Errorf("s.app.Listen: %w", err)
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
		err = fmt.Errorf("s.shutdown: %w", err)
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
