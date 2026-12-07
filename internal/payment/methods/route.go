package payment

import (
	"github.com/profause/kupapay/internal/authctx"
	"github.com/profause/kupapay/pkg/routing"
)

var _ routing.Mountable = (*Handler)(nil)

func (h *Handler) Mount(s *routing.Surfaces) {
	JWT := s.JWT.Group("/payment", authctx.AttachRequestMeta)
	JWT.Get("/methods/sm", h.ListSm)
	JWT.Get("/methods", h.List)

	JWT.Post("/methods", h.Create)
	JWT.Get("/methods/:id", h.GetByID)
	JWT.Put("/methods/:id", h.Update)
	JWT.Delete("/methods/:id", h.Delete)
}
