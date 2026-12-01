package payment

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
// @Summary Create a payment provider
// @Tags payment-providers
// @Accept json
// @Produce json
// @Param provider body PaymentProviderRequest true "Payment provider details"
// @Success 201 {object} apiresponse.SuccessDoc{data=PaymentProviderResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 409 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/providers [post]
func (h *Handler) Create(c fiber.Ctx) error {
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	created, err := h.service.Create(c.Context(), request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusCreated, created, "Payment provider created")
}

// GetByID godoc
// @Summary Get a payment provider by ID
// @Tags payment-providers
// @Produce json
// @Param id path string true "Payment provider ID"
// @Success 200 {object} apiresponse.SuccessDoc{data=PaymentProviderResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/providers/{id} [get]
func (h *Handler) GetByID(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return h.handleError(c, err)
	}
	provider, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, provider, "Payment provider retrieved")
}

// List godoc
// @Summary List payment providers with their methods
// @Tags payment-providers
// @Produce json
// @Success 200 {object} apiresponse.SuccessDoc{data=[]PaymentProviderResponse}
// @Router /api/v1/payment/providers [get]
func (h *Handler) List(c fiber.Ctx) error {
	providers, err := h.service.List(c.Context())
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, providers, "Payment providers retrieved")
}

// Update godoc
// @Summary Update a payment provider
// @Tags payment-providers
// @Accept json
// @Produce json
// @Param id path string true "Payment provider ID"
// @Param provider body PaymentProviderRequest true "Updated payment provider details"
// @Success 200 {object} apiresponse.SuccessDoc{data=PaymentProviderResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/providers/{id} [put]
func (h *Handler) Update(c fiber.Ctx) error {
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}

	id, err := parseID(c)
	if err != nil {
		return h.handleError(c, err)
	}
	updated, err := h.service.Update(c.Context(), id, request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, updated, "Payment provider updated")
}

// Delete godoc
// @Summary Delete a payment provider
// @Tags payment-providers
// @Produce json
// @Param id path string true "Payment provider ID"
// @Success 200 {object} apiresponse.SuccessDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Failure 409 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/providers/{id} [delete]
func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return h.handleError(c, err)
	}
	if err := h.service.Delete(c.Context(), id); err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, fiber.Map{"id": id}, "Payment provider deleted")
}

func (h *Handler) bindRequest(c fiber.Ctx) (PaymentProviderRequest, error) {
	var request PaymentProviderRequest
	if err := h.validator.BindAndValidate(c, &request); err != nil {
		return PaymentProviderRequest{}, err
	}
	return request, nil
}

func (h *Handler) handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidPaymentProvider):
		return apiresponse.Failure(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		return apiresponse.Failure(c, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrConflict), errors.Is(err, ErrProviderInUse):
		return apiresponse.Failure(c, http.StatusConflict, err.Error())
	default:
		if h.logger != nil {
			h.logger.Errorw("payment provider request failed", "error", err)
		}
		return apiresponse.Failure(c, http.StatusInternalServerError, "Failed to process payment provider request")
	}
}

func parseID(c fiber.Ctx) (uuid.UUID, error) {
	return uuid.Parse(c.Params("id"))
}
