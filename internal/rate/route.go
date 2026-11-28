package rate

import (
	"github.com/profause/kupapay/internal/authctx"
	"github.com/profause/kupapay/pkg/routing"
)

var _ routing.Mountable = (*Handler)(nil)

func (h *Handler) Mount(s *routing.Surfaces) {

	JWT := s.JWT.Group("/rates", authctx.AttachRequestMeta)
	JWT.Get("", h.FetchRates)
	JWT.Get("/exchange", h.Exchange)
}
