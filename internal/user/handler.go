package user

import (
	"context"
	"fmt"

	"github.com/7e3b/go-server-template/internal/http/middleware"
	"github.com/gofiber/fiber/v2"
)

type service interface {
	login(context.Context, string, string) (*User, string, error)
}

type Handler struct {
	service service
}

func Mount(app fiber.Router, service service, timeout middleware.Middleware) *Handler {
	handler := &Handler{service: service}
	user := app.Group("/user")
	user.Post("/login", timeout(handler.login))
	return handler
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (r *LoginRequest) validate() error {
	if r.Username == "" {
		err := fmt.Errorf("username must not be empty")
		return err
	}
	if r.Password == "" {
		err := fmt.Errorf("password must not be empty")
		return err
	}
	return nil
}

type LoginResponse struct {
	User  *User  `json:"user"`
	Token string `json:"token"`
}

func (h *Handler) login(c *fiber.Ctx) error {
	ctx := c.UserContext()
	request := &LoginRequest{}
	if err := c.BodyParser(request); err != nil {
		err = fmt.Errorf("parse body: %w", err)
		return fiber.NewError(fiber.ErrBadRequest.Code, err.Error())
	}
	if err := request.validate(); err != nil {
		err = fmt.Errorf("validate request: %w", err)
		return fiber.NewError(fiber.ErrBadRequest.Code, err.Error())
	}
	user, token, err := h.service.login(ctx, request.Username, request.Password)
	if err != nil {
		err = fmt.Errorf("login: %w", err)
		return fiber.NewError(fiber.ErrInternalServerError.Code, err.Error())
	}
	response := &LoginResponse{
		User:  user,
		Token: token,
	}
	return c.JSON(response)
}
