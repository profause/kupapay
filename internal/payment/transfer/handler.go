package transfer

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
// @Summary Create a transfer
// @Tags transfers
// @Accept json
// @Produce json
// @Param transfer body TransferRequest true "Transfer details"
// @Success 201 {object} apiresponse.SuccessDoc{data=TransferResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 409 {object} apiresponse.FailureDoc
// @Failure 410 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/transfers [post]
func (h *Handler) Create(c fiber.Ctx) error {
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	created, err := h.service.Create(c.Context(), request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusCreated, created, "Transfer created")
}

// GetByID godoc
// @Summary Get a transfer by ID
// @Tags transfers
// @Produce json
// @Param id path string true "Transfer UUID"
// @Success 200 {object} apiresponse.SuccessDoc{data=TransferResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/transfers/{id} [get]
func (h *Handler) GetByID(c fiber.Ctx) error {
	id, err := parseTransferID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid transfer ID")
	}
	transfer, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, transfer, "Transfer retrieved")
}

// List godoc
// @Summary List transfers
// @Tags transfers
// @Produce json
// @Success 200 {object} apiresponse.SuccessDoc{data=[]TransferResponse}
// @Router /api/v1/payment/transfers [get]
func (h *Handler) List(c fiber.Ctx) error {
	transfers, err := h.service.List(c.Context())
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, transfers, "Transfers retrieved")
}

// Update godoc
// @Summary Update a transfer
// @Tags transfers
// @Accept json
// @Produce json
// @Param id path string true "Transfer UUID"
// @Param transfer body TransferRequest true "Updated transfer details"
// @Success 200 {object} apiresponse.SuccessDoc{data=TransferResponse}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Failure 409 {object} apiresponse.FailureDoc
// @Failure 410 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/transfers/{id} [put]
func (h *Handler) Update(c fiber.Ctx) error {
	id, err := parseTransferID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid transfer ID")
	}
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	updated, err := h.service.Update(c.Context(), id, request)
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, updated, "Transfer updated")
}

// Delete godoc
// @Summary Delete a transfer
// @Description Soft-deletes the transfer so its reference stays auditable.
// @Tags transfers
// @Produce json
// @Param id path string true "Transfer UUID"
// @Success 200 {object} apiresponse.SuccessDoc
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/payment/transfers/{id} [delete]
func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := parseTransferID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid transfer ID")
	}
	if err := h.service.Delete(c.Context(), id); err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, fiber.Map{"id": id}, "Transfer deleted")
}

func (h *Handler) bindRequest(c fiber.Ctx) (TransferRequest, error) {
	var request TransferRequest
	if err := h.validator.BindAndValidate(c, &request); err != nil {
		return TransferRequest{}, err
	}
	return request, nil
}

func parseTransferID(c fiber.Ctx) (uuid.UUID, error) {
	return uuid.Parse(c.Params("id"))
}

func (h *Handler) handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidTransfer), errors.Is(err, ErrQuoteNotFound):
		return apiresponse.Failure(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrQuoteExpired):
		return apiresponse.Failure(c, http.StatusGone, err.Error())
	case errors.Is(err, ErrNotFound):
		return apiresponse.Failure(c, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrConflict):
		return apiresponse.Failure(c, http.StatusConflict, err.Error())
	default:
		if h.logger != nil {
			h.logger.Errorw("transfer request failed", "error", err)
		}
		return apiresponse.Failure(c, http.StatusInternalServerError, "Failed to process transfer request")
	}
}
