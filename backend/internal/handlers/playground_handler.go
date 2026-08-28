package handlers

import (
	"mathplatform-backend/internal/middleware"
	"mathplatform-backend/internal/services"
	"mathplatform-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type PlaygroundHandler struct {
	service *services.PlaygroundService
}

func NewPlaygroundHandler(service *services.PlaygroundService) *PlaygroundHandler {
	return &PlaygroundHandler{service: service}
}

type evaluateRequest struct {
	Expression string  `json:"expression" validate:"required,max=500"`
	WithPlot   bool    `json:"with_plot"`
	XMin       float64 `json:"x_min"`
	XMax       float64 `json:"x_max"`
}

// Evaluate adalah endpoint inti "playground". Endpoint ini SENGAJA publik
// (boleh dipakai tanpa login, dibatasi rate limiter) supaya pengunjung bisa
// mencoba sebelum mendaftar — tapi karena mathengine sudah aman by design
// (bukan interpreter Turing-complete), ini tidak membuka celah RCE/DoS
// berarti selama rate limit & batas panjang ekspresi tetap terjaga.
func (h *PlaygroundHandler) Evaluate(c *fiber.Ctx) error {
	var req evaluateRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Format data tidak valid")
	}
	if err := middleware.Validate.Struct(req); err != nil {
		msgs := middleware.FormatValidationErrors(err)
		return utils.Error(c, fiber.StatusUnprocessableEntity, msgs[0])
	}

	xMin, xMax := req.XMin, req.XMax
	if req.WithPlot && xMin == 0 && xMax == 0 {
		xMin, xMax = -10, 10
	}

	var userID *uint64
	if uid, ok := middleware.CurrentUserID(c); ok {
		userID = &uid
	}

	result, err := h.service.Evaluate(req.Expression, userID, req.WithPlot, xMin, xMax)
	if err != nil {
		return utils.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	}
	return utils.Success(c, fiber.StatusOK, "", result)
}

type derivativeRequest struct {
	Expression string  `json:"expression" validate:"required,max=500"`
	At         float64 `json:"at"`
}

func (h *PlaygroundHandler) Derivative(c *fiber.Ctx) error {
	var req derivativeRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Format data tidak valid")
	}
	if err := middleware.Validate.Struct(req); err != nil {
		msgs := middleware.FormatValidationErrors(err)
		return utils.Error(c, fiber.StatusUnprocessableEntity, msgs[0])
	}
	value, err := h.service.Derivative(req.Expression, req.At)
	if err != nil {
		return utils.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	}
	return utils.Success(c, fiber.StatusOK, "", fiber.Map{"result": value})
}

type integralRequest struct {
	Expression string  `json:"expression" validate:"required,max=500"`
	A          float64 `json:"a" validate:"required"`
	B          float64 `json:"b" validate:"required"`
}

func (h *PlaygroundHandler) Integral(c *fiber.Ctx) error {
	var req integralRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Format data tidak valid")
	}
	if err := middleware.Validate.Struct(req); err != nil {
		msgs := middleware.FormatValidationErrors(err)
		return utils.Error(c, fiber.StatusUnprocessableEntity, msgs[0])
	}
	if req.A >= req.B {
		return utils.Error(c, fiber.StatusUnprocessableEntity, "Batas bawah (a) harus lebih kecil dari batas atas (b)")
	}
	value, err := h.service.Integral(req.Expression, req.A, req.B)
	if err != nil {
		return utils.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	}
	return utils.Success(c, fiber.StatusOK, "", fiber.Map{"result": value})
}
