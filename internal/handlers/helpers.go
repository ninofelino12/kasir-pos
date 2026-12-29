package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func parseIDQuery(r *http.Request, key string) (int, bool) {
	val := strings.TrimSpace(r.URL.Query().Get(key))
	if val == "" {
		return 0, false
	}
	id, err := strconv.Atoi(val)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func parsePathID(path, prefix, suffix string) (int, bool) {
	trimmed := strings.TrimPrefix(path, prefix)
	if suffix != "" {
		if !strings.HasSuffix(trimmed, suffix) {
			return 0, false
		}
		trimmed = strings.TrimSuffix(trimmed, suffix)
	}
	trimmed = strings.Trim(trimmed, "/")
	if trimmed == "" || strings.Contains(trimmed, "/") {
		return 0, false
	}
	id, err := strconv.Atoi(trimmed)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func recordAuditLog(tx *sql.Tx, entityType string, entityID *int, action string, actorCashierID *int, actorName string, details interface{}) {
	if tx == nil {
		return
	}
	var detailsJSON []byte
	if details != nil {
		detailsJSON, _ = json.Marshal(details)
	} else {
		detailsJSON = []byte("{}")
	}
	_, _ = tx.Exec(
		`INSERT INTO pos_audit_logs (entity_type, entity_id, action, actor_cashier_id, actor_name, details_json)
		 VALUES ($1, $2, $3, $4, $5, $6::jsonb)`,
		entityType, entityID, action, actorCashierID, actorName, string(detailsJSON),
	)
}

func recordStockMovement(tx *sql.Tx, productID int, movementType string, qtyChange int, balanceAfter int, refType string, refID *int, actorCashierID *int, note string) error {
	_, err := tx.Exec(
		`INSERT INTO pos_stock_movements (product_id, movement_type, quantity_change, balance_after, reference_type, reference_id, actor_cashier_id, note)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		productID, movementType, qtyChange, balanceAfter, refType, refID, actorCashierID, note,
	)
	return err
}

func checkIdempotency(tx *sql.Tx, key string, endpoint string) (int, []byte, bool, error) {
	if strings.TrimSpace(key) == "" {
		return 0, nil, false, nil
	}
	var status int
	var body []byte
	err := tx.QueryRow(
		`SELECT response_status, response_body FROM pos_idempotency_keys WHERE idempotency_key = $1 AND endpoint = $2`,
		key, endpoint,
	).Scan(&status, &body)
	if err == sql.ErrNoRows {
		return 0, nil, false, nil
	}
	if err != nil {
		return 0, nil, false, err
	}
	return status, body, true, nil
}

func saveIdempotency(tx *sql.Tx, key string, endpoint string, status int, payload interface{}) error {
	if strings.TrimSpace(key) == "" {
		return nil
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = tx.Exec(
		`INSERT INTO pos_idempotency_keys (idempotency_key, endpoint, response_status, response_body)
		 VALUES ($1, $2, $3, $4::jsonb)
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		key, endpoint, status, string(body),
	)
	return err
}
