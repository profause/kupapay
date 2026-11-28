package user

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

type UserRequest struct {
	Name         string `json:"name" validate:"required"`
	MobileNumber string `json:"mobileNumber" validate:"required"`
	Identifier   string `json:"identifier" validate:"required"`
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
// @Summary Create a user
// @Tags users
// @Accept json
// @Produce json
// @Param user body UserRequest true "User details"
// @Success 201 {object} apiresponse.SuccessDoc{data=User}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 409 {object} apiresponse.FailureDoc
// @Router /api/v1/users [post]
func (h *Handler) Create(c fiber.Ctx) error {
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	created, err := h.service.Create(c.Context(), User{
		Name:         request.Name,
		MobileNumber: request.MobileNumber,
		Identifier:   request.Identifier,
	})
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusCreated, created, "User created")
}

// GetByID godoc
// @Summary Get a user by ID or identifier
// @Tags users
// @Produce json
// @Param id path string true "User UUID or identifier"
// @Success 200 {object} apiresponse.SuccessDoc{data=User}
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/users/{id} [get]
func (h *Handler) GetByID(c fiber.Ctx) error {
	value := c.Params("id")
	id, parseErr := uuid.Parse(value)
	var result *User
	var err error
	if parseErr == nil {
		result, err = h.service.GetByID(c.Context(), id)
	} else {
		result, err = h.service.GetByIdentifier(c.Context(), value)
	}
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, result, "User retrieved")
}

// List godoc
// @Summary List users
// @Tags users
// @Produce json
// @Success 200 {object} apiresponse.SuccessDoc{data=[]User}
// @Router /api/v1/users [get]
func (h *Handler) List(c fiber.Ctx) error {
	users, err := h.service.List(c.Context())
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, users, "Users retrieved")
}

// Update godoc
// @Summary Update a user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User UUID"
// @Param user body UserRequest true "Updated user details"
// @Success 200 {object} apiresponse.SuccessDoc{data=User}
// @Failure 400 {object} apiresponse.FailureDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Failure 409 {object} apiresponse.FailureDoc
// @Router /api/v1/users/{id} [put]
func (h *Handler) Update(c fiber.Ctx) error {
	id, err := parseUserID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid user ID")
	}
	request, err := h.bindRequest(c)
	if err != nil {
		return h.validator.ErrorResponse(c, err)
	}
	updated, err := h.service.Update(c.Context(), User{
		ID:           id,
		Name:         request.Name,
		MobileNumber: request.MobileNumber,
		Identifier:   request.Identifier,
	})
	if err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, updated, "User updated")
}

// Delete godoc
// @Summary Delete a user
// @Tags users
// @Produce json
// @Param id path string true "User UUID"
// @Success 200 {object} apiresponse.SuccessDoc
// @Failure 404 {object} apiresponse.FailureDoc
// @Router /api/v1/users/{id} [delete]
func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := parseUserID(c)
	if err != nil {
		return apiresponse.Failure(c, http.StatusBadRequest, "Invalid user ID")
	}
	if err := h.service.Delete(c.Context(), id); err != nil {
		return h.handleError(c, err)
	}
	return apiresponse.Success(c, http.StatusOK, fiber.Map{"id": id}, "User deleted")
}

func (h *Handler) bindRequest(c fiber.Ctx) (*UserRequest, error) {
	var request UserRequest
	if err := h.validator.BindAndValidate(c, &request); err != nil {
		return nil, err
	}
	return &request, nil
}

func parseUserID(c fiber.Ctx) (uuid.UUID, error) {
	return uuid.Parse(c.Params("id"))
}

func (h *Handler) handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidUser):
		return apiresponse.Failure(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		return apiresponse.Failure(c, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrConflict):
		return apiresponse.Failure(c, http.StatusConflict, err.Error())
	default:
		if h.logger != nil {
			h.logger.Errorw("user request failed", "error", err)
		}
		return apiresponse.Failure(c, http.StatusInternalServerError, "Failed to process user request")
	}
}
