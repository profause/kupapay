package quote

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/profause/kupapay/pkg/apiresponse"
	"github.com/profause/kupapay/pkg/logger"
	"github.com/profause/kupapay/pkg/validation"
	"go.uber.org/fx"
)

type Handler struct {
	service   Service
	validator *validation.Validator
	logger    *logger.Logger
}

type HandlerParams struct {
	fx.In

	Service   Service
	Validator *validation.Validator
	Logger    *logger.Logger
}

func NewHandler(p HandlerParams) *Handler {
	return &Handler{
		service:   p.Service,
		validator: p.Validator,
		logger:    p.Logger,
	}
}

// Create godoc
// @Summary Create an exchange quote
// @Tags quotes
// @Accept json
// @Produce json
// @Param quote body GetQuoteDTO true "Quote request"
// @Success 201 {object} apiresponse.SuccessDoc{data=GetQuoteResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Router /api/v1/quotes [post]
func (h *Handler) Create(c fiber.Ctx) error {
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	created, err := h.service.Create(c.Context(), request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusCreated, created, "Quote created")
}

// GetByID godoc
// @Summary Get an exchange quote
// @Tags quotes
// @Produce json
// @Param id path string true "Quote UUID"
// @Success 200 {object} apiresponse.SuccessDoc{data=Quote}
// @Failure 404 {object} apiresponse.FailureDoc
// @Failure 410 {object} apiresponse.FailureDoc
// @Router /api/v1/quotes/{id} [get]
func (h *Handler) GetByID(c fiber.Ctx) error {
	id, err := parseQuoteID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid quote ID")
	}
	result, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, result, "Quote retrieved")
}

// List godoc
// @Summary List active exchange quotes
// @Tags quotes
// @Produce json
// @Success 200 {object} apiresponse.SuccessDoc{data=[]Quote}
// @Router /api/v1/quotes [get]
func (h *Handler) List(c fiber.Ctx) error {
	quotes, err := h.service.List(c.Context())
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, quotes, "Quotes retrieved")
}

// Update godoc
// @Summary Refresh an exchange quote
// @Tags quotes
// @Accept json
// @Produce json
// @Param id path string true "Quote UUID"
// @Param quote body GetQuoteDTO true "Updated quote request"
// @Success 200 {object} apiresponse.SuccessDoc{data=Quote}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Failure 410 {object} apiresponse.FailureDoc
// @Router /api/v1/quotes/{id} [put]
func (h *Handler) Update(c fiber.Ctx) error {
	id, err := parseQuoteID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid quote ID")
	}
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	updated, err := h.service.Update(c.Context(), id, request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, updated, "Quote updated")
}

// Delete godoc
// @Summary Delete an exchange quote
// @Tags quotes
// @Produce json
// @Param id path string true "Quote UUID"
// @Success 200 {object} apiresponse.SuccessDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/quotes/{id} [delete]
func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := parseQuoteID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid quote ID")
	}
	if err := h.service.Delete(c.Context(), id); err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, fiber.Map{"id": id}, "Quote deleted")
}

func (h *Handler) bindRequest(c fiber.Ctx) (GetQuoteDTO, error) {
	var request GetQuoteDTO
	if err := h.validator.BindAndValidate(c, &request); err != nil {
		return GetQuoteDTO{}, err
	}
	return request, nil
}

func parseQuoteID(c fiber.Ctx) (uuid.UUID, error) {
	return uuid.Parse(c.Params("id"))
}

func (h *Handler) handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidQuote):
		return apiresponse.Failure(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		return apiresponse.Failure(c, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrExpired):
		return apiresponse.Failure(c, http.StatusGone, err.Error())
	default:
		if h.logger != nil {
			h.logger.Errorw("quote request failed", "error", err)
		}
		return apiresponse.Failure(c, http.StatusInternalServerError, "Failed to process quote request")
	}
}
