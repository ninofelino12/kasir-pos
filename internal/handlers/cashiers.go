package handlers

import (
	"encoding/json"
	"kasir/internal/db"
	"kasir/internal/models"
	"net/http"
	"strings"
)

func HandleCashiers(w http.ResponseWriter, r *http.Request) {
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	switch r.Method {
	case http.MethodGet:
		includeInactive := r.URL.Query().Get("all") == "true"
		query := `SELECT id, name, avatar_color, role, is_active, created_at, updated_at FROM pos_cashiers`
		if !includeInactive {
			query += ` WHERE is_active = TRUE`
		}
		query += ` ORDER BY id ASC`

		rows, err := database.Query(query)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to fetch cashiers")
			return
		}
		defer rows.Close()

		cashiers := []models.Cashier{}
		for rows.Next() {
			var c models.Cashier
			if err := rows.Scan(&c.ID, &c.Name, &c.AvatarColor, &c.Role, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
				continue
			}
			cashiers = append(cashiers, c)
		}
		writeJSON(w, http.StatusOK, cashiers)

	case http.MethodPost:
		var req models.CashierRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			writeError(w, http.StatusBadRequest, "name is required")
			return
		}
		if req.AvatarColor == "" {
			req.AvatarColor = "#2563eb"
		}
		if req.Role == "" {
			req.Role = "cashier"
		}
		isActive := true
		if req.IsActive != nil {
			isActive = *req.IsActive
		}

		var c models.Cashier
		err := database.QueryRow(
			`INSERT INTO pos_cashiers (name, avatar_color, role, is_active)
			 VALUES ($1, $2, $3, $4)
			 RETURNING id, name, avatar_color, role, is_active, created_at, updated_at`,
			req.Name, req.AvatarColor, req.Role, isActive,
		).Scan(&c.ID, &c.Name, &c.AvatarColor, &c.Role, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create cashier")
			return
		}
		writeJSON(w, http.StatusCreated, c)

	case http.MethodPut:
		id, ok := parseIDQuery(r, "id")
		if !ok {
			writeError(w, http.StatusBadRequest, "valid id is required")
			return
		}
		var req models.CashierRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			writeError(w, http.StatusBadRequest, "name is required")
			return
		}
		if req.AvatarColor == "" {
			req.AvatarColor = "#2563eb"
		}
		if req.Role == "" {
			req.Role = "cashier"
		}
		isActive := true
		if req.IsActive != nil {
			isActive = *req.IsActive
		}

		var c models.Cashier
		err := database.QueryRow(
			`UPDATE pos_cashiers
			 SET name = $1, avatar_color = $2, role = $3, is_active = $4, updated_at = CURRENT_TIMESTAMP
			 WHERE id = $5
			 RETURNING id, name, avatar_color, role, is_active, created_at, updated_at`,
			req.Name, req.AvatarColor, req.Role, isActive, id,
		).Scan(&c.ID, &c.Name, &c.AvatarColor, &c.Role, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			writeError(w, http.StatusNotFound, "cashier not found")
			return
		}
		writeJSON(w, http.StatusOK, c)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
