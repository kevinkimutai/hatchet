package hatchet

import (
	"context"
	"fmt"

	"github.com/hatchet-dev/hatchet/pkg/client/create"
	v1 "github.com/hatchet-dev/hatchet/pkg/v1"
	"github.com/hatchet-dev/hatchet/pkg/v1/factory"
	"github.com/hatchet-dev/hatchet/pkg/v1/worker"
	"github.com/hatchet-dev/hatchet/pkg/v1/workflow"
	wk "github.com/hatchet-dev/hatchet/pkg/worker"
	"github.com/kevinkimutai/pdfgenerations/internal/dto"
)

type HatchetService struct {
	Client v1.HatchetClient
}

func NewClient() (*HatchetService, error) {
	client, err := v1.NewHatchetClient()
	if err != nil {
		return nil, err
	}

	return &HatchetService{
		Client: client,
	}, nil
}

// GenerateInvoiceTask is the entry point for the invoice generation workflow.
// It publishes an event to Hatchet, triggering the entire workflow.
func (hs *HatchetService) GenerateInvoiceTask(invoiceDetails dto.InvoiceRequest) error {
	// The workflow's name, which must match the one registered in the worker.
	workflowName := "invoice-generation"

	// Publish a new event to trigger the workflow.
	// The event payload is the data needed by the first task in the workflow.
	err := hs.Client.Events().Push(context.Background(), workflowName, invoiceDetails)
	if err != nil {
		return fmt.Errorf("failed to push Hatchet event: %w", err)
	}

	fmt.Printf("Published event for invoice generation workflow with ID: %s\n", invoiceDetails.ID)
	return nil
}

// -- Hatchet Worker and Task Definitions --
// The following functions define the tasks and the workflow pipeline.
// In a real application, you would put these in a separate worker file.

// generatePDFTask is the first task in the pipeline. It simulates PDF generation.
func generatePDFTask(ctx context.Context, input dto.InvoiceRequest) (*dto.InvoiceRequest, error) {
	fmt.Printf("Task: Generating PDF for invoice %s...\n", input.ID)
	// Placeholder logic: in a real scenario, you would use a library to create the PDF.
	// We return a map with a 'pdf_url' to pass to the next task.
	generatedFileURL := fmt.Sprintf("/tmp/invoice-%s.pdf", input.ID)
	fmt.Printf("PDF generated: %s\n", generatedFileURL)

	input.InvoiceURL = generatedFileURL

	return &input, nil
}

// storeToS3Task is the second task. It simulates storing the PDF to S3.
func storeToS3Task(ctx context.Context, input string) (map[string]string, error) {
	pdfPath := input
	fmt.Printf("Task: Storing PDF from %s to S3...\n", pdfPath)
	// Placeholder logic: in a real scenario, you would upload the file to S3.
	s3Url := fmt.Sprintf("s3://my-bucket/invoices/invoice-%s.pdf", "placeholder")
	fmt.Printf("File stored to S3 at URL: %s\n", s3Url)

	return map[string]string{
		"s3_url": s3Url,
	}, nil
}

// sendEmailTask is the third and final task. It simulates sending an email.
func sendEmailTask(ctx context.Context, input map[string]string) error {
	s3Url := input["s3_url"]
	fmt.Printf("Task: Sending email with link %s...\n", s3Url)
	// Placeholder logic: use a library like SendGrid or Mailgun to send the email.
	fmt.Println("Email sent successfully!")
	return nil
}

func (hs *HatchetService) RegisterInvoiceWorkflows() error {
	// Define the sequential workflow pipeline using the factory pattern.
	invoiceWorkflow := factory.NewWorkflow[dto.InvoiceRequest, any](
		create.WorkflowCreateOpts[dto.InvoiceRequest]{
			Name:     "invoice-generation",
			OnEvents: []string{"invoice-generation"},
		},
		hs.Client,
	)

	// Add the tasks to the workflow. The output of one task becomes the input of the next.
	pdfTask := invoiceWorkflow.Task(
		create.WorkflowTask[dto.InvoiceRequest, any]{
			Name: "generate-pdf",
		},
		func(ctx wk.HatchetContext, input dto.InvoiceRequest) (any, error) {
			return generatePDFTask(ctx, input)
		},
	)

	invoiceWorkflow.Task(
        create.WorkflowTask[dto.InvoiceRequest, any]{
            Name: "store-to-s3",
            Parents: []create.NamedTask{
                pdfTask,
            },
        },
        func(ctx wk.HatchetContext, pdfOutput dto.InvoiceRequest) (any, error) {
    
            return storeToS3Task(ctx, pdfOutput.InvoiceURL)
        },
    )

	// invoiceWorkflow.Task(
	// 	create.WorkflowTask[map[string]string, any]{
	// 		Name: "send-email",
	// 		Parents: []create.NamedTask{
	// 			s3Task,
	// 		},
	// 	},
	// 	func(ctx worker.HatchetContext, _ map[string]string) (any, error) {
	// 		var s3Output map[string]string
	// 		err := ctx.ParentOutput(s3Task, &s3Output)
	// 		if err != nil {
	// 			return nil, err
	// 		}
	// 		return sendEmailTask(ctx, s3Output)
	// 	},
	// )

	// Create the worker and pass the workflows directly.
	worker, err := hs.Client.Worker(
		worker.WorkerOpts{
			Name: "invoice-worker",
			Workflows: []workflow.WorkflowBase{
				invoiceWorkflow,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("failed to create worker: %w", err)
	}

	// Start the worker to listen for events and execute tasks.
	_, err = worker.Start()
	if err != nil {
		return fmt.Errorf("failed to start worker: %w", err)
	}

	return nil
}
