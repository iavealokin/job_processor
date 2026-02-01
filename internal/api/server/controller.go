package server

import (
	"github.com/go-chi/chi/v5"
)

func (s *Server) NewController() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/tasks", s.CreateTaskHandler)
		r.Get("/tasks/{id}", s.GetTaskHandler)
		r.Delete("/tasks/{id}", s.DeleteTaskHandler)
		r.Get("/tasks", s.GetTasksHandler)
	}
}
