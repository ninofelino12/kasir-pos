# Aplikasi Kasir (POS) - Backend Golang

Backend REST API untuk aplikasi kasir (Point of Sale) yang dibangun dengan Golang dan PostgreSQL. Dapat dideploy sebagai serverless function di Vercel atau dijalankan sebagai server lokal.

## Fitur

- **Manajemen Produk**: CRUD produk, scan barcode/SKU, stok
- **Kategori**: CRUD kategori produk
- **Transaksi**: Membuat nota penjualan, scan produk, checkout dengan perhitungan subtotal, diskon, pajak, dan uang kembali
- **Pelanggan**: CRUD pelanggan/member
- **Laporan**: Laporan penjualan per periode
- **Generate Invoice**: Generate nomor invoice otomatis (INV-1, INV-2, dst)
- **Tampilan Kasir**: Halaman web kasir di route utama (`/`)
- **Mode Offline**: Indikator online/offline, cache produk di IndexedDB, transaksi tersimpan di perangkat, dan sinkronisasi ke database saat online

## Struktur Project

```text
kasir/
├── api/
│   ├── index.go              # Router & entrypoint handler
│   └── cashier.html          # Halaman kasir (di-embed ke api/index.go)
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

Base URL lokal: `http://localhost:8080`. Di Vercel: `https://<domain-anda>`.

- Semua endpoint mengembalikan JSON, kecuali `GET /` yang mengembalikan HTML.
- Server lokal menerima path dengan atau tanpa prefiks `/api` (`/api/products` sama dengan `/products`), karena `cmd/server` membuang prefiks tersebut sebelum meneruskan ke handler.
- CORS terbuka untuk semua origin (`Access-Control-Allow-Origin: *`), dan request `OPTIONS` selalu dibalas `200`.
- Semua nominal uang bertipe `number` (Rupiah, tanpa desimal).

### Ringkasan

| Method | Path | Keterangan |
| --- | --- | --- |
| `GET` | `/` | Halaman aplikasi kasir (HTML) |
| `GET` | `/health` | Cek koneksi database |
| `GET` | `/categories` | Daftar kategori |
| `POST` | `/categories` | Buat kategori |
| `GET` | `/products` | Daftar produk |
| `POST` | `/products` | Buat produk |
| `GET` | `/products/barcode?barcode=` | Cari produk by barcode |
| `GET` | `/products/sku?sku=` | Cari produk by SKU |
| `POST` | `/products/stock` | Kurangi stok |
| `POST` | `/products/topup` | Tambah stok |
| `GET` | `/customers` | Daftar pelanggan |
| `POST` | `/customers` | Tambah pelanggan |
| `GET` | `/transactions` | Daftar transaksi (maks. 200) |
| `POST` | `/transactions` | Checkout / buat nota |
| `GET` | `/transactions/invoice?invoice=` | Detail transaksi by nomor invoice |
| `POST` | `/reports` | Laporan penjualan per periode |
| `GET` | `/invoice/number` | Nomor invoice berikutnya |

Path yang tidak dikenal dibalas `404` dengan body `{"error":"not found"}`. Method yang tidak didukung handler dibalas `405`.

### Halaman & Utilitas

#### `GET /`
Mengembalikan halaman kasir (`text/html`): daftar produk + pencarian barcode/SKU, keranjang, customer, diskon/pajak, metode pembayaran, dan tombol checkout. Halaman ini memakai endpoint lain di bawah.

#### `GET /health`
Selalu `200`. Body:

```json
{"status": "ok", "message": "connected to database"}
```

Jika database gagal disambung/di-ping, `status` bernilai `"error"` dan `message` berisi pesan error.

#### `GET /invoice/number`
Nomor invoice berikutnya, format `INV-<n>`.

```json
{"invoice_number": "INV-1"}
```

### Kategori

#### `GET /categories`
Daftar kategori diurutkan berdasarkan nama.

```json
[
  {"id": 1, "name": "Makanan", "description": "Produk makanan", "created_at": "2026-11-30T17:41:23Z"}
]
```

#### `POST /categories`
Body:

```json
{"name": "Minuman", "description": "Produk minuman"}
```

Respons `201`:

```json
{"id": 2, "name": "Minuman", "description": "Produk minuman", "created_at": "2026-11-30T17:41:23Z"}
```

Error: `400` body tidak valid.

### Produk

Objek produk:

```json
{
  "id": 2,
  "category_id": 2,
  "category_name": "Minuman",
  "name": "Es Teh Manis",
  "sku": "MNM-001",
  "barcode": "8992002002",
  "purchase_price": 2000,
  "selling_price": 5000,
  "stock": 100,
  "image_url": null,
  "created_at": "2026-11-30T17:41:23Z",
  "updated_at": "2026-11-30T17:41:23Z"
}
```

#### `GET /products`
Daftar semua produk diurutkan berdasarkan nama. Tidak ada parameter filter/pencarian/pagination di sisi server (pencarian di halaman kasir dilakukan di browser).

#### `POST /products`
Body (field mengikuti objek produk, tanpa `id`/`created_at`/`updated_at`):

```json
{
  "category_id": 2,
  "name": "Es Teh Manis",
  "sku": "MNM-001",
  "barcode": "8992002002",
  "purchase_price": 2000,
  "selling_price": 5000,
  "stock": 100,
  "image_url": null
}
```

Respons `201`: objek produk yang baru dibuat (termasuk `id`, `created_at`, `updated_at`). Error: `400` body tidak valid, `500` gagal insert (mis. SKU duplikat).

#### `GET /products/barcode?barcode=8992002002`
Cari satu produk berdasarkan barcode. Error: `400` jika `barcode` kosong, `404` `{"error":"product not found"}`.

#### `GET /products/sku?sku=MNM-001`
Cari satu produk berdasarkan SKU. Error: `400` jika `sku` kosong, `404` `{"error":"product not found"}`.

#### `POST /products/stock`
Mengurangi stok (mis. setelah penjualan). Body:

```json
{"product_id": 1, "qty": 2}
```

Respons `200`:

```json
{"status": "success", "product_id": 1, "qty": 2}
```

Error: `400` body tidak valid atau `product_id`/`qty` tidak positif, `404` produk tidak ada, `409` `{"error":"insufficient stock"}`.

#### `POST /products/topup`
Menambah stok. Body sama dengan `/products/stock`:

```json
{"product_id": 1, "qty": 10}
```

Respons `200` `{"status":"success","product_id":1,"qty":10}`. Error: `400` body/angka tidak valid, `404` produk tidak ada.

### Pelanggan

#### `GET /customers`
Daftar pelanggan diurutkan berdasarkan nama.

```json
[
  {"id": 1, "name": "Budi", "phone": "08123", "email": "budi@example.com", "points": 0}
]
```

#### `POST /customers`
Body:

```json
{"name": "Budi", "phone": "08123", "email": "budi@example.com"}
```

Respons `201`:

```json
{"id": 1, "name": "Budi", "phone": "08123", "email": "budi@example.com", "points": 0}
```

Error: `400` body tidak valid, `500` gagal insert.

### Transaksi

Objek transaksi:

```json
{
  "id": 1,
  "invoice_number": "INV-1",
  "subtotal": 10000,
  "discount": 0,
  "tax": 0,
  "total_amount": 10000,
  "amount_paid": 20000,
  "change_amount": 10000,
  "payment_method": "cash",
  "created_at": "2026-12-01T05:39:22Z",
  "items": [
    {"id": 1, "product_id": 2, "product_name": "Es Teh Manis", "quantity": 2, "price": 5000, "subtotal": 10000}
  ]
}
```

`items` hanya muncul pada endpoint baca (`GET /transactions`, `GET /transactions/invoice`, `POST /reports`).

#### `GET /transactions`
Daftar transaksi terbaru (maksimal 200), diurutkan `created_at` menurun, termasuk item.

#### `POST /transactions`
Checkout/membuat nota. Body:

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

`user_id` dan `customer_id` opsional. Harga diambil dari `selling_price` produk di database (harga dari client diabaikan). Perhitungan:

- `subtotal` = jumlah `selling_price × quantity`
- `total_amount` = `subtotal - discount + tax`
- `change_amount` = `amount_paid - total_amount`

Respons `201`: objek transaksi (tanpa `items`). Error:

- `400` body tidak valid, `items` kosong, atau `amount_paid` kurang dari total
- `404` `product_id` tidak ditemukan
- `500` gagal membuat transaksi/invoice

#### `GET /transactions/invoice?invoice=INV-1`
Detail satu transaksi beserta item. Error: `400` jika `invoice` kosong, `404` `{"error":"transaction not found"}`.

### Laporan

#### `POST /reports`
Laporan penjualan per periode. Body (kedua tanggal opsional, format `YYYY-MM-DD`):

```json
{"start_date": "2026-01-01", "end_date": "2026-12-31"}
```

`end_date` dihitung inklusif sampai `23:59:59`. Respons `200`:

```json
{
  "total_transactions": 12,
  "total_sales": 480000,
  "total_tax": 0,
  "total_discount": 20000,
  "transactions": []
}
```

`transactions` berisi maksimal 200 transaksi terbaru pada periode tersebut. Error: `400` body tidak valid, `500` gagal query.

## Catatan

- Database menggunakan tabel dengan prefiks `pos_` untuk menghindari konflik dengan tabel lain di database yang sama.
- File `.env` tidak boleh dikomit ke repo. Gunakan `.env.example` sebagai template.
- Daftar yang kosong dikembalikan sebagai `null` (bukan `[]`) karena slice Go yang tidak diinisialisasi.
- Beberapa error dikirim lewat `http.Error`, sehingga `Content-Type` respons error bisa `text/plain` walaupun body-nya JSON.
- `POST /transactions` **tidak** mengurangi stok produk; gunakan `POST /products/stock` bila perlu.
- `GET /invoice/number` membaca nomor terakhir dari tabel `transactions`, sedangkan checkout menulis ke `pos_transactions`. Bila tabel `transactions` tidak ada, endpoint ini membalas `500`, dan nomor invoice bisa tidak sinkron dengan data checkout.
