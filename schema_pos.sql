-- ==========================================================
-- NEON POSTGRESQL SCHEMA UNTUK APLIKASI KASIR (POS)
-- Menggunakan prefiks pos_ untuk menghindari konflik
-- ==========================================================

-- 1. Tabel Users (Admin & Kasir)
CREATE TABLE IF NOT EXISTS pos_users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'cashier',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. Tabel Categories (Kategori Produk)
CREATE TABLE IF NOT EXISTS pos_categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 3. Tabel Products (Produk / Barang)
CREATE TABLE IF NOT EXISTS pos_products (
    id SERIAL PRIMARY KEY,
    category_id INT REFERENCES pos_categories(id) ON DELETE SET NULL,
    name VARCHAR(150) NOT NULL,
    sku VARCHAR(50) UNIQUE NOT NULL,
    barcode VARCHAR(50) UNIQUE,
    purchase_price NUMERIC(12, 2) NOT NULL DEFAULT 0.00,
    selling_price NUMERIC(12, 2) NOT NULL DEFAULT 0.00,
    stock INT NOT NULL DEFAULT 0,
    image_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_pos_products_sku ON pos_products(sku);
CREATE INDEX IF NOT EXISTS idx_pos_products_barcode ON pos_products(barcode);
CREATE INDEX IF NOT EXISTS idx_pos_products_category ON pos_products(category_id);

-- 4. Tabel Customers (Pelanggan / Member)
CREATE TABLE IF NOT EXISTS pos_customers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    email VARCHAR(100),
    points INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 5. Tabel Transactions (Nota Penjualan)
CREATE TABLE IF NOT EXISTS pos_transactions (
    id SERIAL PRIMARY KEY,
    invoice_number VARCHAR(50) UNIQUE NOT NULL,
    user_id INT REFERENCES pos_users(id) ON DELETE SET NULL,
    customer_id INT REFERENCES pos_customers(id) ON DELETE SET NULL,
    subtotal NUMERIC(12, 2) NOT NULL,
    discount NUMERIC(12, 2) DEFAULT 0.00,
    tax NUMERIC(12, 2) DEFAULT 0.00,
    total_amount NUMERIC(12, 2) NOT NULL,
    payment_method VARCHAR(50) NOT NULL,
    amount_paid NUMERIC(12, 2) NOT NULL,
    change_amount NUMERIC(12, 2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_pos_transactions_invoice ON pos_transactions(invoice_number);
CREATE INDEX IF NOT EXISTS idx_pos_transactions_date ON pos_transactions(created_at);

-- 6. Tabel Transaction Items (Detail Item Transaksi)
CREATE TABLE IF NOT EXISTS pos_transaction_items (
    id SERIAL PRIMARY KEY,
    transaction_id INT REFERENCES pos_transactions(id) ON DELETE CASCADE,
    product_id INT REFERENCES pos_products(id) ON DELETE SET NULL,
    product_name VARCHAR(150) NOT NULL,
    quantity INT NOT NULL,
    price NUMERIC(12, 2) NOT NULL,
    subtotal NUMERIC(12, 2) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_pos_transaction_items_trx ON pos_transaction_items(transaction_id);

-- ==========================================================
-- CONTOH DATA AWAL (SEEDER)
-- ==========================================================

INSERT INTO pos_users (name, email, password_hash, role)
VALUES ('Super Admin', 'admin@kasir.com', '$2a$12$DummyHashForDemoPurposeOnly...', 'admin')
ON CONFLICT (email) DO NOTHING;

INSERT INTO pos_categories (name, description) VALUES
('Makanan', 'Makanan ringan dan berat'),
('Minuman', 'Minuman dingin dan hangat'),
('Elektronik', 'Aksesoris dan perangkat elektronik kecil')
ON CONFLICT DO NOTHING;

INSERT INTO pos_products (category_id, name, sku, barcode, purchase_price, selling_price, stock) VALUES
(1, 'Nasi Goreng Special', 'MKN-001', '8991001001', 12000.00, 18000.00, 50),
(2, 'Es Teh Manis', 'MNM-001', '8992002002', 2000.00, 5000.00, 100),
(3, 'Kabel Charger Type-C', 'ELK-001', '8993003003', 15000.00, 35000.00, 25)
ON CONFLICT (sku) DO NOTHING;
