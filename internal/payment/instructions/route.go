package payment

import (
	"github.com/profause/kupapay/internal/authctx"
	"github.com/profause/kupapay/pkg/routing"
)

var _ routing.Mountable = (*Handler)(nil)

func (h *Handler) Mount(s *routing.Surfaces) {
	instruction := s.JWT.Group("/payment/instruction", authctx.AttachRequestMeta)
	instruction.Post("", h.Get)
}
