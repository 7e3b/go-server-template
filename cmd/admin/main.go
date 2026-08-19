package main

import (
	"fmt"
	"log"
)

func main() {
	if err := run(); err != nil {
		err = fmt.Errorf("run: %w", err)
		log.Fatal(err)
	}
}

func run() error {
	return nil
}
