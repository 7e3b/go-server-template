package user

import (
	"context"
	"fmt"

	"github.com/7e3b/go-otx"
	"github.com/7e3b/go-server-template/internal/middleware"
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

func (r *LoginRequest) validate(ctx context.Context) error {
	log := otx.Start(ctx)
	defer log.End()
	if r.Username == "" {
		err := fmt.Errorf("username must not be empty")
		log.Error(err)
		return err
	}
	if r.Password == "" {
		err := fmt.Errorf("password must not be empty")
		log.Error(err)
		return err
	}
	return nil
}

type LoginResponse struct {
	User  *User  `json:"user"`
	Token string `json:"token"`
}

func (h *Handler) login(c *fiber.Ctx) error {
	log := otx.Start(c.UserContext())
	defer log.End()
	request := &LoginRequest{}
	if err := c.BodyParser(request); err != nil {
		err = fmt.Errorf("c.BodyParser: %w", err)
		log.Error(err)
		return fiber.NewError(fiber.ErrBadRequest.Code, err.Error())
	}
	if err := request.validate(log.Ctx()); err != nil {
		err = fmt.Errorf("request.validate: %w", err)
		log.Error(err)
		return fiber.NewError(fiber.ErrBadRequest.Code, err.Error())
	}
	user, token, err := h.service.login(log.Ctx(), request.Username, request.Password)
	if err != nil {
		err = fmt.Errorf("h.service.login: %w", err)
		log.Error(err)
		return fiber.NewError(fiber.ErrInternalServerError.Code, err.Error())
	}
	response := &LoginResponse{
		User:  user,
		Token: token,
	}
	return c.JSON(response)
}
