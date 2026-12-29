# Panduan Pemakaian Aplikasi Kasir (POS)

## 1. Persiapan

1. Isi file `.env` berdasarkan `.env.example`:
   ```
   DATABASE_URL=postgresql://user:password@host/database?sslmode=require
   ```
2. Jalankan setup database:
   ```bash
   go run ./cmd/dbinit
   ```

## 2. Menjalankan Aplikasi

- Server lokal:
  ```bash
  go run ./cmd/server
  ```
  Buka `http://localhost:8080`.
- Deploy: lihat `DEPLOY.md`.

## 3. Layar Kasir

- Buka halaman utama `/`. Muncul daftar produk, keranjang, customer, pembayaran, dan checkout.
- Cari produk: ketik barcode/SKU/nama di kotak pencarian, tekan Enter.
- Tambah ke keranjang: klik baris produk atau tombol `+`.
- Ubah jumlah: edit angka di keranjang.
- Pilih customer: cari di panel Customer, klik baris.
- Isi jumlah dibayar, pilih metode pembayaran, klik **Checkout**.
- Struk muncul setelah checkout. Klik **Cetak** untuk cetak via Web Serial.

## 4. Menu Hamburger

- Pada layar kecil (mobile), tombol `☰` di topbar membuka panel menu.
- Panel berisi: status koneksi, nomor invoice, muat ulang produk, sinkronkan transaksi, kosongkan keranjang.
- Klik di luar panel untuk menutup.

## 5. Mode Offline

- Jika tidak ada internet, transaksi disimpan di perangkat (IndexedDB).
- Saat online kembali, klik **Sinkronkan** atau tunggu auto-sync.
- Cache produk disimpan lokal untuk dipakai offline.

## 6. Penerimaan Barang (Goods Receiving)

- Buat draft penerimaan: `POST /goods-receipts` dengan supplier dan item.
- Upload dokumen: `POST /goods-receipts/{id}/document`.
- OCR/parse/AI match diproses di backend; update item hasil parse.
- Approve: `POST /goods-receipts/{id}/approve` (stok bertambah, immutable setelah approve).

## 7. Cashbox

- Buka sesi: `POST /cashbox/sessions/open`.
- Tutup sesi: `POST /cashbox/sessions/{id}/close` dengan uang dihitung.
- Approve: `POST /cashbox/sessions/{id}/approve` (selisih dihitung).

## 8. Catatan

- Semua nominal uang dalam Rupiah integer.
- File `.env` tidak dikomit.
- Daftar kosong dikembalikan `null`.
