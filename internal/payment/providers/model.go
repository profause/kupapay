package payment

import (
	"time"

	methods "github.com/profause/kupapay/internal/payment/methods"
	"github.com/uptrace/bun"
)

type PaymentProviderRequest struct {
	ID     string `json:"id" example:"PAYSTACK"`
	Name   string `json:"name" example:"Paystack"`
	Status string `json:"status" example:"ACTIVE,DISABLED"`
}

// PaymentProviderModel is the stored representation of a payment provider.
// PaymentMethods is the inverse of PaymentMethodModel.ProviderID, so the
// payment_methods table must exist before this table is created with foreign
// keys.
type PaymentProviderModel struct {
	bun.BaseModel  `bun:"table:payment_providers,alias:payment_provider"`
	ID             string                       `bun:"id,pk,type:varchar"`
	Name           string                       `bun:"name,notnull,type:varchar"`
	PaymentMethods []methods.PaymentMethodModel `bun:"rel:has-many,join:id=provider_id"`
	Status         string                       `bun:"status,notnull,type:varchar" json:"status" example:"ACTIVE,DISABLED"`
	CreatedAt      time.Time                    `bun:"created_at,type:timestamp,notnull,nullzero,default:current_timestamp"`
	UpdatedAt      time.Time                    `bun:"updated_at,type:timestamp,notnull,nullzero,default:current_timestamp"`
}

type PaymentProviderResponse struct {
	ID             string                          `json:"id"`
	Name           string                          `json:"name"`
	PaymentMethods []methods.PaymentMethodResponse `json:"paymentMethods"`
	Status         string                          `json:"status" example:"ACTIVE,DISABLED"`
}

func (model *PaymentProviderModel) ToResponse() *PaymentProviderResponse {
	provider := &PaymentProviderResponse{
		ID:             model.ID,
		Name:           model.Name,
		PaymentMethods: make([]methods.PaymentMethodResponse, 0, len(model.PaymentMethods)),
		Status:         model.Status,
	}
	for i := range model.PaymentMethods {
		provider.PaymentMethods = append(provider.PaymentMethods, *model.PaymentMethods[i].ToResponse())
	}
	return provider
}
