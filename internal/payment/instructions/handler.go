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

// Get godoc
// @Summary Get payment instructions for a payment method
// @Description Returns the pool account a sender must pay into, along with the method and provider details, for the chosen payment method and direction.
// @Tags payment-instructions
// @Accept json
// @Produce json
// @Param instructions body PaymentInstructionsRequest true "Payment method choice"
// @Success 200 {object} apiresponse.SuccessDoc{data=PaymentInstructionsResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/instruction [post]
func (h *Handler) Get(c fiber.Ctx) error {
	var request PaymentInstructionsRequest
	if err := h.validator.BindAndValidate(c, &request); err != nil {
		return h.validator.ErrorResponse(c, err)
	}

	instructions, err := h.service.Instruction(c.Context(), request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, instructions, "Use this information to pay into the account for the chosen payment method with the reference provided")
}

// Create godoc
// @Summary Create a payment instruction
// @Tags payment-instructions
// @Accept json
// @Produce json
// @Param instructions body CreatePaymentInstructionRequest true "Payment instruction details"
// @Success 201 {object} apiresponse.SuccessDoc{data=PaymentInstructionResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/instructions [post]
func (h *Handler) Create(c fiber.Ctx) error {
	var request CreatePaymentInstructionRequest
	if err := h.validator.BindAndValidate(c, &request); err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	created, err := h.service.Create(c.Context(), request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusCreated, created, "Payment instruction created")
}

// Update godoc
// @Summary Update a payment instruction
// @Tags payment-instructions
// @Accept json
// @Produce json
// @Param id path string true "Payment instruction UUID"
// @Param instructions body CreatePaymentInstructionRequest true "Updated payment instruction details"
// @Success 200 {object} apiresponse.SuccessDoc{data=PaymentInstructionResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/instructions/{id} [put]
func (h *Handler) Update(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid payment instruction ID")
	}
	var request CreatePaymentInstructionRequest
	if err := h.validator.BindAndValidate(c, &request); err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	updated, err := h.service.Update(c.Context(), id, request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, updated, "Payment instruction updated")
}

func (h *Handler) handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidInstructions), errors.Is(err, ErrInvalidPaymentInstruction):
		return apiresponse.Failure(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrInstructionNotFound):
		return apiresponse.Failure(c, http.StatusNotFound, err.Error())
	default:
		if h.logger != nil {
			h.logger.Errorw("payment instructions request failed", "error", err)
		}
		return apiresponse.Failure(c, http.StatusInternalServerError, "Failed to process payment instructions request")
	}
}
