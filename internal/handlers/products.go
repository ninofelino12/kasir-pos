package handlers

import (
	"encoding/json"
	"fmt"
	"kasir/internal/db"
	"kasir/internal/models"
	"net/http"
)

func HandleProducts(w http.ResponseWriter, r *http.Request) {
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	switch r.Method {
	case http.MethodGet:
		includeInactive := r.URL.Query().Get("all") == "true"
		query := `
		SELECT p.id, p.category_id, c.name, p.name, p.sku, p.barcode,
		       p.purchase_price, p.selling_price, p.stock, p.unit, p.reorder_level, p.is_active,
		       p.image_url, p.created_at, p.updated_at
		FROM pos_products p
		LEFT JOIN pos_categories c ON p.category_id = c.id`
		if !includeInactive {
			query += ` WHERE p.is_active = TRUE`
		}
		query += ` ORDER BY p.name ASC`

		rows, err := database.Query(query)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		products := []models.Product{}
		for rows.Next() {
			var p models.Product
			if err := rows.Scan(
				&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.SKU, &p.Barcode,
				&p.PurchasePrice, &p.SellingPrice, &p.Stock, &p.Unit, &p.ReorderLevel, &p.IsActive,
				&p.ImageURL, &p.CreatedAt, &p.UpdatedAt,
			); err != nil {
				continue
			}
			products = append(products, p)
		}

		writeJSON(w, http.StatusOK, products)

	case http.MethodPost:
		var p models.Product
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		if p.Name == "" || p.SKU == "" {
			writeError(w, http.StatusBadRequest, "name and sku are required")
			return
		}
		if p.Unit == "" {
			p.Unit = "PCS"
		}
		p.IsActive = true

		err = database.QueryRow(
			`INSERT INTO pos_products (category_id, name, sku, barcode, purchase_price, selling_price, stock, unit, reorder_level, is_active, image_url)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			 RETURNING id, created_at, updated_at`,
			p.CategoryID, p.Name, p.SKU, p.Barcode, p.PurchasePrice, p.SellingPrice, p.Stock, p.Unit, p.ReorderLevel, p.IsActive, p.ImageURL,
		).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		writeJSON(w, http.StatusCreated, p)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func HandleProductByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	id, ok := parseIDQuery(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "valid id is required")
		return
	}

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	var p models.Product
	err = database.QueryRow(
		`SELECT p.id, p.category_id, c.name, p.name, p.sku, p.barcode,
		       p.purchase_price, p.selling_price, p.stock, p.unit, p.reorder_level, p.is_active,
		       p.image_url, p.created_at, p.updated_at
		FROM pos_products p
		LEFT JOIN pos_categories c ON p.category_id = c.id
		WHERE p.id = $1`,
		id,
	).Scan(&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.SKU, &p.Barcode,
		&p.PurchasePrice, &p.SellingPrice, &p.Stock, &p.Unit, &p.ReorderLevel, &p.IsActive,
		&p.ImageURL, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}

	writeJSON(w, http.StatusOK, p)
}

func HandleProductUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	id, ok := parseIDQuery(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "valid id is required")
		return
	}

	var p models.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if p.Unit == "" {
		p.Unit = "PCS"
	}

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	res, err := database.Exec(
		`UPDATE pos_products SET category_id = $1, name = $2, sku = $3, barcode = $4,
		       purchase_price = $5, selling_price = $6, stock = $7, unit = $8, reorder_level = $9,
		       is_active = $10, image_url = $11, updated_at = CURRENT_TIMESTAMP
		WHERE id = $12`,
		p.CategoryID, p.Name, p.SKU, p.Barcode, p.PurchasePrice, p.SellingPrice, p.Stock, p.Unit, p.ReorderLevel, p.IsActive, p.ImageURL, id,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func HandleProductDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	id, ok := parseIDQuery(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "valid id is required")
		return
	}

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	// Prevent hard deletion if referenced by posted transactions or stock movements
	var refCount int
	err = database.QueryRow(
		`SELECT (SELECT COUNT(*) FROM pos_transaction_items WHERE product_id = $1) +
		        (SELECT COUNT(*) FROM pos_stock_movements WHERE product_id = $1)`,
		id,
	).Scan(&refCount)
	if err == nil && refCount > 0 {
		writeError(w, http.StatusConflict, fmt.Sprintf("product is referenced by %d transaction/stock records; deactivate instead of deleting", refCount))
		return
	}

	res, err := database.Exec(`DELETE FROM pos_products WHERE id = $1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
