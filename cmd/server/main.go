package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/7e3b/go-server-template/internal/config"
	"github.com/7e3b/go-server-template/internal/http"
	"github.com/7e3b/go-server-template/internal/http/middleware"
	"github.com/7e3b/go-server-template/internal/user"
	"github.com/gofiber/fiber/v2"
)

func main() {
	if err := run(); err != nil {
		err = fmt.Errorf("run: %w", err)
		log.Fatal(err)
	}
}

func run() error {
	conf, err := config.LoadServer("config.json")
	if err != nil {
		err = fmt.Errorf("config.Load: %w", err)
		return err
	}
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()
	app := http.App()
	defer app.ShutdownWithTimeout(1 * time.Minute)
	if err = setup(app, conf.Fiber); err != nil {
		err = fmt.Errorf("register: %w", err)
		return err
	}
	errCh := make(chan error, 1)
	go func() {
		defer close(errCh)
		if err := app.Listen(conf.Fiber.Port); err != nil {
			err = fmt.Errorf("app.Listen: %w", err)
			errCh <- err
		}
	}()
	select {
	case err = <-errCh:
		return err
	case <-ctx.Done():
	}
	return nil
}

func setup(app fiber.Router, conf config.FiberConfig) error {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()
	timeout := middleware.WithTimeout(conf.DefaultTimeout.Value)
	userCache := user.NewCache(ctx, nil)
	userPrimary := user.NewPrimary(ctx, nil)
	userRepository, err := user.NewRepository(ctx, userPrimary, userCache)
	if err != nil {
		err = fmt.Errorf("user.NewRepository: %w", err)
		return err
	}
	userService := user.NewService(ctx, userRepository)
	user.Mount(app, userService, timeout)
	return nil
}
