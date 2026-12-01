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
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		query := `
		SELECT p.id, p.category_id, c.name, p.name, p.sku, p.barcode,
		       p.purchase_price, p.selling_price, p.stock, p.image_url, p.created_at, p.updated_at
		FROM pos_products p
		LEFT JOIN pos_categories c ON p.category_id = c.id
		ORDER BY p.name ASC
		`
		rows, err := database.Query(query)
		if err != nil {
			http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var products []models.Product
		for rows.Next() {
			var p models.Product
			if err := rows.Scan(
				&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.SKU, &p.Barcode,
				&p.PurchasePrice, &p.SellingPrice, &p.Stock, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt,
			); err != nil {
				continue
			}
			products = append(products, p)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(products)

	case http.MethodPost:
		var p models.Product
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
			return
		}

		err = database.QueryRow(
			`INSERT INTO pos_products (category_id, name, sku, barcode, purchase_price, selling_price, stock, image_url)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 RETURNING id, created_at, updated_at`,
			p.CategoryID, p.Name, p.SKU, p.Barcode, p.PurchasePrice, p.SellingPrice, p.Stock, p.ImageURL,
		).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)

		if err != nil {
			http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(p)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func HandleProductByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, `{"error": "id is required"}`, http.StatusBadRequest)
		return
	}

	id := 0
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil || id <= 0 {
		http.Error(w, `{"error": "invalid id"}`, http.StatusBadRequest)
		return
	}

	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error": "database unavailable"}`, http.StatusInternalServerError)
		return
	}

	var p models.Product
	err = database.QueryRow(
		`SELECT p.id, p.category_id, c.name, p.name, p.sku, p.barcode,
		       p.purchase_price, p.selling_price, p.stock, p.image_url, p.created_at, p.updated_at
		FROM pos_products p
		LEFT JOIN pos_categories c ON p.category_id = c.id
		WHERE p.id = $1`,
		id,
	).Scan(&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.SKU, &p.Barcode,
		&p.PurchasePrice, &p.SellingPrice, &p.Stock, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		http.Error(w, `{"error": "product not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func HandleProductUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, `{"error": "id is required"}`, http.StatusBadRequest)
		return
	}

	id := 0
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil || id <= 0 {
		http.Error(w, `{"error": "invalid id"}`, http.StatusBadRequest)
		return
	}

	var p models.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
		return
	}

	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error": "database unavailable"}`, http.StatusInternalServerError)
		return
	}

	res, err := database.Exec(
		`UPDATE pos_products SET category_id = $1, name = $2, sku = $3, barcode = $4,
		       purchase_price = $5, selling_price = $6, stock = $7, image_url = $8
		WHERE id = $9`,
		p.CategoryID, p.Name, p.SKU, p.Barcode, p.PurchasePrice, p.SellingPrice, p.Stock, p.ImageURL, id,
	)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	n, _ := res.RowsAffected()
	if n == 0 {
		http.Error(w, `{"error": "product not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

func HandleProductDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, `{"error": "id is required"}`, http.StatusBadRequest)
		return
	}

	id := 0
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil || id <= 0 {
		http.Error(w, `{"error": "invalid id"}`, http.StatusBadRequest)
		return
	}

	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error": "database unavailable"}`, http.StatusInternalServerError)
		return
	}

	res, err := database.Exec(`DELETE FROM pos_products WHERE id = $1`, id)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	n, _ := res.RowsAffected()
	if n == 0 {
		http.Error(w, `{"error": "product not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}
