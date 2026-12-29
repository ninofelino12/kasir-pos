package handlers

import (
	"encoding/json"
	"kasir/internal/db"
	"kasir/internal/models"
	"net/http"
	"strconv"
	"strings"
)

func HandleReports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req models.ReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	where := ""
	args := []interface{}{}
	idx := 1

	if req.StartDate != "" {
		where += " AND t.created_at >= $" + strconv.Itoa(idx)
		args = append(args, req.StartDate)
		idx++
	}
	if req.EndDate != "" {
		where += " AND t.created_at <= $" + strconv.Itoa(idx)
		args = append(args, req.EndDate+" 23:59:59")
		idx++
	}
	if req.CashierID != nil {
		where += " AND t.cashier_id = $" + strconv.Itoa(idx)
		args = append(args, *req.CashierID)
		idx++
	}
	if strings.TrimSpace(req.PaymentMethod) != "" {
		where += " AND t.payment_method = $" + strconv.Itoa(idx)
		args = append(args, strings.ToLower(strings.TrimSpace(req.PaymentMethod)))
		idx++
	}
	statusFilter := strings.TrimSpace(req.Status)
	if statusFilter == "" {
		statusFilter = "posted"
	}
	if statusFilter != "all" {
		where += " AND t.status = $" + strconv.Itoa(idx)
		args = append(args, statusFilter)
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
		writeError(w, http.StatusInternalServerError, "failed to fetch report")
		return
	}

	// Payment method breakdown
	byPay := []models.PaymentSummary{}
	if payRows, err := database.Query(
		`SELECT t.payment_method, COUNT(*), COALESCE(SUM(t.total_amount), 0)
		 FROM pos_transactions t WHERE 1=1 `+where+` GROUP BY t.payment_method ORDER BY SUM(t.total_amount) DESC`,
		args...,
	); err == nil {
		defer payRows.Close()
		for payRows.Next() {
			var ps models.PaymentSummary
			if err := payRows.Scan(&ps.PaymentMethod, &ps.Count, &ps.Total); err == nil {
				byPay = append(byPay, ps)
			}
		}
	}

	// Cashier breakdown
	byCashier := []models.CashierSalesSummary{}
	if cRows, err := database.Query(
		`SELECT t.cashier_id, COALESCE(c.name, 'Unassigned'), COUNT(*), COALESCE(SUM(t.total_amount), 0)
		 FROM pos_transactions t
		 LEFT JOIN pos_cashiers c ON c.id = t.cashier_id
		 WHERE 1=1 `+where+` GROUP BY t.cashier_id, c.name ORDER BY SUM(t.total_amount) DESC`,
		args...,
	); err == nil {
		defer cRows.Close()
		for cRows.Next() {
			var cs models.CashierSalesSummary
			if err := cRows.Scan(&cs.CashierID, &cs.CashierName, &cs.Count, &cs.Total); err == nil {
				byCashier = append(byCashier, cs)
			}
		}
	}

	// Top products
	topProds := []models.ProductSalesSummary{}
	if pRows, err := database.Query(
		`SELECT COALESCE(ti.product_id, 0), ti.product_name, COALESCE(SUM(ti.quantity), 0), COALESCE(SUM(ti.subtotal), 0)
		 FROM pos_transaction_items ti
		 JOIN pos_transactions t ON t.id = ti.transaction_id
		 WHERE 1=1 `+where+` GROUP BY ti.product_id, ti.product_name ORDER BY SUM(ti.subtotal) DESC LIMIT 20`,
		args...,
	); err == nil {
		defer pRows.Close()
		for pRows.Next() {
			var ps models.ProductSalesSummary
			if err := pRows.Scan(&ps.ProductID, &ps.ProductName, &ps.Quantity, &ps.Total); err == nil {
				topProds = append(topProds, ps)
			}
		}
	}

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
		 WHERE 1=1 `+where+`
		 GROUP BY t.id
		 ORDER BY t.created_at DESC
		 LIMIT 200`,
		args...,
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

	writeJSON(w, http.StatusOK, models.ReportResponse{
		TotalTransactions: totalTransactions,
		TotalSales:        totalSales,
		TotalTax:          totalTax,
		TotalDiscount:     totalDiscount,
		ByPaymentMethod:   byPay,
		ByCashier:         byCashier,
		TopProducts:       topProds,
		Transactions:      transactions,
	})
}

func HandleCashboxReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	rows, err := database.Query(
		`SELECT s.id, s.cashbox_id, cb.name, s.cashier_id, c.name,
		        s.opening_balance, s.expected_closing, s.counted_closing, s.cash_difference,
		        s.status, s.note, s.opened_at, s.closed_at, s.closed_by_cashier_id,
		        s.reviewed_by_cashier_id, s.review_note, s.reviewed_at
		 FROM pos_cashbox_sessions s
		 JOIN pos_cashboxes cb ON cb.id = s.cashbox_id
		 JOIN pos_cashiers c ON c.id = s.cashier_id
		 ORDER BY s.opened_at DESC LIMIT 100`,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch cashbox report")
		return
	}
	defer rows.Close()

	sessions := []models.CashboxSession{}
	for rows.Next() {
		var s models.CashboxSession
		if err := rows.Scan(
			&s.ID, &s.CashboxID, &s.CashboxName, &s.CashierID, &s.CashierName,
			&s.OpeningBalance, &s.ExpectedClosing, &s.CountedClosing, &s.CashDifference,
			&s.Status, &s.Note, &s.OpenedAt, &s.ClosedAt, &s.ClosedByCashierID,
			&s.ReviewedByCashierID, &s.ReviewNote, &s.ReviewedAt,
		); err == nil {
			sessions = append(sessions, s)
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"sessions": sessions,
	})
}

func HandleReceivingReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	rows, err := database.Query(
		`SELECT gr.id, gr.receipt_number, gr.supplier_id, s.name, gr.delivery_note_number,
		        gr.received_date::text, gr.status, gr.created_at, gr.approved_at
		 FROM pos_goods_receipts gr
		 LEFT JOIN pos_suppliers s ON s.id = gr.supplier_id
		 ORDER BY gr.created_at DESC LIMIT 100`,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch receiving report")
		return
	}
	defer rows.Close()

	receipts := []models.GoodsReceipt{}
	for rows.Next() {
		var gr models.GoodsReceipt
		if err := rows.Scan(
			&gr.ID, &gr.ReceiptNumber, &gr.SupplierID, &gr.SupplierName, &gr.DeliveryNoteNumber,
			&gr.ReceivedDate, &gr.Status, &gr.CreatedAt, &gr.ApprovedAt,
		); err == nil {
			receipts = append(receipts, gr)
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"goods_receipts": receipts,
	})
}

func HandleAuditLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}
	rows, err := database.Query(
		`SELECT id, entity_type, entity_id, action, actor_cashier_id, actor_name, details_json, created_at
		 FROM pos_audit_logs ORDER BY created_at DESC, id DESC LIMIT 100`,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch audit logs")
		return
	}
	defer rows.Close()

	logs := []models.AuditLog{}
	for rows.Next() {
		var l models.AuditLog
		var raw []byte
		if err := rows.Scan(&l.ID, &l.EntityType, &l.EntityID, &l.Action, &l.ActorCashierID, &l.ActorName, &raw, &l.CreatedAt); err == nil {
			if len(raw) > 0 {
				_ = json.Unmarshal(raw, &l.Details)
			}
			logs = append(logs, l)
		}
	}
	writeJSON(w, http.StatusOK, logs)
}
