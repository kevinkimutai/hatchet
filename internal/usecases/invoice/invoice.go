package invoice

import (

	// "net/http"

	"errors"

	"github.com/kevinkimutai/pdfgenerations/internal/dto"
	"github.com/kevinkimutai/pdfgenerations/internal/infra/services/hatchet"

	"gofr.dev/pkg/gofr"
)

type InvoiceUsecase struct {
	// Add any dependencies or configurations needed for the use case
	hatchet *hatchet.HatchetService
}

func NewInvoiceUsecase(hatchet *hatchet.HatchetService) *InvoiceUsecase {
	return &InvoiceUsecase{
		hatchet: hatchet,
	}
}

func (iu *InvoiceUsecase) GenerateInvoice(ctx *gofr.Context) (any, error) {
	// Implement the logic to generate an invoice

	// Bind the JSON request body to the User struct.
	// gofr automatically handles the unmarshalling.
	var invoiceRequest dto.InvoiceRequest

	if err := ctx.Bind(&invoiceRequest); err != nil {

		return nil, errors.New("error binding the request to struct")
	}

	// Check missing fields
	// if invoiceRequest.CompanyName == "" || invoiceRequest.Amount == 0 {
	// 	err := http.ErrorMissingParam{Params: []string{"company_name", "amount"}}

	// 	return nil, err
	// }

	// Start our tasks
	err := iu.hatchet.GenerateInvoiceTask(invoiceRequest)
	if err != nil {
		return nil, err
	}

	return "Invoice generated successfully", nil
}
