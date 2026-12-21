package transfer

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/quote"
	"github.com/shopspring/decimal"
	"github.com/uptrace/bun"
)

// Transfer lifecycle statuses. A transfer starts in DRAFT; the remaining
// statuses are the settlement states an ops workflow moves it through.
const (
	StatusDraft            = "DRAFT"
	StatusAwaitingPayment  = "AWAITING_PAYMENT"
	StatusPaymentSubmitted = "PAYMENT_SUBMITTED"
	StatusPaymentRejected  = "PAYMENT_REJECTED"
	StatusPaymentConfirmed = "PAYMENT_CONFIRMED"
	StatusPayoutInProgress = "PAYOUT_IN_PROGRESS"
	StatusPaid             = "PAID"
	StatusFailed           = "FAILED"
	StatusCancelled        = "CANCELLED"
	StatusExpired          = "EXPIRED"
)

var transferStatuses = []string{
	StatusDraft,
	StatusAwaitingPayment,
	StatusPaymentSubmitted,
	StatusPaymentRejected,
	StatusPaymentConfirmed,
	StatusPayoutInProgress,
	StatusPaid,
	StatusFailed,
	StatusCancelled,
	StatusExpired,
}

// NormalizeStatus trims and uppercases a transfer status. An empty value
// defaults to DRAFT; unsupported values report ok=false.
func NormalizeStatus(value string) (string, bool) {
	status := strings.ToUpper(strings.TrimSpace(value))
	if status == "" {
		return StatusDraft, true
	}
	for _, candidate := range transferStatuses {
		if candidate == status {
			return status, true
		}
	}
	return "", false
}

type TransferRequest struct {
	Amount      decimal.Decimal `json:"amount" validate:"required"`
	Direction   string          `json:"direction" validate:"required"`
	Reference   string          `json:"reference" validate:"required,max=64"`
	Identifier  string          `json:"identifier" validate:"required,max=128"` // how the quote is resolved
	Beneficiary Beneficiary     `json:"beneficiary" validate:"required"`
	Sender      Sender          `json:"sender" validate:"required"`
	// Status is ignored on create (a transfer always starts in DRAFT) and
	// applied on update when provided.
	Status  string `json:"status,omitempty" validate:"omitempty,oneof=DRAFT AWAITING_PAYMENT PAYMENT_SUBMITTED PAYMENT_REJECTED PAYMENT_CONFIRMED PAYOUT_IN_PROGRESS PAID FAILED CANCELLED EXPIRED"`
	QuoteID string `json:"quoteId,omitempty" validate:"omitempty,uuid"`
}

type TransferModel struct {
	bun.BaseModel     `bun:"table:transfers,alias:transfers"`
	ID                uuid.UUID         `bun:"id,pk,type:uuid,default:gen_random_uuid()"`
	Amount            decimal.Decimal   `bun:"amount,type:numeric,notnull"`
	Direction         string            `bun:"direction,type:varchar,notnull"`
	Reference         string            `bun:"reference,type:varchar,notnull,unique"`
	Identifier        string            `bun:"identifier,type:varchar,notnull"` // how the quote is resolved
	Beneficiary       Beneficiary       `bun:"beneficiary,type:jsonb,notnull"`
	Sender            Sender            `bun:"sender,type:jsonb,notnull"`
	QuoteID           uuid.UUID         `bun:"quote_id,type:uuid,notnull"`
	Quote             *quote.QuoteModel `bun:"rel:belongs-to,join:quote_id=id"`
	Status            string            `bun:"status,type:varchar,notnull,default:'DRAFT'"`
	UpdatedAt         time.Time         `bun:"updated_at,type:timestamp,notnull,nullzero,default:current_timestamp"`
	CreatedAt         time.Time         `bun:"created_at,type:timestamp,notnull,nullzero,default:current_timestamp"`
	DeletedAt         time.Time         `bun:"deleted_at,type:timestamp,nullzero"`
	ReconcilisationID string            `bun:"reconciliation_id,type:varchar,nullzero"`
}

type Beneficiary struct {
	Name          string                 `json:"name" validate:"required,max=128"`
	Address       string                 `json:"address" validate:"required,max=256"`
	PaymentMethod string                 `json:"paymentMethod" validate:"required,max=32"`
	AccountNumber string                 `json:"accountNumber" validate:"required,max=64"`
	MetaData      map[string]interface{} `json:"metadata" validate:"omitempty"`
}

type Sender struct {
	Name         string `json:"name" validate:"required,max=128"`
	Address      string `json:"address,omitempty,max=256"`
	MobileNumber string `json:"mobileNumber,omitempty,max=32"`
}

type TransferResponse struct {
	ID                uuid.UUID               `json:"id"`
	Amount            decimal.Decimal         `json:"amount"`
	Direction         string                  `json:"direction"`
	Reference         string                  `json:"reference"`
	Identifier        string                  `json:"identifier"`
	Status            string                  `json:"status"`
	Quote             *quote.GetQuoteResponse `json:"quote,omitempty"`
	Beneficiary       Beneficiary             `json:"beneficiary"`
	Sender            Sender                  `json:"sender"`
	ReconcilisationID string                  `json:"reconciliationId,omitempty"`
	CreatedAt         time.Time               `json:"createdAt"`
	UpdatedAt         time.Time               `json:"updatedAt"`
}

// ToResponse converts the stored model into its API representation. The Quote
// is included when the relation was loaded with the transfer.
func (model *TransferModel) ToResponse() (*TransferResponse, error) {
	response := &TransferResponse{
		ID:                model.ID,
		Amount:            model.Amount,
		Direction:         model.Direction,
		Reference:         model.Reference,
		Identifier:        model.Identifier,
		Status:            model.Status,
		Beneficiary:       model.Beneficiary,
		Sender:            model.Sender,
		ReconcilisationID: model.ReconcilisationID,
		CreatedAt:         model.CreatedAt,
		UpdatedAt:         model.UpdatedAt,
	}
	if model.Quote != nil {
		quoteResponse, err := model.Quote.ToQuoteResponse()
		if err != nil {
			return nil, err
		}
		response.Quote = quoteResponse
	}
	return response, nil
}
