package transfer

import (
	"github.com/profause/kupapay/internal/authctx"
	"github.com/profause/kupapay/pkg/routing"
)

var _ routing.Mountable = (*Handler)(nil)

func (h *Handler) Mount(s *routing.Surfaces) {
	transfers := s.JWT.Group("/payment/transfers", authctx.AttachRequestMeta)
	transfers.Post("", h.Create)
	transfers.Get("", h.List)
	transfers.Get("/:id", h.GetByID)
	transfers.Put("/:id", h.Update)
	transfers.Delete("/:id", h.Delete)
}
