package main

import (
	"github.com/kevinkimutai/pdfgenerations/internal/infra/services/hatchet"
	usecase "github.com/kevinkimutai/pdfgenerations/internal/usecases"
	"github.com/kevinkimutai/pdfgenerations/internal/usecases/invoice"
	"github.com/kevinkimutai/pdfgenerations/server"
)

func main() {
	// Svcs
	hatchetSvc, err := hatchet.NewClient()
	if err != nil {
		panic(err)
	}

	err = hatchetSvc.RegisterInvoiceWorkflows()
	if err != nil {
		panic(err)
	}
	// Usecases initialization
	invoiceUsecase := invoice.NewInvoiceUsecase(hatchetSvc)
	useCases := usecase.NewUsecases(invoiceUsecase)

	// Application entry point
	appServer := server.NewServer(useCases)
	appServer.StartServer()
}
