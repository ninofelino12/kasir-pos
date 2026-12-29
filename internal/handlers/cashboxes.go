package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"kasir/internal/db"
	"kasir/internal/models"
	"net/http"
	"strings"
)

// ComputeExpectedDelta returns the signed delta to expected_closing for a cashbox movement type.
func ComputeExpectedDelta(movementType string, amount float64) (float64, error) {
	if amount < 0 {
		return 0, fmt.Errorf("amount cannot be negative")
	}
	switch movementType {
	case "opening_balance", "cash_in", "cash_sale":
		return amount, nil
	case "cash_refund", "cash_out", "expense":
		return -amount, nil
	case "closing_adjustment":
		return amount, nil
	default:
		return 0, fmt.Errorf("unsupported movement_type: %s", movementType)
	}
}

func HandleCashboxes(w http.ResponseWriter, r *http.Request) {
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := database.Query(
			`SELECT id, code, name, location, single_session, is_active, created_at
			 FROM pos_cashboxes ORDER BY id ASC`,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to fetch cashboxes")
			return
		}
		defer rows.Close()

		list := []models.Cashbox{}
		for rows.Next() {
			var cb models.Cashbox
			if err := rows.Scan(&cb.ID, &cb.Code, &cb.Name, &cb.Location, &cb.SingleSession, &cb.IsActive, &cb.CreatedAt); err != nil {
				continue
			}
			list = append(list, cb)
		}
		writeJSON(w, http.StatusOK, list)

	case http.MethodPost:
		var req struct {
			Code          string `json:"code"`
			Name          string `json:"name"`
			Location      string `json:"location"`
			SingleSession *bool  `json:"single_session"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		req.Code = strings.TrimSpace(req.Code)
		req.Name = strings.TrimSpace(req.Name)
		if req.Code == "" || req.Name == "" {
			writeError(w, http.StatusBadRequest, "code and name are required")
			return
		}
		if req.Location == "" {
			req.Location = "Main Store"
		}
		singleSession := true
		if req.SingleSession != nil {
			singleSession = *req.SingleSession
		}

		var cb models.Cashbox
		err := database.QueryRow(
			`INSERT INTO pos_cashboxes (code, name, location, single_session)
			 VALUES ($1, $2, $3, $4)
			 RETURNING id, code, name, location, single_session, is_active, created_at`,
			req.Code, req.Name, req.Location, singleSession,
		).Scan(&cb.ID, &cb.Code, &cb.Name, &cb.Location, &cb.SingleSession, &cb.IsActive, &cb.CreatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, cb)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func HandleCashboxSessions(w http.ResponseWriter, r *http.Request, cashboxID int) {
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
		 WHERE s.cashbox_id = $1
		 ORDER BY s.opened_at DESC LIMIT 50`,
		cashboxID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch sessions")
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
		); err != nil {
			continue
		}
		sessions = append(sessions, s)
	}
	writeJSON(w, http.StatusOK, sessions)
}

func HandleOpenCashboxSession(w http.ResponseWriter, r *http.Request, cashboxID int) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req models.OpenSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.CashierID <= 0 {
		writeError(w, http.StatusBadRequest, "cashier_id is required")
		return
	}
	if req.OpeningBalance < 0 {
		writeError(w, http.StatusBadRequest, "opening_balance cannot be negative")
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

	var singleSession, isActive bool
	var cbName string
	err = tx.QueryRow(
		`SELECT name, single_session, is_active FROM pos_cashboxes WHERE id = $1 FOR UPDATE`,
		cashboxID,
	).Scan(&cbName, &singleSession, &isActive)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "cashbox not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to lock cashbox")
		return
	}
	if !isActive {
		writeError(w, http.StatusBadRequest, "cashbox is inactive")
		return
	}

	var cashierActive bool
	var cashierName string
	err = tx.QueryRow(`SELECT name, is_active FROM pos_cashiers WHERE id = $1`, req.CashierID).Scan(&cashierName, &cashierActive)
	if err != nil || !cashierActive {
		writeError(w, http.StatusBadRequest, "active cashier not found")
		return
	}

	if singleSession {
		var openCount int
		_ = tx.QueryRow(
			`SELECT COUNT(*) FROM pos_cashbox_sessions WHERE cashbox_id = $1 AND status IN ('open', 'pending_review')`,
			cashboxID,
		).Scan(&openCount)
		if openCount > 0 {
			writeError(w, http.StatusConflict, "cashbox already has an active or pending session")
			return
		}
	}

	var sess models.CashboxSession
	err = tx.QueryRow(
		`INSERT INTO pos_cashbox_sessions (cashbox_id, cashier_id, opening_balance, expected_closing, status, note)
		 VALUES ($1, $2, $3, $3, 'open', $4)
		 RETURNING id, cashbox_id, cashier_id, opening_balance, expected_closing, status, note, opened_at`,
		cashboxID, req.CashierID, req.OpeningBalance, req.Note,
	).Scan(&sess.ID, &sess.CashboxID, &sess.CashierID, &sess.OpeningBalance, &sess.ExpectedClosing, &sess.Status, &sess.Note, &sess.OpenedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to open session")
		return
	}
	sess.CashboxName = cbName
	sess.CashierName = cashierName

	_, err = tx.Exec(
		`INSERT INTO pos_cashbox_movements (session_id, movement_type, amount, reference_type, reference_id, actor_cashier_id, note)
		 VALUES ($1, 'opening_balance', $2, 'cashbox_session', $1, $3, $4)`,
		sess.ID, req.OpeningBalance, req.CashierID, "Opening balance",
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to record opening movement")
		return
	}

	recordAuditLog(tx, "cashbox_session", &sess.ID, "open_session", &req.CashierID, cashierName, map[string]interface{}{
		"cashbox_id":      cashboxID,
		"opening_balance": req.OpeningBalance,
	})

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit session open")
		return
	}

	writeJSON(w, http.StatusCreated, sess)
}

func HandleCashboxMovements(w http.ResponseWriter, r *http.Request, sessionID int) {
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := database.Query(
			`SELECT id, session_id, movement_type, amount, reference_type, reference_id, actor_cashier_id, approved_by_cashier_id, note, created_at
			 FROM pos_cashbox_movements
			 WHERE session_id = $1
			 ORDER BY created_at ASC, id ASC`,
			sessionID,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to fetch movements")
			return
		}
		defer rows.Close()

		list := []models.CashboxMovement{}
		for rows.Next() {
			var m models.CashboxMovement
			if err := rows.Scan(
				&m.ID, &m.SessionID, &m.MovementType, &m.Amount, &m.ReferenceType,
				&m.ReferenceID, &m.ActorCashierID, &m.ApprovedByCashierID, &m.Note, &m.CreatedAt,
			); err != nil {
				continue
			}
			list = append(list, m)
		}
		writeJSON(w, http.StatusOK, list)

	case http.MethodPost:
		var req models.CashboxMovementRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		req.MovementType = strings.ToLower(strings.TrimSpace(req.MovementType))
		delta, err := ComputeExpectedDelta(req.MovementType, req.Amount)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if req.MovementType == "opening_balance" || req.MovementType == "cash_sale" {
			writeError(w, http.StatusBadRequest, "use open session or checkout for "+req.MovementType)
			return
		}

		tx, err := database.Begin()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to start transaction")
			return
		}
		defer tx.Rollback()

		var status string
		err = tx.QueryRow(`SELECT status FROM pos_cashbox_sessions WHERE id = $1 FOR UPDATE`, sessionID).Scan(&status)
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "session not found")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to lock session")
			return
		}
		if status == "closed" {
			writeError(w, http.StatusConflict, "closed session is immutable")
			return
		}

		var mv models.CashboxMovement
		err = tx.QueryRow(
			`INSERT INTO pos_cashbox_movements (session_id, movement_type, amount, reference_type, reference_id, actor_cashier_id, approved_by_cashier_id, note)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 RETURNING id, session_id, movement_type, amount, reference_type, reference_id, actor_cashier_id, approved_by_cashier_id, note, created_at`,
			sessionID, req.MovementType, req.Amount, req.ReferenceType, req.ReferenceID, req.ActorCashierID, req.ApprovedByCashierID, req.Note,
		).Scan(&mv.ID, &mv.SessionID, &mv.MovementType, &mv.Amount, &mv.ReferenceType, &mv.ReferenceID, &mv.ActorCashierID, &mv.ApprovedByCashierID, &mv.Note, &mv.CreatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to insert movement")
			return
		}

		_, err = tx.Exec(
			`UPDATE pos_cashbox_sessions SET expected_closing = expected_closing + $1 WHERE id = $2`,
			delta, sessionID,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to update expected closing")
			return
		}

		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to commit movement")
			return
		}
		writeJSON(w, http.StatusCreated, mv)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func HandleCloseCashboxSession(w http.ResponseWriter, r *http.Request, sessionID int) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req models.CloseSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.CashierID <= 0 || req.CountedClosing < 0 {
		writeError(w, http.StatusBadRequest, "valid cashier_id and non-negative counted_closing are required")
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

	var ownerID int
	var status string
	var expectedClosing float64
	err = tx.QueryRow(
		`SELECT cashier_id, status, expected_closing FROM pos_cashbox_sessions WHERE id = $1 FOR UPDATE`,
		sessionID,
	).Scan(&ownerID, &status, &expectedClosing)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "session not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to lock session")
		return
	}
	if status != "open" {
		writeError(w, http.StatusConflict, "only open sessions can be closed")
		return
	}

	if ownerID != req.CashierID {
		var role string
		_ = tx.QueryRow(`SELECT role FROM pos_cashiers WHERE id = $1`, req.CashierID).Scan(&role)
		if role != "supervisor" && role != "admin" {
			writeError(w, http.StatusForbidden, "cannot close another cashier's session without supervisor role")
			return
		}
	}

	diff := req.CountedClosing - expectedClosing
	_, err = tx.Exec(
		`UPDATE pos_cashbox_sessions
		 SET counted_closing = $1, cash_difference = $2, status = 'pending_review',
		     closed_at = CURRENT_TIMESTAMP, closed_by_cashier_id = $3, note = COALESCE(NULLIF($4, ''), note)
		 WHERE id = $5`,
		req.CountedClosing, diff, req.CashierID, req.Note, sessionID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to close session")
		return
	}

	recordAuditLog(tx, "cashbox_session", &sessionID, "submit_close", &req.CashierID, "", map[string]interface{}{
		"expected_closing": expectedClosing,
		"counted_closing":  req.CountedClosing,
		"cash_difference":  diff,
	})

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit close")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"session_id":       sessionID,
		"status":           "pending_review",
		"expected_closing": expectedClosing,
		"counted_closing":  req.CountedClosing,
		"cash_difference":  diff,
	})
}

func HandleApproveCloseCashboxSession(w http.ResponseWriter, r *http.Request, sessionID int) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req models.ApproveCloseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.SupervisorCashierID <= 0 {
		writeError(w, http.StatusBadRequest, "supervisor_cashier_id is required")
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

	var status string
	var expectedClosing float64
	var countedClosing *float64
	err = tx.QueryRow(
		`SELECT status, expected_closing, counted_closing FROM pos_cashbox_sessions WHERE id = $1 FOR UPDATE`,
		sessionID,
	).Scan(&status, &expectedClosing, &countedClosing)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "session not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to lock session")
		return
	}
	if status == "closed" {
		writeError(w, http.StatusConflict, "session is already closed and immutable")
		return
	}

	if req.AdjustmentAmount != 0 {
		_, err = tx.Exec(
			`INSERT INTO pos_cashbox_movements (session_id, movement_type, amount, reference_type, reference_id, actor_cashier_id, approved_by_cashier_id, note)
			 VALUES ($1, 'closing_adjustment', $2, 'cashbox_session', $1, $3, $3, $4)`,
			sessionID, req.AdjustmentAmount, req.SupervisorCashierID, req.ReviewNote,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to record closing adjustment")
			return
		}
		expectedClosing += req.AdjustmentAmount
	}

	var diff float64
	if countedClosing != nil {
		diff = *countedClosing - expectedClosing
	}

	_, err = tx.Exec(
		`UPDATE pos_cashbox_sessions
		 SET expected_closing = $1, cash_difference = $2, status = 'closed',
		     reviewed_by_cashier_id = $3, review_note = $4, reviewed_at = CURRENT_TIMESTAMP,
		     closed_at = COALESCE(closed_at, CURRENT_TIMESTAMP)
		 WHERE id = $5`,
		expectedClosing, diff, req.SupervisorCashierID, req.ReviewNote, sessionID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to approve close")
		return
	}

	recordAuditLog(tx, "cashbox_session", &sessionID, "approve_close", &req.SupervisorCashierID, "", map[string]interface{}{
		"expected_closing":  expectedClosing,
		"adjustment_amount": req.AdjustmentAmount,
		"cash_difference":   diff,
	})

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit approval")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"session_id":       sessionID,
		"status":           "closed",
		"expected_closing": expectedClosing,
		"cash_difference":  diff,
	})
}
