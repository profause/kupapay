package payment

type PaymentInstructionsRequest struct {
	Direction string `json:"direction" validate:"required"`
	Method    string `json:"method" validate:"required"`
}
