package payment

// PaymentInstructionsRequest identifies the collection method the sender chose.
type PaymentInstructionsRequest struct {
	Direction string `json:"direction" validate:"required" example:"GHS_XOF"`
	// Method is the payment method ID, alias, or name as listed by the
	// payment methods endpoint (e.g. "MTN").
	Method string `json:"method" validate:"required,max=128" example:"MTN"`
}

// PaymentInstructionsResponse is the pool account the sender pays into. The
// account belongs to the Kupapay operating account for the resolved method.
type PaymentInstructionsResponse struct {
	Direction       string `json:"direction" example:"GHS_XOF"`
	Method          string `json:"method" example:"MTN Mobile Money"`
	Alias           string `json:"alias,omitempty" example:"MTN"`
	Type            string `json:"type" example:"MOBILEMONEY,BANK"`
	ProviderName    string `json:"providerName,omitempty" example:"MTN Ghana"`
	Currency        string `json:"currency" example:"GHS"`
	Account         string `json:"account" example:"0244000000"`
	ReferenceFormat string `json:"referenceFormat,omitempty" example:"KP-{id}"`
}
