package handlers

import (
	"encoding/json"
	"kasir/internal/db"
	"kasir/internal/models"
	"net/http"
)

func HandleCategories(w http.ResponseWriter, r *http.Request) {
	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := database.Query("SELECT id, name, description, created_at FROM pos_categories ORDER BY name ASC")
		if err != nil {
			http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var categories []models.Category
		for rows.Next() {
			var c models.Category
			if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.CreatedAt); err != nil {
				continue
			}
			categories = append(categories, c)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(categories)

	case http.MethodPost:
		var c models.Category
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
			return
		}

		err = database.QueryRow(
			"INSERT INTO pos_categories (name, description) VALUES ($1, $2) RETURNING id, created_at",
			c.Name, c.Description,
		).Scan(&c.ID, &c.CreatedAt)

		if err != nil {
			http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(c)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
