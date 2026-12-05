package rate

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/profause/kupapay/pkg/apiresponse"
	"github.com/profause/kupapay/pkg/config"
	"github.com/profause/kupapay/pkg/logger"
	"github.com/profause/kupapay/pkg/ratelimit"
	"github.com/profause/kupapay/pkg/validation"
	"go.uber.org/fx"
)

type Handler struct {
	service     Service
	validator   *validation.Validator
	logger      *logger.Logger
	rateLimiter *ratelimit.Middleware
}

type HandlerParams struct {
	fx.In

	Service     Service
	Validator   *validation.Validator
	Logger      *logger.Logger
	RateLimiter *ratelimit.Middleware
	Config      config.Service
}

// NewHandler creates a new auth handler.
func NewHandler(p HandlerParams) *Handler {
	return &Handler{
		service:     p.Service,
		validator:   p.Validator,
		logger:      p.Logger,
		rateLimiter: p.RateLimiter,
	}
}

// FetchRates godoc
// @Summary List exchange rates for a quote currency
// @Description Returns USD-based exchange rates for the given quote currency from the upstream rate provider.
// @Tags rates
// @Produce json
// @Param quoteCcy query string true "Quote currency code" example(EUR)
// @Success 200 {object} apiresponse.SuccessDoc{data=[]RateObject}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 500 {object} apiresponse.FailureDoc
// @Router /api/v1/rates [get]
func (h *Handler) FetchRates(c fiber.Ctx) error {
	quoteCcy := c.Query("quoteCcy")
	if quoteCcy == "" {
		return apiresponse.Failure(c, fiber.StatusBadRequest, "quote currency is required")
	}
	response, err := h.service.FetchRates(c.Context(), c.Query("quoteCcy"))
	if err != nil {
		return h.handleServiceError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK,
		response,
		"exchange rate retrieved succesfully")
}

// Exchange godoc
// @Summary Get the exchange rate for a currency pair
// @Description Returns the buy, mid, and sell rates for the pair. Rates are resolved from the store, or computed from the upstream provider and persisted on first use.
// @Tags rates
// @Produce json
// @Param fromCcy query string true "Source currency code" example(GHS)
// @Param toCcy query string true "Destination currency code" example(XOF)
// @Success 200 {object} apiresponse.SuccessDoc{data=Rate}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 500 {object} apiresponse.FailureDoc
// @Router /api/v1/rates/exchange [get]
func (h *Handler) Exchange(c fiber.Ctx) error {

	var filter ExchangeRateFilterDTO
	if err := h.validator.BindQueryAndValidate(c, &filter); err != nil {
		return apiresponse.Failure(c, fiber.StatusBadRequest, "Invalid query parameters")
	}

	response, err := h.service.Exchange(c.Context(), filter.FromCcy, filter.ToCcy)

	if err != nil {
		return h.handleServiceError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK,
		response,
		"exchange rate retrieved succesfully")
}

func (h *Handler) handleServiceError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrExchangeRateFailed):
		h.logger.Warnw(err.Error(), "error", err)
		return apiresponse.Failure(c, fiber.StatusBadRequest, err.Error())
	default:
		h.logger.Warnw("customer request failed", "error", err)
		return apiresponse.Failure(c, fiber.StatusInternalServerError, "Failed to process customer request")
	}
}
