package payment

import (
	"github.com/profause/kupapay/internal/authctx"
	"github.com/profause/kupapay/pkg/routing"
)

var _ routing.Mountable = (*Handler)(nil)

func (h *Handler) Mount(s *routing.Surfaces) {
	JWT := s.JWT.Group("/payment", authctx.AttachRequestMeta)
	JWT.Get("/providers", h.List)
	JWT.Post("/providers", h.Create)
	JWT.Get("/providers/:id", h.GetByID)
	JWT.Put("/providers/:id", h.Update)
	JWT.Delete("/providers/:id", h.Delete)
}
