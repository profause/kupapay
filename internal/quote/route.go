package quote

import "github.com/profause/kupapay/pkg/routing"

var _ routing.Mountable = (*Handler)(nil)

func (h *Handler) Mount(s *routing.Surfaces) {
	s.JWT.Get("/quotes", h.List)
	s.JWT.Post("/quotes", h.Create)
	s.JWT.Get("/quotes/:id", h.GetByID)
	s.JWT.Put("/quotes/:id", h.Update)
	s.JWT.Delete("/quotes/:id", h.Delete)
}
