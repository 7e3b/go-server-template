package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/7e3b/go-server-template/internal/config"
	"github.com/7e3b/go-server-template/internal/user"
	"github.com/gofiber/contrib/otelfiber/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	err := run()
	if err != nil {
		err = fmt.Errorf("run: %w", err)
		log.Fatal(err)
	}
}

func run() error {
	_, err := config.Load("config.json")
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
	app := fiber.New()
	defer app.ShutdownWithTimeout(1 * time.Minute)
	err = register(app)
	if err != nil {
		err = fmt.Errorf("register: %w", err)
		return err
	}
	errCh := make(chan error, 1)
	go func() {
		defer close(errCh)
		err := app.Listen(":3000")
		if err != nil {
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

func register(app fiber.Router) error {
	app.Use(otelfiber.Middleware())
	app.Use(recover.New())
	app.Use(cors.New())
	app.Use(compress.New())
	user.SetupHandler(app)
	return nil
}
