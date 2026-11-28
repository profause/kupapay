package frankfurter

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/profause/kupapay/pkg/config"
	"github.com/profause/kupapay/pkg/httpclient"
	"github.com/profause/kupapay/pkg/logger"
)

var ErrClientInitialiseFailed = errors.New("frankfurter: unable to initialise client")

type Client interface {
	Rates(ctx context.Context, baseCcy, quoteCcy string) (*[]RateObject, error)
}

type RateObject struct {
	Date  string  `json:"date"`
	Base  string  `json:"base"`
	Quote string  `json:"quote"`
	Rate  float64 `json:"rate"`
}

// Client is a thin REST Client for the upstream service.
type client struct {
	http   *httpclient.Client
	logger *logger.Logger
	cfg    config.Service
}

// New builds a Client from the application config service.
func New(cfg config.Service, log *logger.Logger) (Client, error) {
	if log == nil {
		log = logger.NewNop()
	}

	frankfurterCfg := cfg.GetFrankFurterConfig()

	http, err := httpclient.New(
		httpclient.WithBaseURL(frankfurterCfg.URL),
		httpclient.WithLogger(log, httpclient.LogOptions{LogLatency: true}),
	)
	if err != nil {
		return nil, fmt.Errorf("IdentityPass: init http client: %w", errors.Join(ErrClientInitialiseFailed, err))
	}

	return &client{http: http, logger: log, cfg: cfg}, nil
}

func (c *client) Rates(ctx context.Context, baseCcy, quoteCcy string) (*[]RateObject, error) {

	query := fmt.Sprintf(
		"/rates?base=%s&quotes=%s",
		baseCcy,
		quoteCcy,
	)
	raw, err := c.http.Get(ctx, query, httpclient.Timeout(1*time.Minute))
	if err != nil {
		return nil, err
	}
	if !raw.IsSuccess() {
		return nil, fmt.Errorf("frankfurter: status %d: %s", raw.StatusCode, raw.Body)
	}

	var response []RateObject
	if err := raw.JSON(&response); err != nil {
		return nil, fmt.Errorf("frankfurter: %w", err)
	}

	return &response, nil
}
