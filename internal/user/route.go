package user

import "github.com/profause/kupapay/pkg/routing"

var _ routing.Mountable = (*Handler)(nil)

func (h *Handler) Mount(s *routing.Surfaces) {
	s.JWT.Get("/users", h.List)
	s.JWT.Post("/users", h.Create)
	s.JWT.Get("/users/:id", h.GetByID)
	s.JWT.Put("/users/:id", h.Update)
	s.JWT.Delete("/users/:id", h.Delete)
}
