package payment

import (
	"time"

	"github.com/google/uuid"
	methods "github.com/profause/kupapay/internal/payment/methods"
	"github.com/uptrace/bun"
)

type PaymentInstructionModel struct {
	bun.BaseModel   `bun:"table:payment_instructions,alias:pi"`
	UUID            uuid.UUID                   `bun:"uuid,pk,type:uuid,default:gen_random_uuid()" json:"uuid"`
	Direction       string                      `bun:"direction,notnull,type:varchar" json:"direction"`
	MethodID        uuid.UUID                   `bun:"method_id,notnull,type:uuid" json:"methodId"`
	Account         string                      `bun:"account,notnull,type:varchar" json:"account"`
	AccountName     string                      `bun:"account_name,notnull,type:varchar" json:"accountName"`
	ReferenceFormat string                      `bun:"reference_format,nullzero,type:varchar" json:"referenceFormat,omitempty"`
	Method          *methods.PaymentMethodModel `bun:"rel:belongs-to,join:method_id=id" json:"method"`
	Provider        string                      `bun:"provider,nullzero,type:varchar" json:"provider,omitempty"`
	CreatedAt       time.Time                   `bun:"created_at,type:timestamp,notnull,nullzero,default:current_timestamp" json:"createdAt"`
	UpdatedAt       time.Time                   `bun:"updated_at,type:timestamp,notnull,nullzero,default:current_timestamp" json:"updatedAt"`
}

// CreatePaymentInstructionRequest defines the fields for creating or updating
// the pool account a sender pays into for a direction and payment method.
type CreatePaymentInstructionRequest struct {
	Direction       string `json:"direction" validate:"required" example:"GHS_XOF"`
	MethodID        string `json:"methodId" validate:"required,uuid" example:"7e57c1a7-2f37-4a8a-9a1e-6a4e1e2c3b4d"`
	Account         string `json:"account" validate:"required" example:"0244000000"`
	AccountName     string `json:"accountName" validate:"required" example:"Kupapay Ghana"`
	ReferenceFormat string `json:"referenceFormat,omitempty" validate:"omitempty" example:"KP-{id}"`
	Provider        string `json:"provider,omitempty" validate:"required" example:"MTN Ghana"`
}

// PaymentInstructionResponse is the stored payment instruction returned by the
// management endpoints.
type PaymentInstructionResponse struct {
	Direction       string `json:"direction" example:"GHS_XOF"`
	Account         string `json:"account" example:"0244000000"`
	AccountName     string `json:"accountName" example:"Kupapay Ghana"`
	ReferenceFormat string `json:"referenceFormat,omitempty" example:"KP-{id}"`
	Provider        string `json:"provider,omitempty" example:"MTN Ghana"`
}

// PaymentInstructionsRequest identifies the collection method the sender chose.
type PaymentInstructionsRequest struct {
	Direction string `json:"direction" validate:"required" example:"GHS_XOF"`
	// Method is the payment method ID, alias, or name as listed by the
	// payment methods endpoint (e.g. "MTN").
	Method     string `json:"method" validate:"required,max=128" example:"MTN"`
	Identifier string `json:"identifier,omitempty" validate:"omitempty,max=128" example:"0244000000"`
}

// PaymentInstructionsResponse is the pool account the sender pays into. The
// account belongs to the Kupapay operating account for the resolved method.
type CreatePaymentInstructionResponse struct {
	UUID            uuid.UUID `json:"uuid"`
	MethodID        uuid.UUID `json:"methodId"`
	Direction       string    `json:"direction" example:"GHS_XOF"`
	Method          string    `json:"method" example:"MTN Mobile Money"`
	Alias           string    `json:"alias,omitempty" example:"MTN"`
	Type            string    `json:"type" example:"MOBILEMONEY,BANK"`
	Provider        string    `json:"providerName,omitempty" example:"MTN Ghana"`
	Currency        string    `json:"currency" example:"GHS"`
	Account         string    `json:"account" example:"0244000000"`
	AccountName     string    `json:"accountName" example:"Kupapay Ghana"`
	ReferenceFormat string    `json:"referenceFormat,omitempty" example:"KP-{id}"`
}

func (model *PaymentInstructionModel) ToResponse() *CreatePaymentInstructionResponse {
	response := &CreatePaymentInstructionResponse{
		UUID:            model.UUID,
		MethodID:        model.MethodID,
		Type:            model.Method.Type,
		Currency:        model.Method.SupportedCurrency,
		Method:          model.Method.Name,
		Direction:       model.Direction,
		Account:         model.Account,
		AccountName:     model.AccountName,
		ReferenceFormat: model.ReferenceFormat,
	}
	if model.Method != nil {
		response.Method = model.Method.Name
		response.Alias = model.Method.Alias
		response.Type = model.Method.Type
		response.Currency = model.Method.SupportedCurrency
	}
	return response
}

func (model *PaymentInstructionModel) ToInstructionResponse() *PaymentInstructionResponse {
	return &PaymentInstructionResponse{
		Direction:       model.Direction,
		Account:         model.Account,
		AccountName:     model.AccountName,
		ReferenceFormat: model.ReferenceFormat,
		Provider:        model.Provider,
	}
}
