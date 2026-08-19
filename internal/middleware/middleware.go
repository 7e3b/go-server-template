package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/timeout"
)

type Middleware func(fiber.Handler) fiber.Handler

func WithTimeout(duration time.Duration) Middleware {
	return func(handler fiber.Handler) fiber.Handler {
		return timeout.NewWithContext(handler, duration)
	}
}
