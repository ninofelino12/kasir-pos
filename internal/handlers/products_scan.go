package handlers

import (
	"encoding/json"
	"kasir/internal/db"
	"kasir/internal/models"
	"net/http"
	"strconv"
	"strings"
)

func HandleProductByBarcode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	barcode := strings.TrimSpace(r.URL.Query().Get("barcode"))
	if barcode == "" {
		http.Error(w, `{"error":"barcode is required"}`, http.StatusBadRequest)
		return
	}

	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusInternalServerError)
		return
	}

		var p models.Product
	err = database.QueryRow(
		`SELECT p.id, p.category_id, c.name, p.name, p.sku, p.barcode,
		       p.purchase_price, p.selling_price, p.stock, p.image_url, p.created_at, p.updated_at
		 FROM pos_products p
		 LEFT JOIN pos_categories c ON p.category_id = c.id
		 WHERE p.barcode = $1`,
		barcode,
	).Scan(&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.SKU, &p.Barcode,
		&p.PurchasePrice, &p.SellingPrice, &p.Stock, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		http.Error(w, `{"error":"product not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func HandleProductBySKU(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	sku := strings.TrimSpace(r.URL.Query().Get("sku"))
	if sku == "" {
		http.Error(w, `{"error":"sku is required"}`, http.StatusBadRequest)
		return
	}

	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusInternalServerError)
		return
	}

		var p models.Product
	err = database.QueryRow(
		`SELECT p.id, p.category_id, c.name, p.name, p.sku, p.barcode,
		       p.purchase_price, p.selling_price, p.stock, p.image_url, p.created_at, p.updated_at
		 FROM pos_products p
		 LEFT JOIN pos_categories c ON p.category_id = c.id
		 WHERE p.sku = $1`,
		sku,
	).Scan(&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.SKU, &p.Barcode,
		&p.PurchasePrice, &p.SellingPrice, &p.Stock, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		http.Error(w, `{"error":"product not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func HandleProductStock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ProductID int `json:"product_id"`
		Qty       int `json:"qty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.ProductID <= 0 || req.Qty <= 0 {
		http.Error(w, `{"error":"product_id and qty must be positive"}`, http.StatusBadRequest)
		return
	}

	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusInternalServerError)
		return
	}

			var currentStock int
		err = database.QueryRow("SELECT stock FROM pos_products WHERE id = $1 FOR UPDATE", req.ProductID).Scan(&currentStock)
	if err != nil {
		http.Error(w, `{"error":"product not found"}`, http.StatusNotFound)
		return
	}

	if currentStock < req.Qty {
		http.Error(w, `{"error":"insufficient stock"}`, http.StatusConflict)
		return
	}

			_, err = database.Exec("UPDATE pos_products SET stock = stock - $1 WHERE id = $2", req.Qty, req.ProductID)
	if err != nil {
		http.Error(w, `{"error":"failed to reduce stock"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "success",
		"product_id": req.ProductID,
		"qty":        req.Qty,
	})
}

func HandleTopUpStock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ProductID int `json:"product_id"`
		Qty       int `json:"qty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.ProductID <= 0 || req.Qty <= 0 {
		http.Error(w, `{"error":"product_id and qty must be positive"}`, http.StatusBadRequest)
		return
	}

	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusInternalServerError)
		return
	}

	res, err := database.Exec("UPDATE pos_products SET stock = stock + $1 WHERE id = $2", req.Qty, req.ProductID)
	if err != nil {
		http.Error(w, `{"error":"failed to top up stock"}`, http.StatusInternalServerError)
		return
	}

	rows, err := res.RowsAffected()
	if err != nil || rows == 0 {
		http.Error(w, `{"error":"product not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "success",
		"product_id": req.ProductID,
		"qty":        req.Qty,
	})
}

func HandlePing(w http.ResponseWriter, r *http.Request) {
	database, err := db.GetDB()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(models.HealthResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	if err := database.Ping(); err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(models.HealthResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.HealthResponse{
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
		http.Error(w, `{"error":"database unavailable"}`, http.StatusInternalServerError)
		return
	}

		var invoiceNum int64
	err = database.QueryRow(
		"SELECT COALESCE(MAX((SUBSTRING(invoice_number FROM 5)::INTEGER)), 0) + 1 FROM transactions",
	).Scan(&invoiceNum)

	if err != nil {
			http.Error(w, `{"error":"failed to generate invoice"}`, http.StatusInternalServerError)
			return
		}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"invoice_number": "INV-" + strconv.FormatInt(invoiceNum, 10),
	})
}
