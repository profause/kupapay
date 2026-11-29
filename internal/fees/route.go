package fees

import "github.com/profause/kupapay/pkg/routing"

var _ routing.Mountable = (*Handler)(nil)

func (h *Handler) Mount(s *routing.Surfaces) {
	s.JWT.Get("/fees", h.List)
	s.JWT.Post("/fees", h.Create)
	s.JWT.Get("/fees/:id", h.GetByID)
	s.JWT.Put("/fees/:id", h.Update)
	s.JWT.Delete("/fees/:id", h.Delete)
}
