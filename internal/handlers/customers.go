package handlers

import (
	"encoding/json"
	"kasir/internal/db"
	"kasir/internal/models"
	"net/http"
)

func HandleCustomers(w http.ResponseWriter, r *http.Request) {
	database, err := db.GetDB()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := database.Query("SELECT id, name, phone, email, points FROM pos_customers ORDER BY name ASC")
		if err != nil {
			http.Error(w, `{"error":"failed to fetch customers"}`, http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var customers []models.Customer
		for rows.Next() {
			var c models.Customer
			if err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.Email, &c.Points); err != nil {
				continue
			}
			customers = append(customers, c)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(customers)

	case http.MethodPost:
		var req models.CustomerRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
			return
		}

		var c models.Customer
		err = database.QueryRow(
			"INSERT INTO pos_customers (name, phone, email) VALUES ($1, $2, $3) RETURNING id, points",
			req.Name, req.Phone, req.Email,
		).Scan(&c.ID, &c.Points)
		if err != nil {
			http.Error(w, `{"error":"failed to create customer"}`, http.StatusInternalServerError)
			return
		}
		c.Name = req.Name
		c.Phone = req.Phone
		c.Email = req.Email

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(c)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
