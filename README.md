# Aplikasi Kasir (POS) - Backend Golang

Backend REST API untuk aplikasi kasir (Point of Sale) yang dibangun dengan Golang dan PostgreSQL. Dapat dideploy sebagai serverless function di Vercel atau dijalankan sebagai server lokal.

## Fitur

- **Manajemen Produk**: CRUD produk, scan barcode/SKU, stok
- **Kategori**: CRUD kategori produk
- **Transaksi**: Membuat nota penjualan, scan produk, checkout dengan perhitungan subtotal, diskon, pajak, dan uang kembali
- **Pelanggan**: CRUD pelanggan/member
- **Laporan**: Laporan penjualan per periode
- **Generate Invoice**: Generate nomor invoice otomatis (INV-1, INV-2, dst)

## Struktur Project

```text
kasir/
├── api/
│   └── index.go              # Router & entrypoint handler
├── cmd/
│   ├── dbinit/               # Utilitas setup database (schema + seed)
│   └── server/              # Server lokal untuk development
├── internal/
│   ├── db/
│   │   └── db.go            # Koneksi database (PostgreSQL)
│   ├── handlers/
│   │   ├── categories.go    # Handler kategori
│   │   ├── products.go      # Handler produk
│   │   ├── products_scan.go # Handler scan barcode/SKU & stok
│   │   ├── transactions.go  # Handler transaksi
│   │   ├── customers.go     # Handler pelanggan
│   │   └── reports.go       # Handler laporan
│   └── models/
│       └── models.go        # Definisi model
├── schema_pos.sql           # Schema database kasir (prefiks pos_)
├── go.mod                   # Definisi Go module
├── vercel.json              # Konfigurasi routing Vercel
└── README.md
```

## Persiapan Database

1. **Set environment variable DATABASE_URL** di file `.env`:
   ```
   DATABASE_URL=postgresql://user:password@host/database?sslmode=require
   ```

2. **Jalankan setup database** untuk membuat tabel dan data awal:
   ```bash
   go run ./cmd/dbinit
   ```

## Cara Menjalankan Lokal

1. **Server lokal untuk development:**
   ```bash
   go run ./cmd/server
   ```
   Server berjalan di `http://localhost:8080`

2. **Deploy ke Vercel:**
   ```bash
   vercel
   ```

## Endpoint API

### Produk
- `GET /api/products` - Daftar semua produk
- `GET /api/products/barcode?barcode=...` - Cari produk by barcode
- `GET /api/products/sku?sku=...` - Cari produk by SKU
- `POST /api/products/stock` - Kurangi stok (body: `{"product_id":1,"qty":2}`)
- `POST /api/products/topup` - Tambah stok (body: `{"product_id":1,"qty":10}`)

### Kategori
- `GET /api/categories` - Daftar kategori
- `POST /api/categories` - Buat kategori baru

### Transaksi
- `GET /api/transactions` - Daftar transaksi (limit 200, terbaru duluan)
- `POST /api/transactions` - Checkout/membuat nota
  ```json
  {
    "user_id": 1,
    "customer_id": 1,
    "discount": 0,
    "tax": 0,
    "payment_method": "cash",
    "amount_paid": 30000,
    "items": [
      {"product_id": 1, "quantity": 1}
    ]
  }
  ```
- `GET /api/transactions/invoice?invoice=INV-1` - Detail transaksi by invoice

### Pelanggan
- `GET /api/customers` - Daftar pelanggan
- `POST /api/customers` - Tambah pelanggan baru

### Laporan
- `POST /api/reports` - Laporan penjualan per periode
  ```json
  {
    "start_date": "2026-01-01",
    "end_date": "2026-12-31"
  }
  ```

### Utilitas
- `GET /api/invoice/number` - Generate nomor invoice berikutnya
- `GET /api/health` - Cek koneksi database

## Catatan

- Database menggunakan tabel dengan prefiks `pos_` untuk menghindari konflik dengan tabel lain di database yang sama.
- File `.env` tidak boleh dikomit ke repo. Gunakan `.env.example` sebagai template.
