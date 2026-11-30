package handlers

import (
	"encoding/json"
	"kasir/internal/db"
	"kasir/internal/models"
	"net/http"
)

func HandleReports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req models.ReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusInternalServerError)
		return
	}

	where := ""
	args := []interface{}{}
	idx := 1

	if req.StartDate != "" {
		where += " AND t.created_at >= $" + string(rune('0'+idx))
		args = append(args, req.StartDate)
		idx++
	}
	if req.EndDate != "" {
		where += " AND t.created_at <= $" + string(rune('0'+idx))
		args = append(args, req.EndDate+" 23:59:59")
		idx++
	}

	var totalTransactions int
	var totalSales, totalTax, totalDiscount float64
	err = database.QueryRow(
		`SELECT COUNT(*), COALESCE(SUM(total_amount),0), COALESCE(SUM(tax),0), COALESCE(SUM(discount),0)
		 FROM pos_transactions t
		 WHERE 1=1 `+where,
		args...,
	).Scan(&totalTransactions, &totalSales, &totalTax, &totalDiscount)

	if err != nil {
		http.Error(w, `{"error":"failed to fetch report"}`, http.StatusInternalServerError)
		return
	}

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
		 FROM pos_transactions t
		 LEFT JOIN pos_transaction_items ti ON ti.transaction_id = t.id
		 WHERE 1=1 `+where+`
		 GROUP BY t.id
		 ORDER BY t.created_at DESC
		 LIMIT 200`,
		args...,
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
	json.NewEncoder(w).Encode(models.ReportResponse{
		TotalTransactions: totalTransactions,
		TotalSales:        totalSales,
		TotalTax:          totalTax,
		TotalDiscount:     totalDiscount,
		Transactions:      transactions,
	})
}
