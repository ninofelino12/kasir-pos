package handler

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"strings"

	"kasir/internal/felino"
	"kasir/internal/handlers"
)

//go:embed cashier.html
var cashierHTML []byte

var apiEndpoints = []map[string]string{
	{"endpoint": "/", "method": "GET", "description": "Halaman aplikasi FELINO POS"},
	{"endpoint": "/health", "method": "GET", "description": "Cek status server, database, dan modul FELINO"},
	{"endpoint": "/cashiers", "method": "GET|POST|PUT", "description": "Profil kasir untuk pemilihan di startup"},
	{"endpoint": "/categories", "method": "GET|POST", "description": "Daftar dan tambah kategori produk"},
	{"endpoint": "/products", "method": "GET|POST", "description": "Daftar dan tambah produk"},
	{"endpoint": "/products/detail", "method": "GET", "description": "Detail produk by id"},
	{"endpoint": "/products/update", "method": "PUT|POST", "description": "Update produk by id"},
	{"endpoint": "/products/delete", "method": "DELETE", "description": "Hapus produk by id (dicegah jika sudah direferensikan)"},
	{"endpoint": "/products/barcode", "method": "GET", "description": "Cari produk berdasarkan barcode"},
	{"endpoint": "/products/sku", "method": "GET", "description": "Cari produk berdasarkan SKU"},
	{"endpoint": "/products/stock", "method": "POST", "description": "Kurangi stok produk dengan movement ledger"},
	{"endpoint": "/products/topup", "method": "POST", "description": "Top up stok produk dengan movement ledger"},
	{"endpoint": "/customers", "method": "GET|POST", "description": "Daftar dan tambah pelanggan"},
	{"endpoint": "/transactions", "method": "GET|POST", "description": "Daftar transaksi dan checkout atomik"},
	{"endpoint": "/transactions/invoice", "method": "GET", "description": "Cari transaksi berdasarkan nomor invoice"},
	{"endpoint": "/transactions/void", "method": "POST", "description": "Void atau refund transaksi"},
	{"endpoint": "/cashboxes", "method": "GET|POST", "description": "Master laci kas"},
	{"endpoint": "/cashboxes/{id}/sessions", "method": "GET", "description": "Daftar sesi laci kas"},
	{"endpoint": "/cashboxes/{id}/sessions/open", "method": "POST", "description": "Buka sesi laci kas"},
	{"endpoint": "/cashbox-sessions/{id}/movements", "method": "GET|POST", "description": "Mutasi kas dalam sesi"},
	{"endpoint": "/cashbox-sessions/{id}/close", "method": "POST", "description": "Submit hitung tutup kas"},
	{"endpoint": "/cashbox-sessions/{id}/approve-close", "method": "POST", "description": "Approval tutup sesi kas oleh supervisor"},
	{"endpoint": "/suppliers", "method": "GET|POST", "description": "Master supplier"},
	{"endpoint": "/goods-receipts", "method": "GET|POST", "description": "Daftar dan buat draft penerimaan barang"},
	{"endpoint": "/goods-receipts/{id}", "method": "GET|PUT", "description": "Detail dan update draft/review penerimaan barang"},
	{"endpoint": "/goods-receipts/{id}/documents", "method": "POST", "description": "Upload foto surat jalan"},
	{"endpoint": "/documents/{id}/ocr", "method": "POST", "description": "Proses OCR dokumen surat jalan"},
	{"endpoint": "/documents/{id}/ocr-result", "method": "GET", "description": "Ambil hasil OCR dokumen"},
	{"endpoint": "/goods-receipts/{id}/parse", "method": "POST", "description": "Parse teks OCR dan saran pencocokan produk AI"},
	{"endpoint": "/goods-receipts/{id}/approve", "method": "POST", "description": "Approve dan posting penerimaan barang ke stok"},
	{"endpoint": "/inventory/movements", "method": "GET", "description": "Buku besar mutasi stok"},
	{"endpoint": "/reports", "method": "POST", "description": "Laporan penjualan"},
	{"endpoint": "/reports/cashbox", "method": "GET", "description": "Laporan rekonsiliasi cashbox"},
	{"endpoint": "/reports/receiving", "method": "GET", "description": "Laporan penerimaan barang"},
	{"endpoint": "/audit-logs", "method": "GET", "description": "Log audit aksi sensitif"},
	{"endpoint": "/invoice/number", "method": "GET", "description": "Generate nomor invoice"},
	{"endpoint": "/api", "method": "GET", "description": "Daftar semua endpoint API"},
}

func ServeCashierPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	_, _ = w.Write(cashierHTML)
}

func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	path := strings.Trim(r.URL.Path, "/")
	switch {
	case path == "":
		ServeCashierPage(w, r)
	case path == "health":
		// Include FELINO module health status
		_ = felino.GetRegistry()
		handlers.HandlePing(w, r)
	case path == "modules":
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"modules": felino.GetRegistry().HealthMap(),
		})
	case path == "cashiers":
		handlers.HandleCashiers(w, r)
	case path == "categories":
		handlers.HandleCategories(w, r)
	case path == "products":
		handlers.HandleProducts(w, r)
	case path == "products/from-ocr" || path == "products/from-receipt" || path == "products/from-delivery-note":
		handlers.HandleCreateProductFromOCR(w, r)
	case path == "products/detail":
		handlers.HandleProductByID(w, r)
	case path == "products/update":
		handlers.HandleProductUpdate(w, r)
	case path == "products/delete":
		handlers.HandleProductDelete(w, r)
	case path == "products/barcode":
		handlers.HandleProductByBarcode(w, r)
	case path == "products/sku":
		handlers.HandleProductBySKU(w, r)
	case path == "products/stock":
		handlers.HandleProductStock(w, r)
	case path == "products/topup":
		handlers.HandleTopUpStock(w, r)
	case path == "customers":
		handlers.HandleCustomers(w, r)
	case path == "transactions":
		handlers.HandleTransactions(w, r)
	case path == "transactions/invoice":
		handlers.HandleTransactionByInvoice(w, r)
	case path == "transactions/void":
		handlers.HandleVoidTransaction(w, r)
	case path == "cashboxes":
		handlers.HandleCashboxes(w, r)
	case strings.HasPrefix(path, "cashboxes/") && strings.HasSuffix(path, "/sessions/open"):
		if id, ok := parseSegmentID(path, "cashboxes/", "/sessions/open"); ok {
			handlers.HandleOpenCashboxSession(w, r, id)
		} else {
			notFound(w)
		}
	case strings.HasPrefix(path, "cashboxes/") && strings.HasSuffix(path, "/sessions"):
		if id, ok := parseSegmentID(path, "cashboxes/", "/sessions"); ok {
			handlers.HandleCashboxSessions(w, r, id)
		} else {
			notFound(w)
		}
	case strings.HasPrefix(path, "cashbox-sessions/") && strings.HasSuffix(path, "/movements"):
		if id, ok := parseSegmentID(path, "cashbox-sessions/", "/movements"); ok {
			handlers.HandleCashboxMovements(w, r, id)
		} else {
			notFound(w)
		}
	case strings.HasPrefix(path, "cashbox-sessions/") && strings.HasSuffix(path, "/close"):
		if id, ok := parseSegmentID(path, "cashbox-sessions/", "/close"); ok {
			handlers.HandleCloseCashboxSession(w, r, id)
		} else {
			notFound(w)
		}
	case strings.HasPrefix(path, "cashbox-sessions/") && strings.HasSuffix(path, "/approve-close"):
		if id, ok := parseSegmentID(path, "cashbox-sessions/", "/approve-close"); ok {
			handlers.HandleApproveCloseCashboxSession(w, r, id)
		} else {
			notFound(w)
		}
	case path == "suppliers":
		handlers.HandleSuppliers(w, r)
	case path == "goods-receipts":
		handlers.HandleGoodsReceipts(w, r)
	case strings.HasPrefix(path, "goods-receipts/") && strings.HasSuffix(path, "/documents"):
		if id, ok := parseSegmentID(path, "goods-receipts/", "/documents"); ok {
			handlers.HandleUploadReceiptDocument(w, r, id)
		} else {
			notFound(w)
		}
	case strings.HasPrefix(path, "goods-receipts/") && strings.HasSuffix(path, "/products"):
		if id, ok := parseSegmentID(path, "goods-receipts/", "/products"); ok {
			handlers.HandleCreateProductFromReceipt(w, r, id)
		} else {
			notFound(w)
		}
	case strings.HasPrefix(path, "goods-receipts/") && strings.HasSuffix(path, "/create-product"):
		if id, ok := parseSegmentID(path, "goods-receipts/", "/create-product"); ok {
			handlers.HandleCreateProductFromReceipt(w, r, id)
		} else {
			notFound(w)
		}
	case strings.HasPrefix(path, "goods-receipts/") && strings.HasSuffix(path, "/parse"):
		if id, ok := parseSegmentID(path, "goods-receipts/", "/parse"); ok {
			handlers.HandleParseGoodsReceipt(w, r, id)
		} else {
			notFound(w)
		}
	case strings.HasPrefix(path, "goods-receipts/") && strings.HasSuffix(path, "/approve"):
		if id, ok := parseSegmentID(path, "goods-receipts/", "/approve"); ok {
			handlers.HandleApproveGoodsReceipt(w, r, id)
		} else {
			notFound(w)
		}
	case strings.HasPrefix(path, "goods-receipts/"):
		if id, ok := parseSegmentID(path, "goods-receipts/", ""); ok {
			handlers.HandleGoodsReceiptDetail(w, r, id)
		} else {
			notFound(w)
		}
	case strings.HasPrefix(path, "documents/") && strings.HasSuffix(path, "/ocr"):
		if id, ok := parseSegmentID(path, "documents/", "/ocr"); ok {
			handlers.HandleDocumentOCR(w, r, id)
		} else {
			notFound(w)
		}
	case strings.HasPrefix(path, "documents/") && strings.HasSuffix(path, "/ocr-result"):
		if id, ok := parseSegmentID(path, "documents/", "/ocr-result"); ok {
			handlers.HandleGetOCRResult(w, r, id)
		} else {
			notFound(w)
		}
	case path == "inventory/movements":
		handlers.HandleStockMovements(w, r)
	case path == "reports":
		handlers.HandleReports(w, r)
	case path == "reports/cashbox":
		handlers.HandleCashboxReport(w, r)
	case path == "reports/receiving":
		handlers.HandleReceivingReport(w, r)
	case path == "audit-logs":
		handlers.HandleAuditLogs(w, r)
	case path == "invoice/number":
		handlers.HandleInvoiceNumber(w, r)
	case path == "api":
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"endpoints": apiEndpoints,
		})
	default:
		notFound(w)
	}
}

func parseSegmentID(path, prefix, suffix string) (int, bool) {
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
	var id int
	for _, ch := range trimmed {
		if ch < '0' || ch > '9' {
			return 0, false
		}
		id = id*10 + int(ch-'0')
	}
	return id, id > 0
}

func notFound(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": "not found",
	})
}
