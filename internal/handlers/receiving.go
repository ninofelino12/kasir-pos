package handlers

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"kasir/internal/db"
	"kasir/internal/felino"
	"kasir/internal/models"
	"net/http"
	"strings"
)

func HandleSuppliers(w http.ResponseWriter, r *http.Request) {
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := database.Query(
			`SELECT id, code, name, phone, email, address, is_active, created_at
			 FROM pos_suppliers WHERE is_active = TRUE ORDER BY name ASC`,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to fetch suppliers")
			return
		}
		defer rows.Close()

		list := []models.Supplier{}
		for rows.Next() {
			var s models.Supplier
			if err := rows.Scan(&s.ID, &s.Code, &s.Name, &s.Phone, &s.Email, &s.Address, &s.IsActive, &s.CreatedAt); err != nil {
				continue
			}
			list = append(list, s)
		}
		writeJSON(w, http.StatusOK, list)

	case http.MethodPost:
		var req models.SupplierRequest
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
		var s models.Supplier
		err := database.QueryRow(
			`INSERT INTO pos_suppliers (code, name, phone, email, address)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING id, code, name, phone, email, address, is_active, created_at`,
			req.Code, req.Name, req.Phone, req.Email, req.Address,
		).Scan(&s.ID, &s.Code, &s.Name, &s.Phone, &s.Email, &s.Address, &s.IsActive, &s.CreatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, s)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func HandleGoodsReceipts(w http.ResponseWriter, r *http.Request) {
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	switch r.Method {
	case http.MethodGet:
		statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
		query := `
			SELECT gr.id, gr.receipt_number, gr.supplier_id, s.name, gr.purchase_order_id,
			       gr.delivery_note_number, gr.delivery_date::text, gr.received_date::text,
			       gr.reference, gr.status, gr.notes, gr.created_by_cashier_id,
			       gr.approved_by_cashier_id, gr.approved_at, gr.posted_at, gr.created_at, gr.updated_at
			FROM pos_goods_receipts gr
			LEFT JOIN pos_suppliers s ON s.id = gr.supplier_id`
		args := []interface{}{}
		if statusFilter != "" {
			query += ` WHERE gr.status = $1`
			args = append(args, statusFilter)
		}
		query += ` ORDER BY gr.created_at DESC LIMIT 100`

		rows, err := database.Query(query, args...)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to fetch goods receipts")
			return
		}
		defer rows.Close()

		list := []models.GoodsReceipt{}
		for rows.Next() {
			var gr models.GoodsReceipt
			if err := rows.Scan(
				&gr.ID, &gr.ReceiptNumber, &gr.SupplierID, &gr.SupplierName, &gr.PurchaseOrderID,
				&gr.DeliveryNoteNumber, &gr.DeliveryDate, &gr.ReceivedDate, &gr.Reference,
				&gr.Status, &gr.Notes, &gr.CreatedByCashierID, &gr.ApprovedByCashierID,
				&gr.ApprovedAt, &gr.PostedAt, &gr.CreatedAt, &gr.UpdatedAt,
			); err != nil {
				continue
			}
			list = append(list, gr)
		}
		writeJSON(w, http.StatusOK, list)

	case http.MethodPost:
		var req models.GoodsReceiptRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		tx, err := database.Begin()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to start transaction")
			return
		}
		defer tx.Rollback()

		// Idempotency check
		if status, body, found, err := checkIdempotency(tx, req.IdempotencyKey, "/goods-receipts"); err != nil {
			writeError(w, http.StatusInternalServerError, "idempotency check failed")
			return
		} else if found {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write(body)
			return
		}

		var seqVal int64
		if err := tx.QueryRow(`SELECT nextval('pos_receipt_seq')`).Scan(&seqVal); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to generate receipt number")
			return
		}
		receiptNumber := fmt.Sprintf("GR-%d", seqVal)

		var deliveryDate, receivedDate interface{}
		if strings.TrimSpace(req.DeliveryDate) != "" {
			deliveryDate = req.DeliveryDate
		}
		if strings.TrimSpace(req.ReceivedDate) != "" {
			receivedDate = req.ReceivedDate
		}

		var grID int
		err = tx.QueryRow(
			`INSERT INTO pos_goods_receipts (receipt_number, supplier_id, purchase_order_id, delivery_note_number,
			                                 delivery_date, received_date, reference, status, notes, created_by_cashier_id)
			 VALUES ($1, $2, $3, NULLIF($4, ''), $5, COALESCE($6::date, CURRENT_DATE), NULLIF($7, ''), 'draft', NULLIF($8, ''), $9)
			 RETURNING id`,
			receiptNumber, req.SupplierID, req.PurchaseOrderID, req.DeliveryNoteNumber,
			deliveryDate, receivedDate, req.Reference, req.Notes, req.CreatedByCashierID,
		).Scan(&grID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if err := replaceReceiptItems(tx, grID, req.Items); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		recordAuditLog(tx, "goods_receipt", &grID, "create_draft", req.CreatedByCashierID, "", map[string]interface{}{
			"receipt_number": receiptNumber,
		})

		resp := map[string]interface{}{
			"id":             grID,
			"receipt_number": receiptNumber,
			"status":         "draft",
		}
		if err := saveIdempotency(tx, req.IdempotencyKey, "/goods-receipts", http.StatusCreated, resp); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to save idempotency")
			return
		}

		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to commit goods receipt")
			return
		}
		writeJSON(w, http.StatusCreated, resp)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func HandleGoodsReceiptDetail(w http.ResponseWriter, r *http.Request, receiptID int) {
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	switch r.Method {
	case http.MethodGet:
		var gr models.GoodsReceipt
		err := database.QueryRow(
			`SELECT gr.id, gr.receipt_number, gr.supplier_id, s.name, gr.purchase_order_id,
			        gr.delivery_note_number, gr.delivery_date::text, gr.received_date::text,
			        gr.reference, gr.status, gr.notes, gr.created_by_cashier_id,
			        gr.approved_by_cashier_id, gr.approved_at, gr.posted_at, gr.created_at, gr.updated_at
			 FROM pos_goods_receipts gr
			 LEFT JOIN pos_suppliers s ON s.id = gr.supplier_id
			 WHERE gr.id = $1`,
			receiptID,
		).Scan(
			&gr.ID, &gr.ReceiptNumber, &gr.SupplierID, &gr.SupplierName, &gr.PurchaseOrderID,
			&gr.DeliveryNoteNumber, &gr.DeliveryDate, &gr.ReceivedDate, &gr.Reference,
			&gr.Status, &gr.Notes, &gr.CreatedByCashierID, &gr.ApprovedByCashierID,
			&gr.ApprovedAt, &gr.PostedAt, &gr.CreatedAt, &gr.UpdatedAt,
		)
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "goods receipt not found")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load goods receipt")
			return
		}

		itemRows, err := database.Query(
			`SELECT gri.id, gri.goods_receipt_id, gri.product_id, p.name, gri.description,
			        gri.document_qty, gri.received_qty, gri.damaged_qty, gri.damaged_reason,
			        gri.unit, gri.unit_price, gri.discrepancy_flag, gri.ocr_confidence, gri.matched_by
			 FROM pos_goods_receipt_items gri
			 LEFT JOIN pos_products p ON p.id = gri.product_id
			 WHERE gri.goods_receipt_id = $1 ORDER BY gri.id ASC`,
			receiptID,
		)
		if err == nil {
			defer itemRows.Close()
			for itemRows.Next() {
				var it models.GoodsReceiptItem
				if err := itemRows.Scan(
					&it.ID, &it.GoodsReceiptID, &it.ProductID, &it.ProductName, &it.Description,
					&it.DocumentQty, &it.ReceivedQty, &it.DamagedQty, &it.DamagedReason,
					&it.Unit, &it.UnitPrice, &it.DiscrepancyFlag, &it.OCRConfidence, &it.MatchedBy,
				); err == nil {
					gr.Items = append(gr.Items, it)
				}
			}
		}

		docRows, err := database.Query(
			`SELECT id, goods_receipt_id, file_name, mime_type, file_size, storage_path, storage_url, uploaded_by_cashier_id, created_at
			 FROM pos_delivery_documents WHERE goods_receipt_id = $1 ORDER BY id DESC`,
			receiptID,
		)
		if err == nil {
			defer docRows.Close()
			for docRows.Next() {
				var d models.DeliveryDocument
				if err := docRows.Scan(
					&d.ID, &d.GoodsReceiptID, &d.FileName, &d.MimeType, &d.FileSize,
					&d.StoragePath, &d.StorageURL, &d.UploadedByCashierID, &d.CreatedAt,
				); err == nil {
					gr.Documents = append(gr.Documents, d)
				}
			}
		}

		writeJSON(w, http.StatusOK, gr)

	case http.MethodPut:
		var req models.GoodsReceiptRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		tx, err := database.Begin()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to start transaction")
			return
		}
		defer tx.Rollback()

		var status string
		if err := tx.QueryRow(`SELECT status FROM pos_goods_receipts WHERE id = $1 FOR UPDATE`, receiptID).Scan(&status); err != nil {
			writeError(w, http.StatusNotFound, "goods receipt not found")
			return
		}
		if status == "approved" {
			writeError(w, http.StatusConflict, "approved goods receipt cannot be modified")
			return
		}

		var deliveryDate, receivedDate interface{}
		if strings.TrimSpace(req.DeliveryDate) != "" {
			deliveryDate = req.DeliveryDate
		}
		if strings.TrimSpace(req.ReceivedDate) != "" {
			receivedDate = req.ReceivedDate
		}

		_, err = tx.Exec(
			`UPDATE pos_goods_receipts
			 SET supplier_id = $1, purchase_order_id = $2, delivery_note_number = NULLIF($3, ''),
			     delivery_date = $4, received_date = COALESCE($5::date, received_date),
			     reference = NULLIF($6, ''), notes = NULLIF($7, ''), status = 'pending_review', updated_at = CURRENT_TIMESTAMP
			 WHERE id = $8`,
			req.SupplierID, req.PurchaseOrderID, req.DeliveryNoteNumber,
			deliveryDate, receivedDate, req.Reference, req.Notes, receiptID,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if err := replaceReceiptItems(tx, receiptID, req.Items); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		recordAuditLog(tx, "goods_receipt", &receiptID, "update_review", req.CreatedByCashierID, "", nil)

		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to commit update")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"id": receiptID, "status": "pending_review"})

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func replaceReceiptItems(tx *sql.Tx, receiptID int, items []models.GoodsReceiptItem) error {
	if _, err := tx.Exec(`DELETE FROM pos_goods_receipt_items WHERE goods_receipt_id = $1`, receiptID); err != nil {
		return err
	}
	for _, it := range items {
		if it.ReceivedQty < 0 || it.DocumentQty < 0 || it.DamagedQty < 0 {
			return fmt.Errorf("quantities cannot be negative")
		}
		if it.Unit == "" {
			it.Unit = "PCS"
		}
		if it.MatchedBy == "" {
			it.MatchedBy = "manual"
		}
		var flag *string
		if it.DocumentQty > 0 && it.ReceivedQty != it.DocumentQty {
			f := "under_delivery"
			if it.ReceivedQty > it.DocumentQty {
				f = "over_delivery"
			}
			flag = &f
		}
		_, err := tx.Exec(
			`INSERT INTO pos_goods_receipt_items
			 (goods_receipt_id, product_id, description, document_qty, received_qty, damaged_qty, damaged_reason,
			  unit, unit_price, discrepancy_flag, ocr_confidence, matched_by)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			receiptID, it.ProductID, it.Description, it.DocumentQty, it.ReceivedQty, it.DamagedQty, it.DamagedReason,
			it.Unit, it.UnitPrice, flag, it.OCRConfidence, it.MatchedBy,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func HandleUploadReceiptDocument(w http.ResponseWriter, r *http.Request, receiptID int) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var fileName, mimeType string
	var fileBytes []byte
	var cashierID *int

	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			writeError(w, http.StatusBadRequest, "file too large or invalid multipart")
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			writeError(w, http.StatusBadRequest, "file field is required")
			return
		}
		defer file.Close()
		fileBytes, err = io.ReadAll(io.LimitReader(file, 10<<20))
		if err != nil {
			writeError(w, http.StatusBadRequest, "failed to read file")
			return
		}
		fileName = header.Filename
		mimeType = header.Header.Get("Content-Type")
	} else {
		var req struct {
			FileName      string `json:"file_name"`
			MimeType      string `json:"mime_type"`
			ContentBase64 string `json:"content_base64"`
			CashierID     *int   `json:"cashier_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.ContentBase64 == "" {
			writeError(w, http.StatusBadRequest, "content_base64 is required")
			return
		}
		rawB64 := req.ContentBase64
		if idx := strings.Index(rawB64, ","); idx != -1 && strings.HasPrefix(rawB64, "data:") {
			rawB64 = rawB64[idx+1:]
		}
		decoded, err := base64.StdEncoding.DecodeString(rawB64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid base64 content")
			return
		}
		fileBytes = decoded
		fileName = req.FileName
		mimeType = req.MimeType
		cashierID = req.CashierID
	}

	if fileName == "" {
		fileName = "delivery-note.jpg"
	}
	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	storagePath, err := felino.GetRegistry().Storage().Save(receiptID, fileName, fileBytes)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to store document")
		return
	}

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	var doc models.DeliveryDocument
	err = database.QueryRow(
		`INSERT INTO pos_delivery_documents (goods_receipt_id, file_name, mime_type, file_size, storage_path, uploaded_by_cashier_id)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, goods_receipt_id, file_name, mime_type, file_size, storage_path, storage_url, uploaded_by_cashier_id, created_at`,
		receiptID, fileName, mimeType, int64(len(fileBytes)), storagePath, cashierID,
	).Scan(&doc.ID, &doc.GoodsReceiptID, &doc.FileName, &doc.MimeType, &doc.FileSize, &doc.StoragePath, &doc.StorageURL, &doc.UploadedByCashierID, &doc.CreatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save document metadata")
		return
	}

	writeJSON(w, http.StatusCreated, doc)
}

func HandleDocumentOCR(w http.ResponseWriter, r *http.Request, docID int) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		RawText string `json:"raw_text"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	var filePath, mimeType string
	err = database.QueryRow(`SELECT storage_path, mime_type FROM pos_delivery_documents WHERE id = $1`, docID).Scan(&filePath, &mimeType)
	if err != nil {
		writeError(w, http.StatusNotFound, "document not found")
		return
	}

	ocrOut := felino.GetRegistry().OCR().Extract(filePath, mimeType, req.RawText)
	blocksJSON, _ := json.Marshal(ocrOut.Blocks)

	var ocrID int
	var errMsgPtr *string
	if ocrOut.Error != "" {
		errMsgPtr = &ocrOut.Error
	}
	err = database.QueryRow(
		`INSERT INTO pos_ocr_results (document_id, status, engine, raw_text, blocks_json, confidence, error_message)
		 VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7)
		 RETURNING id`,
		docID, ocrOut.Status, ocrOut.Engine, ocrOut.Text, string(blocksJSON), ocrOut.Confidence, errMsgPtr,
	).Scan(&ocrID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to store OCR result")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"id":          ocrID,
		"document_id": docID,
		"status":      ocrOut.Status,
		"engine":      ocrOut.Engine,
		"raw_text":    ocrOut.Text,
		"blocks":      ocrOut.Blocks,
		"confidence":  ocrOut.Confidence,
		"error":       ocrOut.Error,
	})
}

func HandleGetOCRResult(w http.ResponseWriter, r *http.Request, docID int) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	var res models.OCRResult
	var blocksRaw, parsedRaw []byte
	err = database.QueryRow(
		`SELECT id, document_id, status, engine, COALESCE(raw_text, ''), blocks_json, parsed_json, confidence, error_message, created_at
		 FROM pos_ocr_results WHERE document_id = $1 ORDER BY id DESC LIMIT 1`,
		docID,
	).Scan(&res.ID, &res.DocumentID, &res.Status, &res.Engine, &res.RawText, &blocksRaw, &parsedRaw, &res.Confidence, &res.ErrorMessage, &res.CreatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "OCR result not found")
		return
	}
	if len(blocksRaw) > 0 {
		_ = json.Unmarshal(blocksRaw, &res.Blocks)
	}
	if len(parsedRaw) > 0 {
		_ = json.Unmarshal(parsedRaw, &res.Parsed)
	}
	writeJSON(w, http.StatusOK, res)
}

func HandleParseGoodsReceipt(w http.ResponseWriter, r *http.Request, receiptID int) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		RawText    string `json:"raw_text"`
		DocumentID *int   `json:"document_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	database, err := db.GetDB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database unavailable")
		return
	}

	rawText := strings.TrimSpace(req.RawText)
	if rawText == "" {
		if req.DocumentID != nil {
			_ = database.QueryRow(`SELECT COALESCE(raw_text, '') FROM pos_ocr_results WHERE document_id = $1 ORDER BY id DESC LIMIT 1`, *req.DocumentID).Scan(&rawText)
		} else {
			_ = database.QueryRow(
				`SELECT COALESCE(o.raw_text, '')
				 FROM pos_ocr_results o
				 JOIN pos_delivery_documents d ON d.id = o.document_id
				 WHERE d.goods_receipt_id = $1
				 ORDER BY o.id DESC LIMIT 1`,
				receiptID,
			).Scan(&rawText)
		}
	}

	if rawText == "" {
		writeError(w, http.StatusBadRequest, "raw_text or completed OCR result is required")
		return
	}

	parsed := felino.GetRegistry().Parser().ParseDeliveryNote(rawText)

	// Load candidate products for AI matching
	prodRows, err := database.Query(`SELECT id, name, sku, COALESCE(barcode, '') FROM pos_products WHERE is_active = TRUE`)
	candidates := []felino.ProductCandidate{}
	if err == nil {
		defer prodRows.Close()
		for prodRows.Next() {
			var c felino.ProductCandidate
			if err := prodRows.Scan(&c.ID, &c.Name, &c.SKU, &c.Barcode); err == nil {
				candidates = append(candidates, c)
			}
		}
	}

	aiMod := felino.GetRegistry().AI()
	type matchedItem struct {
		felino.ParsedItem
		Suggestion felino.MatchSuggestion `json:"suggestion"`
	}
	matchedItems := make([]matchedItem, 0, len(parsed.Items))
	for _, it := range parsed.Items {
		sugg := aiMod.SuggestProductMatch(it.Description, candidates)
		matchedItems = append(matchedItems, matchedItem{
			ParsedItem: it,
			Suggestion: sugg,
		})
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"goods_receipt_id": receiptID,
		"document_type":    parsed.DocumentType,
		"document_number":  parsed.DocumentNumber,
		"document_date":    parsed.DocumentDate,
		"supplier":         parsed.Supplier,
		"items":            matchedItems,
	})
}

func HandleApproveGoodsReceipt(w http.ResponseWriter, r *http.Request, receiptID int) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		CashierID      *int   `json:"cashier_id"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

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

	// Idempotency check
	if status, body, found, err := checkIdempotency(tx, req.IdempotencyKey, "/goods-receipts/approve"); err != nil {
		writeError(w, http.StatusInternalServerError, "idempotency check failed")
		return
	} else if found {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}

	var status, receiptNumber string
	err = tx.QueryRow(`SELECT status, receipt_number FROM pos_goods_receipts WHERE id = $1 FOR UPDATE`, receiptID).Scan(&status, &receiptNumber)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "goods receipt not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to lock goods receipt")
		return
	}

	if status == "approved" {
		writeError(w, http.StatusConflict, "goods receipt is already approved and posted")
		return
	}

	rows, err := tx.Query(
		`SELECT product_id, description, received_qty, damaged_qty
		 FROM pos_goods_receipt_items WHERE goods_receipt_id = $1`,
		receiptID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load receipt items")
		return
	}
	type postItem struct {
		productID   *int
		description string
		receivedQty int
		damagedQty  int
	}
	var items []postItem
	for rows.Next() {
		var pi postItem
		if err := rows.Scan(&pi.productID, &pi.description, &pi.receivedQty, &pi.damagedQty); err == nil {
			items = append(items, pi)
		}
	}
	rows.Close()

	if len(items) == 0 {
		writeError(w, http.StatusBadRequest, "cannot approve goods receipt with no items")
		return
	}

	postedCount := 0
	for _, it := range items {
		if it.productID == nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("item '%s' must be mapped to a product before approval", it.description))
			return
		}
		goodQty := it.receivedQty - it.damagedQty
		if goodQty < 0 {
			goodQty = 0
		}
		if goodQty == 0 {
			continue
		}

		var newStock int
		err := tx.QueryRow(
			`UPDATE pos_products SET stock = stock + $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2 RETURNING stock`,
			goodQty, *it.productID,
		).Scan(&newStock)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to update product stock")
			return
		}
		if err := recordStockMovement(tx, *it.productID, "receiving", goodQty, newStock, "goods_receipt", &receiptID, req.CashierID, "Receiving "+receiptNumber); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to record stock movement")
			return
		}
		postedCount++
	}

	_, err = tx.Exec(
		`UPDATE pos_goods_receipts
		 SET status = 'approved', approved_by_cashier_id = $1, approved_at = CURRENT_TIMESTAMP, posted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		 WHERE id = $2`,
		req.CashierID, receiptID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to approve goods receipt")
		return
	}

	recordAuditLog(tx, "goods_receipt", &receiptID, "approve_and_post", req.CashierID, "", map[string]interface{}{
		"receipt_number": receiptNumber,
		"posted_items":   postedCount,
	})

	approveResp := map[string]interface{}{
		"id":             receiptID,
		"receipt_number": receiptNumber,
		"status":         "approved",
		"posted_items":   postedCount,
	}
	if err := saveIdempotency(tx, req.IdempotencyKey, "/goods-receipts/approve", http.StatusOK, approveResp); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save idempotency")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit approval")
		return
	}

	writeJSON(w, http.StatusOK, approveResp)
}
