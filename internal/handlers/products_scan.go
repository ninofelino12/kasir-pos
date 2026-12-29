package handlers

import (
	"database/sql"
	"encoding/json"
	"kasir/internal/db"
	"kasir/internal/models"
	"net/http"
	"strconv"
	"strings"
)

func scanProductRow(row *sql.Row) (*models.Product, error) {
	var p models.Product
	err := row.Scan(
		&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.SKU, &p.Barcode,
		&p.PurchasePrice, &p.SellingPrice, &p.Stock, &p.Unit, &p.ReorderLevel, &p.IsActive,
		&p.ImageURL, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

const productSelectCols = `
	SELECT p.id, p.category_id, c.name, p.name, p.sku, p.barcode,
	       p.purchase_price, p.selling_price, p.stock, p.unit, p.reorder_level, p.is_active,
	       p.image_url, p.created_at, p.updated_at
	FROM pos_products p
	LEFT JOIN pos_categories c ON p.category_id = c.id`

func HandleProductByBarcode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	barcode := strings.TrimSpace(r.URL.Query().Get("barcode"))
	if barcode == "" {
		writeError(w, http.StatusBadRequest, "barcode is required")
		return
	}

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	p, err := scanProductRow(database.QueryRow(productSelectCols+` WHERE p.barcode = $1`, barcode))
	if err != nil {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func HandleProductBySKU(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	sku := strings.TrimSpace(r.URL.Query().Get("sku"))
	if sku == "" {
		writeError(w, http.StatusBadRequest, "sku is required")
		return
	}

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	p, err := scanProductRow(database.QueryRow(productSelectCols+` WHERE p.sku = $1`, sku))
	if err != nil {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func HandleProductStock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ProductID int    `json:"product_id"`
		Qty       int    `json:"qty"`
		CashierID *int   `json:"cashier_id"`
		Note      string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ProductID <= 0 || req.Qty <= 0 {
		writeError(w, http.StatusBadRequest, "product_id and qty must be positive")
		return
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

	var currentStock int
	if err := tx.QueryRow(`SELECT stock FROM pos_products WHERE id = $1 FOR UPDATE`, req.ProductID).Scan(&currentStock); err != nil {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	if currentStock < req.Qty {
		writeError(w, http.StatusConflict, "insufficient stock")
		return
	}

	newStock := currentStock - req.Qty
	if _, err := tx.Exec(`UPDATE pos_products SET stock = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`, newStock, req.ProductID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reduce stock")
		return
	}
	if err := recordStockMovement(tx, req.ProductID, "adjustment", -req.Qty, newStock, "manual", nil, req.CashierID, req.Note); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to record stock movement")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit stock update")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":        "success",
		"product_id":    req.ProductID,
		"qty":           req.Qty,
		"balance_after": newStock,
	})
}

func HandleTopUpStock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ProductID int    `json:"product_id"`
		Qty       int    `json:"qty"`
		CashierID *int   `json:"cashier_id"`
		Note      string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ProductID <= 0 || req.Qty <= 0 {
		writeError(w, http.StatusBadRequest, "product_id and qty must be positive")
		return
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

	var newStock int
	err = tx.QueryRow(
		`UPDATE pos_products SET stock = stock + $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2 RETURNING stock`,
		req.Qty, req.ProductID,
	).Scan(&newStock)
	if err != nil {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	if err := recordStockMovement(tx, req.ProductID, "adjustment", req.Qty, newStock, "topup", nil, req.CashierID, req.Note); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to record stock movement")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit topup")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":        "success",
		"product_id":    req.ProductID,
		"qty":           req.Qty,
		"balance_after": newStock,
	})
}

func HandleStockMovements(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	query := `
		SELECT sm.id, sm.product_id, p.name, p.sku, sm.movement_type, sm.quantity_change,
		       sm.balance_after, sm.reference_type, sm.reference_id, sm.actor_cashier_id, sm.note, sm.created_at
		FROM pos_stock_movements sm
		JOIN pos_products p ON p.id = sm.product_id`
	args := []interface{}{}
	if pid, ok := parseIDQuery(r, "product_id"); ok {
		query += ` WHERE sm.product_id = $1`
		args = append(args, pid)
	}
	query += ` ORDER BY sm.created_at DESC, sm.id DESC LIMIT 300`

	rows, err := database.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch stock movements")
		return
	}
	defer rows.Close()

	movements := []models.StockMovement{}
	for rows.Next() {
		var m models.StockMovement
		if err := rows.Scan(
			&m.ID, &m.ProductID, &m.ProductName, &m.SKU, &m.MovementType, &m.QuantityChange,
			&m.BalanceAfter, &m.ReferenceType, &m.ReferenceID, &m.ActorCashierID, &m.Note, &m.CreatedAt,
		); err != nil {
			continue
		}
		movements = append(movements, m)
	}
	writeJSON(w, http.StatusOK, movements)
}

func HandlePing(w http.ResponseWriter, r *http.Request) {
	database, err := db.GetDB()
	if err != nil {
		writeJSON(w, http.StatusOK, models.HealthResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	if err := database.Ping(); err != nil {
		writeJSON(w, http.StatusOK, models.HealthResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, models.HealthResponse{
		Status:  "ok",
		Message: "connected to database",
	})
}

func HandleInvoiceNumber(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	var invoiceNum int64
	err = database.QueryRow(
		`SELECT GREATEST(
			COALESCE((SELECT last_value + CASE WHEN is_called THEN 1 ELSE 0 END FROM pos_invoice_seq), 1),
			COALESCE((SELECT MAX(NULLIF(regexp_replace(invoice_number, '[^0-9]', '', 'g'), '')::BIGINT) FROM pos_transactions), 0) + 1
		)`,
	).Scan(&invoiceNum)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate invoice")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"invoice_number": "INV-" + strconv.FormatInt(invoiceNum, 10),
	})
}
