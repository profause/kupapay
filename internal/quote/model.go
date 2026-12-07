package quote

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/fees"
	"github.com/profause/kupapay/internal/rate"
	"github.com/shopspring/decimal"
	"github.com/uptrace/bun"
)

type Quote struct {
	ID         uuid.UUID       `json:"id"`
	Rate       rate.Rate       `json:"rate"`
	Identifier string          `json:"identifier"`
	Amount     decimal.Decimal `json:"amount"`
	Direction  string          `json:"direction"`
	Fees       fees.Fee        `json:"fees" validate:"omitempty"`
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
	ExpiresAt  time.Time       `json:"expiresAt"`
}

type QuoteModel struct {
	bun.BaseModel `bun:"table:quotes,alias:quote"`
	ID            uuid.UUID       `bun:"id,pk,type:uuid,default:gen_random_uuid()"`
	RateID        uuid.UUID       `bun:"rate_id,type:uuid,notnull"`
	Rate          *rate.RateModel `bun:"rel:belongs-to,join:rate_id=id"`
	Identifier    string          `bun:"identifier,type:varchar,notnull"`
	Amount        decimal.Decimal `bun:"amount,type:numeric,notnull"`
	Direction     string          `bun:"direction,type:varchar,notnull"`
	Fees          json.RawMessage `bun:"fees,type:jsonb"`
	CreatedAt     time.Time       `bun:"created_at,type:timestamp,notnull,nullzero,default:current_timestamp"`
	UpdatedAt     time.Time       `bun:"updated_at,type:timestamp,notnull,nullzero,default:current_timestamp"`
	ExpiresAt     time.Time       `bun:"expires_at,type:timestamp,notnull,nullzero"`
}

func (model *QuoteModel) toQuote() (*Quote, error) {
	var quoteFees fees.Fee
	if len(model.Fees) > 0 && string(model.Fees) != "null" {
		if err := json.Unmarshal(model.Fees, &quoteFees); err != nil {
			return nil, fmt.Errorf("decode quote fees: %w", err)
		}
	}
	quote := &Quote{
		ID:         model.ID,
		Identifier: model.Identifier,
		Amount:     model.Amount,
		Direction:  model.Direction,
		Fees:       quoteFees,
		CreatedAt:  model.CreatedAt,
		UpdatedAt:  model.UpdatedAt,
		ExpiresAt:  model.ExpiresAt,
	}
	if model.Rate != nil {
		quote.Rate = rate.Rate{
			ID:        model.Rate.ID,
			CrossRate: model.Rate.CrossRate,
			BuyRate:   model.Rate.BuyRate,
			MidRate:   model.Rate.MidRate,
			SellRate:  model.Rate.SellRate,
			Margin:    model.Rate.Margin,
			Direction: model.Rate.Direction,
			CreatedAt: model.Rate.CreatedAt,
			UpdatedAt: model.Rate.UpdatedAt,
		}
	} else {
		quote.Rate.ID = model.RateID
	}
	return quote, nil
}

// ToQuote converts the stored model into its domain representation. It lets
// other packages embed a quote in their own responses without duplicating the
// bun-to-domain mapping.
func (model *QuoteModel) ToQuote() (*Quote, error) {
	return model.toQuote()
}

func rateToModel(value rate.Rate) *rate.RateModel {
	return &rate.RateModel{
		ID:        value.ID,
		CrossRate: value.CrossRate,
		BuyRate:   value.BuyRate,
		MidRate:   value.MidRate,
		SellRate:  value.SellRate,
		Margin:    value.Margin,
		Direction: value.Direction,
		CreatedAt: value.CreatedAt,
		UpdatedAt: value.UpdatedAt,
	}
}

type GetQuoteDTO struct {
	Amount         decimal.Decimal `json:"amount" validate:"required"`
	Identifier     string          `json:"identifier" validate:"required"`
	SourceCcy      string          `json:"sourceCcy" validate:"required"`
	DestinationCcy string          `json:"destinationCcy" validate:"required"`
}

type GetQuoteResponse struct {
	ID              uuid.UUID       `json:"id,omitempty"`
	Amount          decimal.Decimal `json:"amount" validate:"required"`
	Identifier      string          `json:"identifier" validate:"required"`
	Direction       string          `json:"direction"`
	ExpiresAt       time.Time       `json:"expiresAt"`
	Fee             decimal.Decimal `json:"fee"`
	ExchangeRate    decimal.Decimal `json:"exchangeRate"`
	TotalAmount     decimal.Decimal `json:"totalAmount"`
	ReceiveAmount   decimal.Decimal `json:"receiveAmount,omitempty"`
	SendCurrency    string          `json:"sendCurrency,omitempty"`
	ReceiveCurrency string          `json:"receiveCurrency,omitempty"`
}

func QuoteResponse(quote *Quote) (*GetQuoteResponse, error) {
	fee, err := quote.Fees.CalculateFee(quote.Amount)
	if err != nil {
		return nil, fmt.Errorf("calculate quote fee: %w", err)
	}
	totalAmount := quote.Amount.Add(fee)
	sendCurrency, receiveCurrency, _ := strings.Cut(quote.Direction, "_")
	receiveAmount := quote.Amount.Mul(quote.Rate.MidRate)

	return &GetQuoteResponse{
		ID:              quote.ID,
		Identifier:      quote.Identifier,
		Amount:          quote.Amount,
		Direction:       quote.Direction,
		Fee:             fee,
		TotalAmount:     totalAmount,
		ExchangeRate:    quote.Rate.MidRate,
		ExpiresAt:       quote.ExpiresAt,
		SendCurrency:    sendCurrency,
		ReceiveCurrency: receiveCurrency,
		ReceiveAmount:   receiveAmount,
	}, nil
}

func (model *QuoteModel) ToQuoteResponse() (*GetQuoteResponse, error) {
	quote, err := model.toQuote()
	if err != nil {
		return nil, err
	}
	return QuoteResponse(quote)
}
