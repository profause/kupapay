package payment

import (
	"github.com/profause/kupapay/internal/authctx"
	"github.com/profause/kupapay/pkg/routing"
)

var _ routing.Mountable = (*Handler)(nil)

func (h *Handler) Mount(s *routing.Surfaces) {
	instruction := s.JWT.Group("/payment/instruction", authctx.AttachRequestMeta)
	instruction.Post("", h.Get)

	instructions := s.JWT.Group("/payment/instructions", authctx.AttachRequestMeta)
	instructions.Post("", h.Create)
	instructions.Put("/:id", h.Update)
}
