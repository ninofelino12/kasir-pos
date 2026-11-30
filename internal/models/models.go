package models

import "time"

type Category struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type Product struct {
	ID            int       `json:"id"`
	CategoryID    *int      `json:"category_id"`
	CategoryName  *string   `json:"category_name,omitempty"`
	Name          string    `json:"name"`
	SKU           string    `json:"sku"`
	Barcode       *string   `json:"barcode"`
	PurchasePrice float64   `json:"purchase_price"`
	SellingPrice  float64   `json:"selling_price"`
	Stock         int       `json:"stock"`
	ImageURL      *string   `json:"image_url"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type TransactionItemRequest struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

type CheckoutRequest struct {
	UserID        *int                     `json:"user_id"`
	CustomerID    *int                     `json:"customer_id"`
	Discount      float64                  `json:"discount"`
	Tax           float64                  `json:"tax"`
	PaymentMethod string                   `json:"payment_method"`
	AmountPaid    float64                  `json:"amount_paid"`
	Items         []TransactionItemRequest `json:"items"`
}

type TransactionResponse struct {
	ID           int     `json:"id"`
	InvoiceNo    string  `json:"invoice_number"`
	Subtotal     float64 `json:"subtotal"`
	Discount     float64 `json:"discount"`
	Tax          float64 `json:"tax"`
	TotalAmount  float64 `json:"total_amount"`
	AmountPaid   float64 `json:"amount_paid"`
	ChangeAmount float64 `json:"change_amount"`
	PaymentMethod string `json:"payment_method"`
	CreatedAt    string  `json:"created_at"`
	Items        []TransactionItemResponse `json:"items,omitempty"`
}

type TransactionItemResponse struct {
	ID           int     `json:"id"`
	ProductID    int     `json:"product_id"`
	ProductName  string  `json:"product_name"`
	Quantity     int     `json:"quantity"`
	Price        float64 `json:"price"`
	Subtotal     float64 `json:"subtotal"`
}

type Customer struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
	Points int   `json:"points"`
}

type CustomerRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

type ReportRequest struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type ReportResponse struct {
	TotalTransactions int       `json:"total_transactions"`
	TotalSales        float64   `json:"total_sales"`
	TotalTax          float64   `json:"total_tax"`
	TotalDiscount     float64   `json:"total_discount"`
	Transactions      []TransactionResponse `json:"transactions"`
}

type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
