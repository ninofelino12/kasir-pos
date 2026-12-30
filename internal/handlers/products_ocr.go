package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"kasir/internal/db"
	"kasir/internal/models"
	"net/http"
	"strings"
	"time"
)

type createProductFromReceiptRequest struct {
	models.Product
	GoodsReceiptItemID *int  `json:"goods_receipt_item_id"`
	ItemID             *int  `json:"item_id"`
	GoodsReceiptID     *int  `json:"goods_receipt_id"`
	ReceiptID          *int  `json:"receipt_id"`
	CashierID          *int  `json:"cashier_id"`
	CreateAlias        *bool `json:"create_alias"`
	ForceNew           bool  `json:"force_new"`
}

func itemIDFromRequest(req createProductFromReceiptRequest) *int {
	if req.GoodsReceiptItemID != nil {
		return req.GoodsReceiptItemID
	}
	return req.ItemID
}

func receiptIDFromRequest(req createProductFromReceiptRequest, pathID int) int {
	if pathID > 0 {
		return pathID
	}
	if req.ReceiptID != nil && *req.ReceiptID > 0 {
		return *req.ReceiptID
	}
	if req.GoodsReceiptID != nil && *req.GoodsReceiptID > 0 {
		return *req.GoodsReceiptID
	}
	return 0
}

func createProductFromReceipt(w http.ResponseWriter, r *http.Request, pathReceiptID int) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req createProductFromReceiptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	receiptID := receiptIDFromRequest(req, pathReceiptID)
	if receiptID <= 0 {
		writeError(w, http.StatusBadRequest, "goods_receipt_id/receipt_id is required")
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

	var supplierID *int
	var receiptStatus string
	err = tx.QueryRow(`SELECT supplier_id, status FROM pos_goods_receipts WHERE id = $1 FOR UPDATE`, receiptID).Scan(&supplierID, &receiptStatus)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "goods receipt not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load goods receipt")
		return
	}
	if receiptStatus == "approved" {
		writeError(w, http.StatusConflict, "approved goods receipt cannot be modified")
		return
	}

	itemID := itemIDFromRequest(req)
	var itemDescription, itemUnit string
	var itemUnitPrice float64
	var itemProductID sql.NullInt64
	if itemID != nil && *itemID > 0 {
		err = tx.QueryRow(
			`SELECT product_id, description, unit, unit_price FROM pos_goods_receipt_items WHERE id = $1 AND goods_receipt_id = $2`,
			*itemID, receiptID,
		).Scan(&itemProductID, &itemDescription, &itemUnit, &itemUnitPrice)
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "goods receipt item not found")
			return
		} else 		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load goods receipt item")
			return
		}
		if !req.ForceNew && itemProductID.Valid {
			var p models.Product
			err = tx.QueryRow(productSelectCols+` WHERE p.id = $1`, itemProductID.Int64).Scan(
				&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.SKU, &p.Barcode,
				&p.PurchasePrice, &p.SellingPrice, &p.Stock, &p.Unit, &p.ReorderLevel, &p.IsActive,
				&p.ImageURL, &p.CreatedAt, &p.UpdatedAt,
			)
			if err == nil {
				_ = tx.Commit()
				writeJSON(w, http.StatusOK, map[string]interface{}{
					"product":               p,
					"goods_receipt_id":      receiptID,
					"goods_receipt_item_id": itemID,
					"existing":              true,
				})
				return
			}
		}
	}

	if strings.TrimSpace(req.Name) == "" {
		if strings.TrimSpace(itemDescription) != "" {
			req.Name = itemDescription
		}
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "product name is required")
		return
	}
	if strings.TrimSpace(req.Unit) == "" {
		if strings.TrimSpace(itemUnit) != "" {
			req.Unit = itemUnit
		} else {
			req.Unit = "PCS"
		}
	}
	if req.PurchasePrice == 0 && itemUnitPrice > 0 {
		req.PurchasePrice = itemUnitPrice
	}
	if req.SKU == "" {
		base := strings.ToUpper(strings.TrimSpace(req.Name))
		base = strings.Map(func(r rune) rune {
			if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
				return r
			}
			return '-'
		}, base)
		base = strings.Trim(base, "-")
		if base == "" {
			base = "PRODUCT"
		}
		if len(base) > 30 {
			base = base[:30]
		}
		req.SKU = fmt.Sprintf("%s-GR%d-%d", base, receiptID, time.Now().UnixNano()%100000)
	}
	if req.Barcode == nil {
		req.Barcode = nil
	}

	if req.CategoryID == nil {
		req.CategoryID = nil
	}
	req.IsActive = true

	var productID int
	err = tx.QueryRow(
		`INSERT INTO pos_products (category_id, name, sku, barcode, purchase_price, selling_price, stock, unit, reorder_level, is_active, image_url)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		 RETURNING id`,
		req.CategoryID, req.Name, req.SKU, req.Barcode, req.PurchasePrice, req.SellingPrice, req.Stock, req.Unit, req.ReorderLevel, req.IsActive, req.ImageURL,
	).Scan(&productID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create product: "+err.Error())
		return
	}

	if itemID != nil && *itemID > 0 {
		_, err = tx.Exec(
			`UPDATE pos_goods_receipt_items SET product_id = $1, matched_by = 'ocr_created' WHERE id = $2 AND goods_receipt_id = $3`,
			productID, *itemID, receiptID,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to link product to receipt item")
			return
		}
	}

	createAlias := true
	if req.CreateAlias != nil {
		createAlias = *req.CreateAlias
	}
	if createAlias && supplierID != nil && itemDescription != "" {
		_, _ = tx.Exec(
			`INSERT INTO pos_supplier_product_aliases (supplier_id, product_id, alias_description)
			 VALUES ($1, $2, $3)
			 ON CONFLICT DO NOTHING`,
			*supplierID, productID, itemDescription,
		)
	}

	entityID := productID
	recordAuditLog(tx, "product", &entityID, "create_from_ocr", req.CashierID, "", map[string]interface{}{
		"goods_receipt_id": receiptID,
		"item_id":          itemID,
		"sku":              req.SKU,
	})

	var p models.Product
	err = tx.QueryRow(
		`SELECT p.id, p.category_id, c.name, p.name, p.sku, p.barcode,
		        p.purchase_price, p.selling_price, p.stock, p.unit, p.reorder_level, p.is_active,
		        p.image_url, p.created_at, p.updated_at
		 FROM pos_products p
		 LEFT JOIN pos_categories c ON p.category_id = c.id
		 WHERE p.id = $1`,
		productID,
	).Scan(&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.SKU, &p.Barcode,
		&p.PurchasePrice, &p.SellingPrice, &p.Stock, &p.Unit, &p.ReorderLevel, &p.IsActive,
		&p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load created product")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit product creation")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"product":            p,
		"goods_receipt_id":   receiptID,
		"goods_receipt_item_id": itemID,
	})
}

// HandleCreateProductFromReceipt handles POST /goods-receipts/{id}/products.
func HandleCreateProductFromReceipt(w http.ResponseWriter, r *http.Request, receiptID int) {
	createProductFromReceipt(w, r, receiptID)
}

// HandleCreateProductFromOCR handles POST /products/from-ocr or /products/from-receipt.
func HandleCreateProductFromOCR(w http.ResponseWriter, r *http.Request) {
	createProductFromReceipt(w, r, 0)
}
