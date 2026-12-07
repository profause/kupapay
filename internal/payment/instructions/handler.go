package payment

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v3"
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

	instructions, err := h.service.Instructions(c.Context(), request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, instructions, "Payment instructions retrieved")
}

func (h *Handler) handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidInstructions):
		return apiresponse.Failure(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		return apiresponse.Failure(c, http.StatusNotFound, err.Error())
	default:
		if h.logger != nil {
			h.logger.Errorw("payment instructions request failed", "error", err)
		}
		return apiresponse.Failure(c, http.StatusInternalServerError, "Failed to process payment instructions request")
	}
}
