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

var apiEndpoints = []map[string]string{
	{"endpoint": "/", "method": "GET", "description": "Halaman kasir (cashier page)"},
	{"endpoint": "/health", "method": "GET", "description": "Cek status server"},
	{"endpoint": "/categories", "method": "GET", "description": "Daftar kategori produk"},
	{"endpoint": "/products", "method": "GET", "description": "Daftar produk"},
	{"endpoint": "/products/barcode", "method": "GET", "description": "Cari produk berdasarkan barcode"},
	{"endpoint": "/products/sku", "method": "GET", "description": "Cari produk berdasarkan SKU"},
	{"endpoint": "/products/stock", "method": "POST", "description": "Cek stok / kurangi stok produk"},
	{"endpoint": "/products/topup", "method": "POST", "description": "Top up stok produk"},
	{"endpoint": "/customers", "method": "GET", "description": "Daftar pelanggan"},
	{"endpoint": "/transactions", "method": "GET", "description": "Daftar transaksi"},
	{"endpoint": "/transactions/invoice", "method": "GET", "description": "Cari transaksi berdasarkan nomor invoice"},
	{"endpoint": "/reports", "method": "POST", "description": "Laporan penjualan"},
	{"endpoint": "/invoice/number", "method": "GET", "description": "Generate nomor invoice"},
	{"endpoint": "/api", "method": "GET", "description": "Daftar semua endpoint API"},
	{"endpoint": "/erd", "method": "GET", "description": "Diagram ERD untuk aplikasi lain"},
}

var erdDiagram = map[string]interface{}{
	"title": "Diagram ER Kasir",
	"tables": []map[string]interface{}{
		{
			"name": "pos_categories",
			"description": "Kategori produk",
			"columns": []map[string]interface{}{
				{"name": "id", "type": "BIGINT", "primary_key": true, "nullable": false, "description": "ID kategori"},
				{"name": "name", "type": "VARCHAR(255)", "primary_key": false, "nullable": false, "description": "Nama kategori"},
				{"name": "description", "type": "TEXT", "primary_key": false, "nullable": true, "description": "Deskripsi kategori"},
				{"name": "created_at", "type": "TIMESTAMP", "primary_key": false, "nullable": false, "description": "Tanggal dibuat"},
			},
			"relations": []map[string]interface{}{
				{"type": "one_to_many", "to_table": "pos_products", "to_column": "category_id", "on_delete": "SET NULL"},
			},
		},
		{
			"name": "pos_products",
			"description": "Produk",
			"columns": []map[string]interface{}{
				{"name": "id", "type": "BIGINT", "primary_key": true, "nullable": false, "description": "ID produk"},
				{"name": "category_id", "type": "BIGINT", "primary_key": false, "nullable": true, "description": "ID kategori"},
				{"name": "name", "type": "VARCHAR(255)", "primary_key": false, "nullable": false, "description": "Nama produk"},
				{"name": "sku", "type": "VARCHAR(100)", "primary_key": false, "nullable": false, "description": "Kode SKU"},
				{"name": "barcode", "type": "VARCHAR(100)", "primary_key": false, "nullable": true, "description": "Kode barcode"},
				{"name": "purchase_price", "type": "NUMERIC", "primary_key": false, "nullable": false, "description": "Harga pembelian"},
				{"name": "selling_price", "type": "NUMERIC", "primary_key": false, "nullable": false, "description": "Harga jual"},
				{"name": "stock", "type": "INTEGER", "primary_key": false, "nullable": false, "description": "Stok tersedia"},
				{"name": "image_url", "type": "TEXT", "primary_key": false, "nullable": true, "description": "URL gambar produk"},
				{"name": "created_at", "type": "TIMESTAMP", "primary_key": false, "nullable": false, "description": "Tanggal dibuat"},
				{"name": "updated_at", "type": "TIMESTAMP", "primary_key": false, "nullable": false, "description": "Tanggal diperbarui"},
			},
			"relations": []map[string]interface{}{
				{"type": "many_to_one", "to_table": "pos_categories", "to_column": "id"},
				{"type": "one_to_many", "to_table": "pos_transaction_items", "to_column": "product_id", "on_delete": "CASCADE"},
			},
		},
		{
			"name": "pos_customers",
			"description": "Pelanggan",
			"columns": []map[string]interface{}{
				{"name": "id", "type": "BIGINT", "primary_key": true, "nullable": false, "description": "ID pelanggan"},
				{"name": "name", "type": "VARCHAR(255)", "primary_key": false, "nullable": false, "description": "Nama pelanggan"},
				{"name": "phone", "type": "VARCHAR(50)", "primary_key": false, "nullable": true, "description": "Nomor telepon"},
				{"name": "email", "type": "VARCHAR(255)", "primary_key": false, "nullable": true, "description": "Alamat email"},
				{"name": "points", "type": "INTEGER", "primary_key": false, "nullable": false, "description": "Poin loyalitas"},
			},
			"relations": []map[string]interface{}{
				{"type": "one_to_many", "to_table": "pos_transactions", "to_column": "customer_id", "on_delete": "SET NULL"},
			},
		},
		{
			"name": "pos_transactions",
			"description": "Transaksi penjualan",
			"columns": []map[string]interface{}{
				{"name": "id", "type": "BIGINT", "primary_key": true, "nullable": false, "description": "ID transaksi"},
				{"name": "invoice_number", "type": "VARCHAR(50)", "primary_key": false, "nullable": false, "description": "Nomor invoice"},
				{"name": "user_id", "type": "BIGINT", "primary_key": false, "nullable": true, "description": "ID kasir/user"},
				{"name": "customer_id", "type": "BIGINT", "primary_key": false, "nullable": true, "description": "ID pelanggan"},
				{"name": "subtotal", "type": "NUMERIC", "primary_key": false, "nullable": false, "description": "Subtotal sebelum diskon dan pajak"},
				{"name": "discount", "type": "NUMERIC", "primary_key": false, "nullable": false, "description": "Diskon"},
				{"name": "tax", "type": "NUMERIC", "primary_key": false, "nullable": false, "description": "Pajak"},
				{"name": "total_amount", "type": "NUMERIC", "primary_key": false, "nullable": false, "description": "Total yang harus dibayar"},
				{"name": "amount_paid", "type": "NUMERIC", "primary_key": false, "nullable": false, "description": "Jumlah uang yang dibayar pelanggan"},
				{"name": "change_amount", "type": "NUMERIC", "primary_key": false, "nullable": false, "description": "Kembalian"},
				{"name": "payment_method", "type": "VARCHAR(50)", "primary_key": false, "nullable": false, "description": "Metode pembayaran"},
				{"name": "created_at", "type": "TIMESTAMP", "primary_key": false, "nullable": false, "description": "Tanggal transaksi"},
			},
			"relations": []map[string]interface{}{
				{"type": "many_to_one", "to_table": "pos_customers", "to_column": "id"},
				{"type": "one_to_many", "to_table": "pos_transaction_items", "to_column": "transaction_id", "on_delete": "CASCADE"},
			},
		},
		{
			"name": "pos_transaction_items",
			"description": "Item dalam transaksi",
			"columns": []map[string]interface{}{
				{"name": "id", "type": "BIGINT", "primary_key": true, "nullable": false, "description": "ID item"},
				{"name": "transaction_id", "type": "BIGINT", "primary_key": false, "nullable": false, "description": "ID transaksi induk"},
				{"name": "product_id", "type": "BIGINT", "primary_key": false, "nullable": false, "description": "ID produk"},
				{"name": "product_name", "type": "VARCHAR(255)", "primary_key": false, "nullable": false, "description": "Nama produk saat transaksi"},
				{"name": "quantity", "type": "INTEGER", "primary_key": false, "nullable": false, "description": "Jumlah item"},
				{"name": "price", "type": "NUMERIC", "primary_key": false, "nullable": false, "description": "Harga per item"},
				{"name": "subtotal", "type": "NUMERIC", "primary_key": false, "nullable": false, "description": "Subtotal item (price x quantity)"},
			},
			"relations": []map[string]interface{}{
				{"type": "many_to_one", "to_table": "pos_transactions", "to_column": "id"},
				{"type": "many_to_one", "to_table": "pos_products", "to_column": "id"},
			},
		},
	},
	"relationships": []map[string]interface{}{
		{"from_table": "pos_products", "from_column": "category_id", "to_table": "pos_categories", "to_column": "id", "type": "many_to_one", "description": "Produk dimiliki oleh satu kategori"},
		{"from_table": "pos_transaction_items", "from_column": "transaction_id", "to_table": "pos_transactions", "to_column": "id", "type": "many_to_one", "description": "Item transaksi dimiliki oleh satu transaksi"},
		{"from_table": "pos_transaction_items", "from_column": "product_id", "to_table": "pos_products", "to_column": "id", "type": "many_to_one", "description": "Item transaksi merujuk ke satu produk"},
		{"from_table": "pos_transactions", "from_column": "customer_id", "to_table": "pos_customers", "to_column": "id", "type": "many_to_one", "description": "Transaksi dilakukan oleh satu pelanggan"},
	},
}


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
	case path == "api":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"endpoints": apiEndpoints,
		})
	case path == "erd":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(erdDiagram)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "not found",
		})
	}
}
