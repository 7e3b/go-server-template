package order

import (
	"context"
	"fmt"

	"github.com/7e3b/go-otx"
	"github.com/7e3b/go-server-template/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

type service interface {
	create(context.Context, string, string) (string, error)
}

type Handler struct {
	service service
}

func Mount(app fiber.Router, service service, timeout middleware.Middleware) *Handler {
	handler := &Handler{service: service}
	order := app.Group("/order")
	order.Post("/create", timeout(handler.create))
	return handler
}

type CreateRequest struct {
	Value  string `json:"value"`
	UserId string `json:"user_id"`
}

func (r *CreateRequest) validate(ctx context.Context) error {
	log := otx.Start(ctx)
	defer log.End()
	if r.UserId == "" {
		err := fmt.Errorf("user_id must not be empty")
		log.Error(err)
		return err
	}
	if r.Value == "" {
		err := fmt.Errorf("value must not be empty")
		log.Error(err)
		return err
	}
	return nil
}

type OrderResponse struct {
	Id string `json:"id"`
}

func (h *Handler) create(c *fiber.Ctx) error {
	log := otx.Start(c.UserContext())
	defer log.End()
	request := &CreateRequest{}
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
	id, err := h.service.create(log.Ctx(), request.UserId, request.Value)
	if err != nil {
		err = fmt.Errorf("h.service.create: %w", err)
		log.Error(err)
		return fiber.NewError(fiber.ErrInternalServerError.Code, err.Error())
	}
	response := &OrderResponse{
		Id: id,
	}
	return c.JSON(response)
}
