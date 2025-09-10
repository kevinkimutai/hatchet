package usecase

import "github.com/kevinkimutai/pdfgenerations/internal/usecases/invoice"

type Usecases struct {
	Invoice *invoice.InvoiceUsecase
}

func NewUsecases(invoice *invoice.InvoiceUsecase) *Usecases {
	return &Usecases{
		Invoice: invoice,
	}
}
