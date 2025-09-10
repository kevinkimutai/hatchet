package dto

import "time"

type InvoiceRequest struct {
	ID           string        `json:"invoice_id"`
	CompanyName  string        `json:"customer_name"`
	ClientName   string        `json:"client_name"`
	InvoiceItems []InvoiceItem `json:"invoice_items"`
	Amount       float64       `json:"amount"`
	DueDate      time.Time     `json:"due_date"`
	Notes        string        `json:"notes"`
	InvoiceURL   string        `json:"invoice_url,omitempty"`
}

type InvoiceItem struct {
	Quantity   int     `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
	TotalPrice float64 `json:"total_price"`
}
