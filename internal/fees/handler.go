package fees

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/profause/kupapay/pkg/apiresponse"
	"github.com/profause/kupapay/pkg/logger"
	"github.com/profause/kupapay/pkg/validation"
	"github.com/shopspring/decimal"
	"go.uber.org/fx"
)

type FeeRequest struct {
	Direction     string            `json:"direction" validate:"required"`
	Type          string            `json:"type" validate:"required"`
	PaymentMethod string            `json:"paymentMethod" validate:"required"`
	Value         decimal.Decimal   `json:"value"`
	Ranges        []FeeRangeRequest `json:"ranges"`
}

type FeeRangeRequest struct {
	MinimumAmount decimal.Decimal `json:"minimumAmount"`
	MaximumAmount decimal.Decimal `json:"maximumAmount"`
	Type          string          `json:"type" validate:"required" example:"FIXED,PERCENT"`
	Value         decimal.Decimal `json:"value"`
}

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
// @Summary Create a fee
// @Tags fees
// @Accept json
// @Produce json
// @Param fee body FeeRequest true "Fee details"
// @Success 201 {object} apiresponse.SuccessDoc{data=Fee}
// @Failure 400 {object} apiresponse.FailureDoc
// @Router /api/v1/fees [post]
func (h *Handler) Create(c fiber.Ctx) error {
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	created, err := h.service.Create(c.Context(), request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusCreated, created, "Fee created")
}

// GetByID godoc
// @Summary Get a fee by ID
// @Tags fees
// @Produce json
// @Param id path string true "Fee UUID"
// @Success 200 {object} apiresponse.SuccessDoc{data=Fee}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/fees/{id} [get]
func (h *Handler) GetByID(c fiber.Ctx) error {
	id, err := parseFeeID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid fee ID")
	}
	fee, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, fee, "Fee retrieved")
}

// List godoc
// @Summary List fees
// @Tags fees
// @Produce json
// @Success 200 {object} apiresponse.SuccessDoc{data=[]Fee}
// @Router /api/v1/fees [get]
func (h *Handler) List(c fiber.Ctx) error {
	fees, err := h.service.List(c.Context())
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, fees, "Fees retrieved")
}

// Update godoc
// @Summary Update a fee
// @Tags fees
// @Accept json
// @Produce json
// @Param id path string true "Fee UUID"
// @Param fee body FeeRequest true "Updated fee details"
// @Success 200 {object} apiresponse.SuccessDoc{data=Fee}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/fees/{id} [put]
func (h *Handler) Update(c fiber.Ctx) error {
	id, err := parseFeeID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid fee ID")
	}
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	updated, err := h.service.Update(c.Context(), id, request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, updated, "Fee updated")
}

// Delete godoc
// @Summary Delete a fee
// @Tags fees
// @Produce json
// @Param id path string true "Fee UUID"
// @Success 200 {object} apiresponse.SuccessDoc
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/fees/{id} [delete]
func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := parseFeeID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid fee ID")
	}
	if err := h.service.Delete(c.Context(), id); err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, fiber.Map{"id": id}, "Fee deleted")
}

func (h *Handler) bindRequest(c fiber.Ctx) (FeeRequest, error) {
	var request FeeRequest
	if err := h.validator.BindAndValidate(c, &request); err != nil {
		return FeeRequest{}, err
	}
	return request, nil
}

func parseFeeID(c fiber.Ctx) (uuid.UUID, error) {
	return uuid.Parse(c.Params("id"))
}

func (h *Handler) handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidFee):
		return apiresponse.Failure(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		return apiresponse.Failure(c, http.StatusNotFound, err.Error())
	default:
		if h.logger != nil {
			h.logger.Errorw("fee request failed", "error", err)
		}
		return apiresponse.Failure(c, http.StatusInternalServerError, "Failed to process fee request")
	}
}
