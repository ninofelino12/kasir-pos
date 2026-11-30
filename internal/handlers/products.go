package handlers

import (
	"encoding/json"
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
