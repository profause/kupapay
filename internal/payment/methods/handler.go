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
// @Summary Create a payment method
// @Tags payment-methods
// @Accept json
// @Produce json
// @Param method body CreatePaymentMethodRequest true "Payment method details"
// @Success 201 {object} apiresponse.SuccessDoc{data=CreatePaymentMethodResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/methods [post]
func (h *Handler) Create(c fiber.Ctx) error {
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	created, err := h.service.Create(c.Context(), request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusCreated, created, "Payment method created")
}

// GetByID godoc
// @Summary Get a payment method by ID
// @Tags payment-methods
// @Produce json
// @Param id path string true "Payment method UUID"
// @Success 200 {object} apiresponse.SuccessDoc{data=CreatePaymentMethodResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/methods/{id} [get]
func (h *Handler) GetByID(c fiber.Ctx) error {
	id, err := parsePaymentMethodID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid payment method ID")
	}
	method, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, method, "Payment method retrieved")
}

// List godoc
// @Summary List payment methods
// @Tags payment-methods
// @Produce json
// @Success 200 {object} apiresponse.SuccessDoc{data=[]CreatePaymentMethodResponse}
// @Router /api/v1/payment/methods [get]
func (h *Handler) List(c fiber.Ctx) error {
	var filter PaymentMethodFilter
	if err := h.validator.BindQueryAndValidate(c, &filter); err != nil {
		return apiresponse.Failure(c, fiber.StatusBadRequest, "Invalid query parameters")
	}
	methods, err := h.service.List(c.Context(), &filter)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, methods, "Payment methods retrieved")
}

// List godoc
// @Summary List payment methods
// @Tags payment-methods
// @Produce json
// @Success 200 {object} apiresponse.SuccessDoc{data=[]PaymentMethodResponse}
// @Router /api/v1/payment/methods/sm [get]
func (h *Handler) ListSm(c fiber.Ctx) error {

	var filter PaymentMethodFilter
	if err := h.validator.BindQueryAndValidate(c, &filter); err != nil {
		return apiresponse.Failure(c, fiber.StatusBadRequest, "Invalid query parameters")
	}

	methods, err := h.service.ListSm(c.Context(), &filter)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, methods, "Payment methods retrieved")
}

// Update godoc
// @Summary Update a payment method
// @Tags payment-methods
// @Accept json
// @Produce json
// @Param id path string true "Payment method UUID"
// @Param method body CreatePaymentMethodRequest true "Updated payment method details"
// @Success 200 {object} apiresponse.SuccessDoc{data=CreatePaymentMethodResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/methods/{id} [put]
func (h *Handler) Update(c fiber.Ctx) error {
	id, err := parsePaymentMethodID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid payment method ID")
	}
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	updated, err := h.service.Update(c.Context(), id, request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, updated, "Payment method updated")
}

// Delete godoc
// @Summary Delete a payment method
// @Tags payment-methods
// @Produce json
// @Param id path string true "Payment method UUID"
// @Success 200 {object} apiresponse.SuccessDoc
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/methods/{id} [delete]
func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := parsePaymentMethodID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid payment method ID")
	}
	if err := h.service.Delete(c.Context(), id); err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, fiber.Map{"id": id}, "Payment method deleted")
}

func (h *Handler) bindRequest(c fiber.Ctx) (CreatePaymentMethodRequest, error) {
	var request CreatePaymentMethodRequest
	if err := h.validator.BindAndValidate(c, &request); err != nil {
		return CreatePaymentMethodRequest{}, err
	}
	return request, nil
}

func parsePaymentMethodID(c fiber.Ctx) (uuid.UUID, error) {
	return uuid.Parse(c.Params("id"))
}

func (h *Handler) handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidPaymentMethod):
		return apiresponse.Failure(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrProviderNotFound), errors.Is(err, ErrFeeNotFound):
		return apiresponse.Failure(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		return apiresponse.Failure(c, http.StatusNotFound, err.Error())
	default:
		if h.logger != nil {
			h.logger.Errorw("payment method request failed", "error", err)
		}
		return apiresponse.Failure(c, http.StatusInternalServerError, "Failed to process payment method request")
	}
}
