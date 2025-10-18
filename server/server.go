package server

import (
	"net/http"
	"vault_kyber/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	kyberService *service.KyberService
	router       *chi.Mux
}

func New() *Server {
	server := &Server{
		kyberService: &service.KyberService{},
		router:       chi.NewRouter(),
	}

	server.configureMiddleware()
	server.configureRouter()

	return server
}

func (s *Server) configureMiddleware() {
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)
}

func (s *Server) configureRouter() {
	r := chi.NewRouter()
	r.Post("/keys/{name}", s.CreateKey)
	r.Post("/encrypt/{name}", s.EncryptData)
	r.Post("/decrypt/{name}", s.DecryptData)

	s.router.Mount("/v1/transit", r)
}

func (s *Server) Start() {
	err := http.ListenAndServe(":8080", s.router)
	if err != nil {
		panic(err)
	}
}
