package user

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
}

func SetupHandler(app fiber.Router) *Handler {
	handler := &Handler{}
	user := app.Group("/user")
	user.Post("/login", handler.login)
	return handler
}

type LoginRequest struct {
}

func (r *LoginRequest) validate() error {
	return nil
}

type LoginResponse struct {
	User *User `json:"user"`
}

func (h *Handler) login(c *fiber.Ctx) error {
	request := &LoginRequest{}
	err := c.BodyParser(request)
	if err != nil {
		err = fmt.Errorf("parse body: %w", err)
		return fiber.NewError(fiber.ErrBadRequest.Code, err.Error())
	}
	err = request.validate()
	if err != nil {
		err = fmt.Errorf("validate request: %w", err)
		return fiber.NewError(fiber.ErrBadRequest.Code, err.Error())
	}
	return c.JSON(&LoginResponse{User: &User{}})
}
