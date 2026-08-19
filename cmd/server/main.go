package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/7e3b/go-server-template/internal/config"
	"github.com/7e3b/go-server-template/internal/server"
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
		err = fmt.Errorf("config.LoadServer: %w", err)
		return err
	}
	signals := []os.Signal{syscall.SIGINT, syscall.SIGTERM}
	ctx, cancel := signal.NotifyContext(context.Background(), signals...)
	defer cancel()
	app, err := server.New(conf)
	if err != nil {
		err = fmt.Errorf("server.New: %w", err)
		return err
	}
	if err := app.Run(ctx); err != nil {
		err = fmt.Errorf("app.Run: %w", err)
		return err
	}
	return nil
}
