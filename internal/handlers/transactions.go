package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"kasir/internal/db"
	"kasir/internal/models"
	"math"
	"net/http"
	"strings"
	"time"
)

// CalculateCheckoutTotals computes subtotal, total, and change from line items, discount, tax, and paid amount.
func CalculateCheckoutTotals(lineSubtotals []float64, discount, tax, amountPaid float64) (subtotal, totalAmount, changeAmount float64, err error) {
	if discount < 0 || tax < 0 || amountPaid < 0 {
		return 0, 0, 0, fmt.Errorf("discount, tax, and amount_paid cannot be negative")
	}
	for _, s := range lineSubtotals {
		subtotal += s
	}
	totalAmount = subtotal - discount + tax
	if totalAmount < 0 {
		totalAmount = 0
	}
	changeAmount = amountPaid - totalAmount
	if math.Round(changeAmount*100)/100 < 0 {
		return subtotal, totalAmount, changeAmount, fmt.Errorf("amount paid is less than total")
	}
	if changeAmount < 0 {
		changeAmount = 0
	}
	return subtotal, totalAmount, changeAmount, nil
}

func HandleTransactions(w http.ResponseWriter, r *http.Request) {
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := database.Query(
			`SELECT t.id, t.invoice_number, t.cashier_id, t.cashbox_session_id, t.customer_id,
			        t.subtotal, t.discount, t.tax, t.total_amount, t.amount_paid, t.change_amount,
			        t.payment_method, t.status, t.void_reason, t.created_at,
			        COALESCE(json_agg(json_build_object(
				        'id', ti.id,
				        'product_id', ti.product_id,
				        'product_name', ti.product_name,
				        'quantity', ti.quantity,
				        'price', ti.price,
				        'subtotal', ti.subtotal
			        ) ORDER BY ti.id) FILTER (WHERE ti.id IS NOT NULL), '[]'::json) AS items
			 FROM pos_transactions t
			 LEFT JOIN pos_transaction_items ti ON ti.transaction_id = t.id
			 GROUP BY t.id
			 ORDER BY t.created_at DESC
			 LIMIT 200`,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to fetch transactions")
			return
		}
		defer rows.Close()

		transactions := []models.TransactionResponse{}
		for rows.Next() {
			var tr models.TransactionResponse
			var itemsJSON []byte
			if err := rows.Scan(
				&tr.ID, &tr.InvoiceNo, &tr.CashierID, &tr.CashboxSessionID, &tr.CustomerID,
				&tr.Subtotal, &tr.Discount, &tr.Tax, &tr.TotalAmount, &tr.AmountPaid,
				&tr.ChangeAmount, &tr.PaymentMethod, &tr.Status, &tr.VoidReason,
				&tr.CreatedAt, &itemsJSON,
			); err != nil {
				continue
			}

			if err := json.Unmarshal(itemsJSON, &tr.Items); err != nil {
				tr.Items = nil
			}
			transactions = append(transactions, tr)
		}

		writeJSON(w, http.StatusOK, transactions)

	case http.MethodPost:
		var req models.CheckoutRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if len(req.Items) == 0 {
			writeError(w, http.StatusBadRequest, "items cannot be empty")
			return
		}
		req.PaymentMethod = strings.ToLower(strings.TrimSpace(req.PaymentMethod))
		if req.PaymentMethod == "" {
			req.PaymentMethod = "cash"
		}

		for _, item := range req.Items {
			if item.ProductID <= 0 || item.Quantity <= 0 {
				writeError(w, http.StatusBadRequest, "each item must have positive product_id and quantity")
				return
			}
		}

		tx, err := database.Begin()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to start transaction")
			return
		}
		defer tx.Rollback()

		// Idempotency check
		if status, body, found, err := checkIdempotency(tx, req.IdempotencyKey, "/transactions"); err != nil {
			writeError(w, http.StatusInternalServerError, "idempotency check failed")
			return
		} else if found {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write(body)
			return
		}

		// Validate cashbox session if provided
		if req.CashboxSessionID != nil {
			var sessStatus string
			err := tx.QueryRow(`SELECT status FROM pos_cashbox_sessions WHERE id = $1 FOR UPDATE`, *req.CashboxSessionID).Scan(&sessStatus)
			if err != nil {
				writeError(w, http.StatusBadRequest, "cashbox session not found")
				return
			}
			if sessStatus != "open" {
				writeError(w, http.StatusConflict, "cashbox session is not open")
				return
			}
		}

		type resolvedItem struct {
			productID   int
			productName string
			qty         int
			price       float64
			lineTotal   float64
			newStock    int
		}

		resolved := make([]resolvedItem, 0, len(req.Items))
		lineSubtotals := make([]float64, 0, len(req.Items))

		for _, item := range req.Items {
			var name string
			var sellingPrice float64
			var currentStock int
			var isActive bool

			err := tx.QueryRow(
				`SELECT name, selling_price, stock, is_active FROM pos_products WHERE id = $1 FOR UPDATE`,
				item.ProductID,
			).Scan(&name, &sellingPrice, &currentStock, &isActive)
			if err == sql.ErrNoRows {
				writeError(w, http.StatusNotFound, fmt.Sprintf("product %d not found", item.ProductID))
				return
			} else if err != nil {
				writeError(w, http.StatusInternalServerError, "failed to lock product")
				return
			}

			if !isActive {
				writeError(w, http.StatusBadRequest, fmt.Sprintf("product %s is inactive", name))
				return
			}
			if !req.AllowNegativeStock && currentStock < item.Quantity {
				writeError(w, http.StatusConflict, fmt.Sprintf("insufficient stock for %s (available: %d)", name, currentStock))
				return
			}

			newStock := currentStock - item.Quantity
			if _, err := tx.Exec(`UPDATE pos_products SET stock = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`, newStock, item.ProductID); err != nil {
				writeError(w, http.StatusInternalServerError, "failed to update product stock")
				return
			}

			lt := sellingPrice * float64(item.Quantity)
			lineSubtotals = append(lineSubtotals, lt)
			resolved = append(resolved, resolvedItem{
				productID:   item.ProductID,
				productName: name,
				qty:         item.Quantity,
				price:       sellingPrice,
				lineTotal:   lt,
				newStock:    newStock,
			})
		}

		subtotal, totalAmount, changeAmount, err := CalculateCheckoutTotals(lineSubtotals, req.Discount, req.Tax, req.AmountPaid)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		var seqVal int64
		if err := tx.QueryRow(`SELECT nextval('pos_invoice_seq')`).Scan(&seqVal); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to generate invoice number")
			return
		}
		invoiceNumber := fmt.Sprintf("INV-%d", seqVal)

		var idemPtr *string
		if strings.TrimSpace(req.IdempotencyKey) != "" {
			k := strings.TrimSpace(req.IdempotencyKey)
			idemPtr = &k
		}

		var transactionID int
		err = tx.QueryRow(
			`INSERT INTO pos_transactions (invoice_number, user_id, cashier_id, cashbox_session_id, customer_id,
			                               subtotal, discount, tax, total_amount, payment_method, amount_paid, change_amount, status, idempotency_key)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, 'posted', $13)
			 RETURNING id`,
			invoiceNumber, req.UserID, req.CashierID, req.CashboxSessionID, req.CustomerID,
			subtotal, req.Discount, req.Tax, totalAmount, req.PaymentMethod, req.AmountPaid, changeAmount, idemPtr,
		).Scan(&transactionID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create transaction")
			return
		}

		respItems := make([]models.TransactionItemResponse, 0, len(resolved))
		for _, rItem := range resolved {
			var itemID int
			err = tx.QueryRow(
				`INSERT INTO pos_transaction_items (transaction_id, product_id, product_name, quantity, price, subtotal)
				 VALUES ($1, $2, $3, $4, $5, $6)
				 RETURNING id`,
				transactionID, rItem.productID, rItem.productName, rItem.qty, rItem.price, rItem.lineTotal,
			).Scan(&itemID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "failed to insert transaction item")
				return
			}

			if err := recordStockMovement(tx, rItem.productID, "sale", -rItem.qty, rItem.newStock, "transaction", &transactionID, req.CashierID, "POS Sale "+invoiceNumber); err != nil {
				writeError(w, http.StatusInternalServerError, "failed to record stock movement")
				return
			}

			respItems = append(respItems, models.TransactionItemResponse{
				ID:          itemID,
				ProductID:   rItem.productID,
				ProductName: rItem.productName,
				Quantity:    rItem.qty,
				Price:       rItem.price,
				Subtotal:    rItem.lineTotal,
			})
		}

		// Record cashbox movement for cash sales when linked to an open cashbox session
		if req.CashboxSessionID != nil && req.PaymentMethod == "cash" {
			_, err = tx.Exec(
				`INSERT INTO pos_cashbox_movements (session_id, movement_type, amount, reference_type, reference_id, actor_cashier_id, note)
				 VALUES ($1, 'cash_sale', $2, 'transaction', $3, $4, $5)`,
				*req.CashboxSessionID, totalAmount, transactionID, req.CashierID, "Sale "+invoiceNumber,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "failed to record cashbox movement")
				return
			}
			_, err = tx.Exec(
				`UPDATE pos_cashbox_sessions SET expected_closing = expected_closing + $1 WHERE id = $2`,
				totalAmount, *req.CashboxSessionID,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "failed to update cashbox expected balance")
				return
			}
		}

		recordAuditLog(tx, "transaction", &transactionID, "checkout", req.CashierID, "", map[string]interface{}{
			"invoice_number": invoiceNumber,
			"total_amount":   totalAmount,
			"payment_method": req.PaymentMethod,
		})

		resp := models.TransactionResponse{
			ID:               transactionID,
			InvoiceNo:        invoiceNumber,
			CashierID:        req.CashierID,
			CashboxSessionID: req.CashboxSessionID,
			CustomerID:       req.CustomerID,
			Subtotal:         subtotal,
			Discount:         req.Discount,
			Tax:              req.Tax,
			TotalAmount:      totalAmount,
			AmountPaid:       req.AmountPaid,
			ChangeAmount:     changeAmount,
			PaymentMethod:    req.PaymentMethod,
			Status:           "posted",
			CreatedAt:        time.Now().UTC().Format(time.RFC3339),
			Items:            respItems,
		}

		if err := saveIdempotency(tx, req.IdempotencyKey, "/transactions", http.StatusCreated, resp); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to save idempotency")
			return
		}

		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to commit transaction")
			return
		}

		writeJSON(w, http.StatusCreated, resp)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func HandleTransactionByInvoice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	invoiceNumber := strings.TrimSpace(r.URL.Query().Get("invoice"))
	if invoiceNumber == "" {
		writeError(w, http.StatusBadRequest, "invoice is required")
		return
	}

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	var tr models.TransactionResponse
	var itemsJSON []byte
	err = database.QueryRow(
		`SELECT t.id, t.invoice_number, t.cashier_id, t.cashbox_session_id, t.customer_id,
		        t.subtotal, t.discount, t.tax, t.total_amount, t.amount_paid, t.change_amount,
		        t.payment_method, t.status, t.void_reason, t.created_at,
		        COALESCE(json_agg(json_build_object(
			        'id', ti.id,
			        'product_id', ti.product_id,
			        'product_name', ti.product_name,
			        'quantity', ti.quantity,
			        'price', ti.price,
			        'subtotal', ti.subtotal
		        ) ORDER BY ti.id) FILTER (WHERE ti.id IS NOT NULL), '[]'::json) AS items
		 FROM pos_transactions t
		 LEFT JOIN pos_transaction_items ti ON ti.transaction_id = t.id
		 WHERE t.invoice_number = $1
		 GROUP BY t.id`,
		invoiceNumber,
	).Scan(
		&tr.ID, &tr.InvoiceNo, &tr.CashierID, &tr.CashboxSessionID, &tr.CustomerID,
		&tr.Subtotal, &tr.Discount, &tr.Tax, &tr.TotalAmount, &tr.AmountPaid,
		&tr.ChangeAmount, &tr.PaymentMethod, &tr.Status, &tr.VoidReason,
		&tr.CreatedAt, &itemsJSON,
	)

	if err != nil {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}

	if err := json.Unmarshal(itemsJSON, &tr.Items); err != nil {
		tr.Items = nil
	}

	writeJSON(w, http.StatusOK, tr)
}

func HandleVoidTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	trxID, ok := parseIDQuery(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "valid id is required")
		return
	}

	var req models.VoidTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	targetStatus := strings.ToLower(strings.TrimSpace(req.Status))
	if targetStatus != "refunded" {
		targetStatus = "voided"
	}

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	tx, err := database.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start transaction")
		return
	}
	defer tx.Rollback()

	var invoiceNumber, curStatus, paymentMethod string
	var totalAmount float64
	var sessionID *int
	err = tx.QueryRow(
		`SELECT invoice_number, status, payment_method, total_amount, cashbox_session_id
		 FROM pos_transactions WHERE id = $1 FOR UPDATE`,
		trxID,
	).Scan(&invoiceNumber, &curStatus, &paymentMethod, &totalAmount, &sessionID)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load transaction")
		return
	}

	if curStatus != "posted" {
		writeError(w, http.StatusConflict, "only posted transactions can be voided or refunded")
		return
	}

	// Restore stock for each item
	rows, err := tx.Query(`SELECT product_id, quantity FROM pos_transaction_items WHERE transaction_id = $1`, trxID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch transaction items")
		return
	}
	type itemRestore struct {
		productID int
		qty       int
	}
	var restores []itemRestore
	for rows.Next() {
		var pid *int
		var qty int
		if err := rows.Scan(&pid, &qty); err == nil && pid != nil {
			restores = append(restores, itemRestore{productID: *pid, qty: qty})
		}
	}
	rows.Close()

	moveType := "void"
	if targetStatus == "refunded" {
		moveType = "refund"
	}

	for _, rItem := range restores {
		var newStock int
		err := tx.QueryRow(
			`UPDATE pos_products SET stock = stock + $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2 RETURNING stock`,
			rItem.qty, rItem.productID,
		).Scan(&newStock)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to restore stock")
			return
		}
		if err := recordStockMovement(tx, rItem.productID, moveType, rItem.qty, newStock, "transaction", &trxID, req.CashierID, strings.ToUpper(targetStatus)+" "+invoiceNumber); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to record compensating stock movement")
			return
		}
	}

	if sessionID != nil && paymentMethod == "cash" {
		var sessStatus string
		if err := tx.QueryRow(`SELECT status FROM pos_cashbox_sessions WHERE id = $1 FOR UPDATE`, *sessionID).Scan(&sessStatus); err == nil && sessStatus == "open" {
			_, _ = tx.Exec(
				`INSERT INTO pos_cashbox_movements (session_id, movement_type, amount, reference_type, reference_id, actor_cashier_id, note)
				 VALUES ($1, 'cash_refund', $2, 'transaction', $3, $4, $5)`,
				*sessionID, totalAmount, trxID, req.CashierID, strings.ToUpper(targetStatus)+" "+invoiceNumber,
			)
			_, _ = tx.Exec(`UPDATE pos_cashbox_sessions SET expected_closing = expected_closing - $1 WHERE id = $2`, totalAmount, *sessionID)
		}
	}

	_, err = tx.Exec(
		`UPDATE pos_transactions SET status = $1, voided_at = CURRENT_TIMESTAMP, void_reason = $2 WHERE id = $3`,
		targetStatus, req.Reason, trxID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update transaction status")
		return
	}

	recordAuditLog(tx, "transaction", &trxID, targetStatus, req.CashierID, "", map[string]interface{}{
		"invoice_number": invoiceNumber,
		"reason":         req.Reason,
	})

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit void")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":         targetStatus,
		"transaction_id": trxID,
		"invoice_number": invoiceNumber,
	})
}
