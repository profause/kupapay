package payment

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/fees"
	"github.com/uptrace/bun"
)

const (
	StatusActive   = "ACTIVE"
	StatusDisabled = "DISABLED"
)

// NormalizeStatus trims and uppercases a payment status. An empty status
// defaults to ACTIVE; unsupported values report ok=false.
func NormalizeStatus(value string) (string, bool) {
	status := strings.ToUpper(strings.TrimSpace(value))
	if status == "" {
		return StatusActive, true
	}
	switch status {
	case StatusActive, StatusDisabled:
		return status, true
	default:
		return "", false
	}
}

type CreatePaymentMethodRequest struct {
	ID                uuid.UUID `json:"id"`
	Name              string    `json:"name" validate:"required"`
	Type              string    `json:"type" validate:"required,oneof=MOBILEMONEY BANK"`
	ProviderId        string    `json:"providerId" validate:"required"`
	Alias             string    `json:"alias" validate:"omitempty"`
	Description       string    `json:"description"`
	SupportedCurrency string    `json:"supportedCurrency" validate:"required"`
	Status            string    `json:"status" example:"ACTIVE,DISABLED"`
	FeeAccount        string    `json:"feeAccount"`
	PoolAccount       string    `json:"poolAccount"`
	FeeId             uuid.UUID `json:"feeId,omitempty" validate:"omitempty,uuid"`
	ReferenceFormat   string    `json:"referenceFormat,omitempty" validate:"omitempty"`
}

type PaymentMethodModel struct {
	bun.BaseModel     `bun:"table:payment_methods,alias:payment_method"`
	ID                uuid.UUID      `bun:"id,pk,type:uuid,default:gen_random_uuid()"`
	Name              string         `bun:"name,notnull,type:varchar"`
	Type              string         `bun:"type,notnull,type:varchar"`
	ProviderID        string         `bun:"provider_id,notnull,type:varchar"`
	Alias             string         `bun:"alias,nullzero,type:varchar"`
	Description       string         `bun:"description,nullzero,type:varchar"`
	SupportedCurrency string         `bun:"supported_currency,notnull,type:varchar"`
	Status            string         `bun:"status,notnull,type:varchar"`
	FeeAccount        string         `bun:"fee_account,notnull,type:varchar"`
	PoolAccount       string         `bun:"pool_account,notnull,type:varchar"`
	FeeID             uuid.UUID      `bun:"fee_id,type:uuid,nullzero"`
	Fee               *fees.FeeModel `bun:"rel:belongs-to,join:fee_id=id"`
	ReferenceFormat   string         `bun:"reference_format,notnull,type:varchar"`
	CreatedAt         time.Time      `bun:"created_at,type:timestamp,notnull,nullzero,default:current_timestamp"`
	UpdatedAt         time.Time      `bun:"updated_at,type:timestamp,notnull,nullzero,default:current_timestamp"`
}

type CreatePaymentMethodResponse struct {
	ID                uuid.UUID `json:"id"`
	Name              string    `json:"name"`
	Type              string    `json:"type"`
	ProviderID        string    `json:"providerId"`
	Alias             string    `json:"alias" validate:"omitempty"`
	Description       string    `json:"description"`
	SupportedCurrency string    `json:"supportedCurrency"`
	Status            string    `json:"status" example:"ACTIVE,DISABLED"`
	FeeAccount        string    `json:"feeAccount"`
	PoolAccount       string    `json:"poolAccount"`
	FeeId             uuid.UUID `json:"feeId,omitempty"`
	ReferenceFormat   string    `json:"referenceFormat,omitempty"`
}

type PaymentMethodResponse struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	Type            string    `json:"type"`
	ProviderID      string    `json:"providerId"`
	Alias           string    `json:"alias" validate:"omitempty"`
	ReferenceFormat string    `json:"referenceFormat,omitempty"`
}

// ToResponse converts the stored payment method into its API representation.
// It is exported so other packages can embed payment methods in their own
// responses.
func (model *PaymentMethodModel) ToResponse() *CreatePaymentMethodResponse {
	return &CreatePaymentMethodResponse{
		ID:                model.ID,
		Name:              model.Name,
		Type:              model.Type,
		ProviderID:        model.ProviderID,
		Alias:             model.Alias,
		Description:       model.Description,
		SupportedCurrency: model.SupportedCurrency,
		Status:            model.Status,
		FeeAccount:        model.FeeAccount,
		PoolAccount:       model.PoolAccount,
		FeeId:             model.FeeID,
		ReferenceFormat:   model.ReferenceFormat,
	}
}

func (model *CreatePaymentMethodResponse) ToShortResponse() *PaymentMethodResponse {
	return &PaymentMethodResponse{
		ID:              model.ID,
		Name:            model.Name,
		Type:            model.Type,
		ProviderID:      model.ProviderID,
		Alias:           model.Alias,
		ReferenceFormat: model.ReferenceFormat,
	}
}

type PaymentMethodFilter struct {
	search            string `query:"search"`
	Name              string `query:"name"`
	Type              string `query:"type"`
	SupportedCurrency string `query:"currency"`
	Direction         string `query:"direction" example:"XOF_GHS,GHS_XOF"`
	Status            string `query:"status"`
}
