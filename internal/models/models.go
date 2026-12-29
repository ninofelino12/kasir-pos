package models

import "time"

type Cashier struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	AvatarColor string    `json:"avatar_color"`
	Role        string    `json:"role"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CashierRequest struct {
	Name        string `json:"name"`
	AvatarColor string `json:"avatar_color"`
	Role        string `json:"role"`
	IsActive    *bool  `json:"is_active"`
}

type Category struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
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
	Unit          string    `json:"unit"`
	ReorderLevel  int       `json:"reorder_level"`
	IsActive      bool      `json:"is_active"`
	ImageURL      *string   `json:"image_url"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type TransactionItemRequest struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

type CheckoutRequest struct {
	UserID             *int                     `json:"user_id"`
	CashierID          *int                     `json:"cashier_id"`
	CashboxSessionID   *int                     `json:"cashbox_session_id"`
	CustomerID         *int                     `json:"customer_id"`
	Discount           float64                  `json:"discount"`
	Tax                float64                  `json:"tax"`
	PaymentMethod      string                   `json:"payment_method"`
	AmountPaid         float64                  `json:"amount_paid"`
	IdempotencyKey     string                   `json:"idempotency_key"`
	AllowNegativeStock bool                     `json:"allow_negative_stock"`
	Items              []TransactionItemRequest `json:"items"`
}

type VoidTransactionRequest struct {
	CashierID *int   `json:"cashier_id"`
	Reason    string `json:"reason"`
	Status    string `json:"status"` // "voided" or "refunded"
}

type TransactionResponse struct {
	ID               int                       `json:"id"`
	InvoiceNo        string                    `json:"invoice_number"`
	CashierID        *int                      `json:"cashier_id,omitempty"`
	CashboxSessionID *int                      `json:"cashbox_session_id,omitempty"`
	CustomerID       *int                      `json:"customer_id,omitempty"`
	Subtotal         float64                   `json:"subtotal"`
	Discount         float64                   `json:"discount"`
	Tax              float64                   `json:"tax"`
	TotalAmount      float64                   `json:"total_amount"`
	AmountPaid       float64                   `json:"amount_paid"`
	ChangeAmount     float64                   `json:"change_amount"`
	PaymentMethod    string                    `json:"payment_method"`
	Status           string                    `json:"status"`
	VoidReason       *string                   `json:"void_reason,omitempty"`
	CreatedAt        string                    `json:"created_at"`
	Items            []TransactionItemResponse `json:"items,omitempty"`
}

type TransactionItemResponse struct {
	ID          int     `json:"id"`
	ProductID   int     `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
	Subtotal    float64 `json:"subtotal"`
}

type Customer struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Email  string `json:"email"`
	Points int    `json:"points"`
}

type CustomerRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

type Cashbox struct {
	ID            int       `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Location      string    `json:"location"`
	SingleSession bool      `json:"single_session"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}

type CashboxSession struct {
	ID                 int        `json:"id"`
	CashboxID          int        `json:"cashbox_id"`
	CashboxName        string     `json:"cashbox_name,omitempty"`
	CashierID          int        `json:"cashier_id"`
	CashierName        string     `json:"cashier_name,omitempty"`
	OpeningBalance     float64    `json:"opening_balance"`
	ExpectedClosing    float64    `json:"expected_closing"`
	CountedClosing     *float64   `json:"counted_closing,omitempty"`
	CashDifference     *float64   `json:"cash_difference,omitempty"`
	Status             string     `json:"status"`
	Note               *string    `json:"note,omitempty"`
	OpenedAt           time.Time  `json:"opened_at"`
	ClosedAt           *time.Time `json:"closed_at,omitempty"`
	ClosedByCashierID  *int       `json:"closed_by_cashier_id,omitempty"`
	ReviewedByCashierID *int      `json:"reviewed_by_cashier_id,omitempty"`
	ReviewNote         *string    `json:"review_note,omitempty"`
	ReviewedAt         *time.Time `json:"reviewed_at,omitempty"`
}

type CashboxMovement struct {
	ID                  int       `json:"id"`
	SessionID           int       `json:"session_id"`
	MovementType        string    `json:"movement_type"`
	Amount              float64   `json:"amount"`
	ReferenceType       *string   `json:"reference_type,omitempty"`
	ReferenceID         *int      `json:"reference_id,omitempty"`
	ActorCashierID      *int      `json:"actor_cashier_id,omitempty"`
	ApprovedByCashierID *int      `json:"approved_by_cashier_id,omitempty"`
	Note                *string   `json:"note,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

type OpenSessionRequest struct {
	CashierID      int     `json:"cashier_id"`
	OpeningBalance float64 `json:"opening_balance"`
	Note           string  `json:"note"`
}

type CashboxMovementRequest struct {
	MovementType        string  `json:"movement_type"`
	Amount              float64 `json:"amount"`
	ReferenceType       string  `json:"reference_type"`
	ReferenceID         *int    `json:"reference_id"`
	ActorCashierID      *int    `json:"actor_cashier_id"`
	ApprovedByCashierID *int    `json:"approved_by_cashier_id"`
	Note                string  `json:"note"`
}

type CloseSessionRequest struct {
	CashierID      int     `json:"cashier_id"`
	CountedClosing float64 `json:"counted_closing"`
	Note           string  `json:"note"`
}

type ApproveCloseRequest struct {
	SupervisorCashierID int     `json:"supervisor_cashier_id"`
	AdjustmentAmount    float64 `json:"adjustment_amount"`
	ReviewNote          string  `json:"review_note"`
}

type Supplier struct {
	ID        int       `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Phone     *string   `json:"phone"`
	Email     *string   `json:"email"`
	Address   *string   `json:"address"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type SupplierRequest struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Address string `json:"address"`
}

type GoodsReceipt struct {
	ID                 int                `json:"id"`
	ReceiptNumber      string             `json:"receipt_number"`
	SupplierID         *int               `json:"supplier_id"`
	SupplierName       *string            `json:"supplier_name,omitempty"`
	PurchaseOrderID    *int               `json:"purchase_order_id"`
	DeliveryNoteNumber *string            `json:"delivery_note_number"`
	DeliveryDate       *string            `json:"delivery_date"`
	ReceivedDate       *string            `json:"received_date"`
	Reference          *string            `json:"reference"`
	Status             string             `json:"status"`
	Notes              *string            `json:"notes"`
	CreatedByCashierID *int               `json:"created_by_cashier_id"`
	ApprovedByCashierID *int              `json:"approved_by_cashier_id"`
	ApprovedAt         *time.Time         `json:"approved_at,omitempty"`
	PostedAt           *time.Time         `json:"posted_at,omitempty"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
	Items              []GoodsReceiptItem `json:"items,omitempty"`
	Documents          []DeliveryDocument `json:"documents,omitempty"`
}

type GoodsReceiptItem struct {
	ID              int      `json:"id"`
	GoodsReceiptID  int      `json:"goods_receipt_id"`
	ProductID       *int     `json:"product_id"`
	ProductName     *string  `json:"product_name,omitempty"`
	Description     string   `json:"description"`
	DocumentQty     int      `json:"document_qty"`
	ReceivedQty     int      `json:"received_qty"`
	DamagedQty      int      `json:"damaged_qty"`
	DamagedReason   *string  `json:"damaged_reason,omitempty"`
	Unit            string   `json:"unit"`
	UnitPrice       float64  `json:"unit_price"`
	DiscrepancyFlag *string  `json:"discrepancy_flag,omitempty"`
	OCRConfidence   *float64 `json:"ocr_confidence,omitempty"`
	MatchedBy       string   `json:"matched_by"`
}

type GoodsReceiptRequest struct {
	SupplierID         *int               `json:"supplier_id"`
	PurchaseOrderID    *int               `json:"purchase_order_id"`
	DeliveryNoteNumber string             `json:"delivery_note_number"`
	DeliveryDate       string             `json:"delivery_date"`
	ReceivedDate       string             `json:"received_date"`
	Reference          string             `json:"reference"`
	Notes              string             `json:"notes"`
	CreatedByCashierID *int               `json:"created_by_cashier_id"`
	IdempotencyKey    string             `json:"idempotency_key"`
	Items              []GoodsReceiptItem `json:"items"`
}

type DeliveryDocument struct {
	ID                  int       `json:"id"`
	GoodsReceiptID      int       `json:"goods_receipt_id"`
	FileName            string    `json:"file_name"`
	MimeType            string    `json:"mime_type"`
	FileSize            int64     `json:"file_size"`
	StoragePath         string    `json:"storage_path"`
	StorageURL          *string   `json:"storage_url,omitempty"`
	UploadedByCashierID *int      `json:"uploaded_by_cashier_id,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

type OCRResult struct {
	ID           int         `json:"id"`
	DocumentID   int         `json:"document_id"`
	Status       string      `json:"status"`
	Engine       string      `json:"engine"`
	RawText      string      `json:"raw_text"`
	Blocks       interface{} `json:"blocks,omitempty"`
	Parsed       interface{} `json:"parsed,omitempty"`
	Confidence   float64     `json:"confidence"`
	ErrorMessage *string     `json:"error_message,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
}

type StockMovement struct {
	ID             int       `json:"id"`
	ProductID      int       `json:"product_id"`
	ProductName    string    `json:"product_name,omitempty"`
	SKU            string    `json:"sku,omitempty"`
	MovementType   string    `json:"movement_type"`
	QuantityChange int       `json:"quantity_change"`
	BalanceAfter   int       `json:"balance_after"`
	ReferenceType  *string   `json:"reference_type,omitempty"`
	ReferenceID    *int      `json:"reference_id,omitempty"`
	ActorCashierID *int      `json:"actor_cashier_id,omitempty"`
	Note           *string   `json:"note,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type AuditLog struct {
	ID             int         `json:"id"`
	EntityType     string      `json:"entity_type"`
	EntityID       *int        `json:"entity_id,omitempty"`
	Action         string      `json:"action"`
	ActorCashierID *int        `json:"actor_cashier_id,omitempty"`
	ActorName      *string     `json:"actor_name,omitempty"`
	Details        interface{} `json:"details,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
}

type ReportRequest struct {
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
	CashierID     *int   `json:"cashier_id"`
	PaymentMethod string `json:"payment_method"`
	Status        string `json:"status"`
}

type ReportResponse struct {
	TotalTransactions int                   `json:"total_transactions"`
	TotalSales        float64               `json:"total_sales"`
	TotalTax          float64               `json:"total_tax"`
	TotalDiscount     float64               `json:"total_discount"`
	ByPaymentMethod   []PaymentSummary      `json:"by_payment_method,omitempty"`
	ByCashier         []CashierSalesSummary `json:"by_cashier,omitempty"`
	TopProducts       []ProductSalesSummary `json:"top_products,omitempty"`
	Transactions      []TransactionResponse `json:"transactions"`
}

type PaymentSummary struct {
	PaymentMethod string  `json:"payment_method"`
	Count         int     `json:"count"`
	Total         float64 `json:"total"`
}

type CashierSalesSummary struct {
	CashierID   *int    `json:"cashier_id"`
	CashierName string  `json:"cashier_name"`
	Count       int     `json:"count"`
	Total       float64 `json:"total"`
}

type ProductSalesSummary struct {
	ProductID   int     `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	Total       float64 `json:"total"`
}

type HealthResponse struct {
	Status  string                 `json:"status"`
	Message string                 `json:"message"`
	Modules map[string]interface{} `json:"modules,omitempty"`
}
