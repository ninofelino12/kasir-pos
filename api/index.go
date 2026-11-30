package handler

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"strings"

	"kasir/internal/handlers"
)

//go:embed cashier.html
var cashierHTML []byte

func ServeCashierPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	// tampilkan halaman kasir yang tertanam (embedded)
	w.Write(cashierHTML)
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
		handlers.HandlePing(w, r)
	case path == "categories":
		handlers.HandleCategories(w, r)
	case path == "products":
		handlers.HandleProducts(w, r)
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
	case path == "reports":
		handlers.HandleReports(w, r)
	case path == "invoice/number":
		handlers.HandleInvoiceNumber(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "not found",
		})
	}
}
