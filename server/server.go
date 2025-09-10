package server

import (
	usecase "github.com/kevinkimutai/pdfgenerations/internal/usecases"
	"gofr.dev/pkg/gofr"
)

type Server struct {
	app      *gofr.App
	usecases *usecase.Usecases
}

func NewServer(useCases *usecase.Usecases) *Server {
	// initialize gofr object
	app := gofr.New()

	return &Server{
		app:      app,
		usecases: useCases,
	}
}

func (s *Server) StartServer() {
	// register routes
	// invoice routes
	s.app.POST("/invoice", s.usecases.Invoice.GenerateInvoice)

	s.app.Run()
}
