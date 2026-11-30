package handlers

import (
	"encoding/json"
	"kasir/internal/db"
	"kasir/internal/models"
	"net/http"
	"time"
)

func HandleTransactions(w http.ResponseWriter, r *http.Request) {
	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := database.Query(
			`SELECT t.id, t.invoice_number, t.subtotal, t.discount, t.tax,
			        t.total_amount, t.amount_paid, t.change_amount, t.payment_method,
			        t.created_at,
			        json_agg(json_build_object(
				        'id', ti.id,
				        'product_id', ti.product_id,
				        'product_name', ti.product_name,
				        'quantity', ti.quantity,
				        'price', ti.price,
				        'subtotal', ti.subtotal
			        ) ORDER BY ti.id) AS items
			 FROM transactions t
			 LEFT JOIN transaction_items ti ON ti.transaction_id = t.id
			 GROUP BY t.id
			 ORDER BY t.created_at DESC
			 LIMIT 200`,
		)
		if err != nil {
			http.Error(w, `{"error":"failed to fetch transactions"}`, http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var transactions []models.TransactionResponse
		for rows.Next() {
			var tr models.TransactionResponse
			var itemsJSON []byte
			if err := rows.Scan(&tr.ID, &tr.InvoiceNo, &tr.Subtotal, &tr.Discount, &tr.Tax,
				&tr.TotalAmount, &tr.AmountPaid, &tr.ChangeAmount, &tr.PaymentMethod,
				&tr.CreatedAt, &itemsJSON); err != nil {
				continue
			}

			if err := json.Unmarshal(itemsJSON, &tr.Items); err != nil {
				tr.Items = nil
			}

			transactions = append(transactions, tr)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(transactions)

	case http.MethodPost:
		var req models.CheckoutRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
			return
		}

		if len(req.Items) == 0 {
			http.Error(w, `{"error":"items cannot be empty"}`, http.StatusBadRequest)
			return
		}

		database, err := db.GetDB()
		if err != nil {
			http.Error(w, `{"error":"database unavailable"}`, http.StatusInternalServerError)
			return
		}

		tx, err := database.Begin()
		if err != nil {
			http.Error(w, `{"error":"failed to start transaction"}`, http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		subtotal := 0.0
		for _, item := range req.Items {
			var sellingPrice float64
			err := tx.QueryRow("SELECT selling_price FROM pos_products WHERE id = $1", item.ProductID).Scan(&sellingPrice)
			if err != nil {
				http.Error(w, `{"error":"product not found"}`, http.StatusNotFound)
				return
			}
			subtotal += sellingPrice * float64(item.Quantity)
		}

		totalAmount := subtotal - req.Discount + req.Tax
		changeAmount := req.AmountPaid - totalAmount
		if changeAmount < -0.001 {
			http.Error(w, `{"error":"amount paid is less than total"}`, http.StatusBadRequest)
			return
		}

		var invoiceNumber string
		err = tx.QueryRow(
			"SELECT 'INV-' || COALESCE(MAX((SUBSTRING(invoice_number FROM 5)::INTEGER)), 0) + 1 FROM pos_transactions",
		).Scan(&invoiceNumber)
		if err != nil {
			http.Error(w, `{"error":"failed to generate invoice"}`, http.StatusInternalServerError)
			return
		}

		var userID, customerID interface{}
		userID = req.UserID
		customerID = req.CustomerID

				var transactionID int64
		err = tx.QueryRow(
			`INSERT INTO pos_transactions (invoice_number, user_id, customer_id, subtotal, discount, tax,
			                           total_amount, payment_method, amount_paid, change_amount)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			 RETURNING id`,
			invoiceNumber, userID, customerID, subtotal, req.Discount, req.Tax,
			totalAmount, req.PaymentMethod, req.AmountPaid, changeAmount,
		).Scan(&transactionID)
		if err != nil {
			http.Error(w, `{"error":"failed to create transaction"}`, http.StatusInternalServerError)
			return
		}


		for _, item := range req.Items {
			var sellingPrice float64
			err := tx.QueryRow("SELECT selling_price FROM pos_products WHERE id = $1", item.ProductID).Scan(&sellingPrice)
			if err != nil {
				http.Error(w, `{"error":"product not found"}`, http.StatusNotFound)
				return
			}

			var productName string
			err = tx.QueryRow("SELECT name FROM pos_products WHERE id = $1", item.ProductID).Scan(&productName)
			if err != nil {
				productName = ""
			}

			_, err = tx.Exec(
				`INSERT INTO pos_transaction_items (transaction_id, product_id, product_name, quantity, price, subtotal)
				 VALUES ($1, $2, $3, $4, $5, $6)`,
				transactionID, item.ProductID, productName, item.Quantity, sellingPrice, sellingPrice*float64(item.Quantity),
			)
			if err != nil {
				http.Error(w, `{"error":"failed to insert transaction item"}`, http.StatusInternalServerError)
				return
			}
		}

		if err := tx.Commit(); err != nil {
			http.Error(w, `{"error":"failed to commit transaction"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(models.TransactionResponse{
			ID:           int(transactionID),
			InvoiceNo:    invoiceNumber,
			Subtotal:     subtotal,
			Discount:     req.Discount,
			Tax:          req.Tax,
			TotalAmount:  totalAmount,
			AmountPaid:   req.AmountPaid,
			ChangeAmount: changeAmount,
			PaymentMethod: req.PaymentMethod,
			CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		})

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func HandleTransactionByInvoice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	invoiceNumber := r.URL.Query().Get("invoice")
	if invoiceNumber == "" {
		http.Error(w, `{"error":"invoice is required"}`, http.StatusBadRequest)
		return
	}

	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusInternalServerError)
		return
	}

	var tr models.TransactionResponse
	var itemsJSON []byte
		err = database.QueryRow(
			`SELECT t.id, t.invoice_number, t.subtotal, t.discount, t.tax,
			        t.total_amount, t.amount_paid, t.change_amount, t.payment_method,
			        t.created_at,
			        json_agg(json_build_object(
			        'id', ti.id,
			        'product_id', ti.product_id,
			        'product_name', ti.product_name,
			        'quantity', ti.quantity,
			        'price', ti.price,
			        'subtotal', ti.subtotal
			        ) ORDER BY ti.id) AS items
			 FROM pos_transactions t
			 LEFT JOIN pos_transaction_items ti ON ti.transaction_id = t.id
			 WHERE t.invoice_number = $1
			 GROUP BY t.id`,
		invoiceNumber,
	).Scan(&tr.ID, &tr.InvoiceNo, &tr.Subtotal, &tr.Discount, &tr.Tax,
		&tr.TotalAmount, &tr.AmountPaid, &tr.ChangeAmount, &tr.PaymentMethod,
		&tr.CreatedAt, &itemsJSON)

	if err != nil {
		http.Error(w, `{"error":"transaction not found"}`, http.StatusNotFound)
		return
	}

	if err := json.Unmarshal(itemsJSON, &tr.Items); err != nil {
		tr.Items = nil
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tr)
}
