-- ==========================================================
-- NEON POSTGRESQL SCHEMA UNTUK APLIKASI FELINO POS
-- Menggunakan prefiks pos_ untuk menghindari konflik
-- ==========================================================

-- 1. Tabel Users (Admin & Auth Users)
CREATE TABLE IF NOT EXISTS pos_users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'cashier',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 1b. Tabel Cashiers (Profil Kasir untuk Pemilihan di Startup, tanpa kredensial)
CREATE TABLE IF NOT EXISTS pos_cashiers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    avatar_color VARCHAR(20) NOT NULL DEFAULT '#2563eb',
    role VARCHAR(50) NOT NULL DEFAULT 'cashier',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. Tabel Categories (Kategori Produk)
CREATE TABLE IF NOT EXISTS pos_categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE pos_categories ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;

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
    unit VARCHAR(30) NOT NULL DEFAULT 'PCS',
    reorder_level INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    image_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE pos_products ADD COLUMN IF NOT EXISTS unit VARCHAR(30) NOT NULL DEFAULT 'PCS';
ALTER TABLE pos_products ADD COLUMN IF NOT EXISTS reorder_level INT NOT NULL DEFAULT 0;
ALTER TABLE pos_products ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;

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

-- 5. Sequence & Tabel Transactions (Nota Penjualan)
CREATE SEQUENCE IF NOT EXISTS pos_invoice_seq START 1;

CREATE TABLE IF NOT EXISTS pos_transactions (
    id SERIAL PRIMARY KEY,
    invoice_number VARCHAR(50) UNIQUE NOT NULL,
    user_id INT REFERENCES pos_users(id) ON DELETE SET NULL,
    cashier_id INT REFERENCES pos_cashiers(id) ON DELETE SET NULL,
    cashbox_session_id INT,
    customer_id INT REFERENCES pos_customers(id) ON DELETE SET NULL,
    subtotal NUMERIC(12, 2) NOT NULL,
    discount NUMERIC(12, 2) DEFAULT 0.00,
    tax NUMERIC(12, 2) DEFAULT 0.00,
    total_amount NUMERIC(12, 2) NOT NULL,
    payment_method VARCHAR(50) NOT NULL,
    amount_paid NUMERIC(12, 2) NOT NULL,
    change_amount NUMERIC(12, 2) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'posted',
    idempotency_key VARCHAR(120) UNIQUE,
    voided_at TIMESTAMP WITH TIME ZONE,
    void_reason TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE pos_transactions ADD COLUMN IF NOT EXISTS cashier_id INT REFERENCES pos_cashiers(id) ON DELETE SET NULL;
ALTER TABLE pos_transactions ADD COLUMN IF NOT EXISTS cashbox_session_id INT;
ALTER TABLE pos_transactions ADD COLUMN IF NOT EXISTS status VARCHAR(30) NOT NULL DEFAULT 'posted';
ALTER TABLE pos_transactions ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(120) UNIQUE;
ALTER TABLE pos_transactions ADD COLUMN IF NOT EXISTS voided_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE pos_transactions ADD COLUMN IF NOT EXISTS void_reason TEXT;

CREATE INDEX IF NOT EXISTS idx_pos_transactions_invoice ON pos_transactions(invoice_number);
CREATE INDEX IF NOT EXISTS idx_pos_transactions_date ON pos_transactions(created_at);
CREATE INDEX IF NOT EXISTS idx_pos_transactions_cashier ON pos_transactions(cashier_id);
CREATE INDEX IF NOT EXISTS idx_pos_transactions_session ON pos_transactions(cashbox_session_id);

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

-- 7. Tabel Cashboxes & Sessions (Manajemen Laci Kas)
CREATE TABLE IF NOT EXISTS pos_cashboxes (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    location VARCHAR(100) DEFAULT 'Main Store',
    single_session BOOLEAN NOT NULL DEFAULT TRUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS pos_cashbox_sessions (
    id SERIAL PRIMARY KEY,
    cashbox_id INT NOT NULL REFERENCES pos_cashboxes(id) ON DELETE RESTRICT,
    cashier_id INT NOT NULL REFERENCES pos_cashiers(id) ON DELETE RESTRICT,
    opening_balance NUMERIC(12, 2) NOT NULL DEFAULT 0.00,
    expected_closing NUMERIC(12, 2) NOT NULL DEFAULT 0.00,
    counted_closing NUMERIC(12, 2),
    cash_difference NUMERIC(12, 2),
    status VARCHAR(30) NOT NULL DEFAULT 'open',
    note TEXT,
    opened_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    closed_at TIMESTAMP WITH TIME ZONE,
    closed_by_cashier_id INT REFERENCES pos_cashiers(id) ON DELETE SET NULL,
    reviewed_by_cashier_id INT REFERENCES pos_cashiers(id) ON DELETE SET NULL,
    review_note TEXT,
    reviewed_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_pos_cashbox_sessions_cashbox ON pos_cashbox_sessions(cashbox_id);
CREATE INDEX IF NOT EXISTS idx_pos_cashbox_sessions_status ON pos_cashbox_sessions(status);

CREATE TABLE IF NOT EXISTS pos_cashbox_movements (
    id SERIAL PRIMARY KEY,
    session_id INT NOT NULL REFERENCES pos_cashbox_sessions(id) ON DELETE CASCADE,
    movement_type VARCHAR(40) NOT NULL,
    amount NUMERIC(12, 2) NOT NULL,
    reference_type VARCHAR(50),
    reference_id INT,
    actor_cashier_id INT REFERENCES pos_cashiers(id) ON DELETE SET NULL,
    approved_by_cashier_id INT REFERENCES pos_cashiers(id) ON DELETE SET NULL,
    note TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_pos_cashbox_movements_session ON pos_cashbox_movements(session_id);

-- 8. Tabel Suppliers, Purchase Orders, Goods Receiving & OCR
CREATE TABLE IF NOT EXISTS pos_suppliers (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(150) NOT NULL,
    phone VARCHAR(30),
    email VARCHAR(100),
    address TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS pos_supplier_product_aliases (
    id SERIAL PRIMARY KEY,
    supplier_id INT NOT NULL REFERENCES pos_suppliers(id) ON DELETE CASCADE,
    product_id INT NOT NULL REFERENCES pos_products(id) ON DELETE CASCADE,
    alias_description VARCHAR(255) NOT NULL,
    supplier_sku VARCHAR(80),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_pos_supplier_aliases_supplier ON pos_supplier_product_aliases(supplier_id);

CREATE TABLE IF NOT EXISTS pos_purchase_orders (
    id SERIAL PRIMARY KEY,
    po_number VARCHAR(50) UNIQUE NOT NULL,
    supplier_id INT NOT NULL REFERENCES pos_suppliers(id) ON DELETE RESTRICT,
    status VARCHAR(30) NOT NULL DEFAULT 'open',
    expected_date DATE,
    note TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS pos_purchase_order_items (
    id SERIAL PRIMARY KEY,
    purchase_order_id INT NOT NULL REFERENCES pos_purchase_orders(id) ON DELETE CASCADE,
    product_id INT REFERENCES pos_products(id) ON DELETE SET NULL,
    description VARCHAR(255) NOT NULL,
    ordered_qty INT NOT NULL,
    received_qty INT NOT NULL DEFAULT 0,
    unit VARCHAR(30) NOT NULL DEFAULT 'PCS',
    unit_price NUMERIC(12, 2) NOT NULL DEFAULT 0.00
);

CREATE SEQUENCE IF NOT EXISTS pos_receipt_seq START 1;

CREATE TABLE IF NOT EXISTS pos_goods_receipts (
    id SERIAL PRIMARY KEY,
    receipt_number VARCHAR(50) UNIQUE NOT NULL,
    supplier_id INT REFERENCES pos_suppliers(id) ON DELETE RESTRICT,
    purchase_order_id INT REFERENCES pos_purchase_orders(id) ON DELETE SET NULL,
    delivery_note_number VARCHAR(100),
    delivery_date DATE,
    received_date DATE DEFAULT CURRENT_DATE,
    reference VARCHAR(100),
    status VARCHAR(30) NOT NULL DEFAULT 'draft',
    notes TEXT,
    created_by_cashier_id INT REFERENCES pos_cashiers(id) ON DELETE SET NULL,
    approved_by_cashier_id INT REFERENCES pos_cashiers(id) ON DELETE SET NULL,
    approved_at TIMESTAMP WITH TIME ZONE,
    posted_at TIMESTAMP WITH TIME ZONE,
    idempotency_key VARCHAR(120) UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_pos_goods_receipts_status ON pos_goods_receipts(status);
CREATE INDEX IF NOT EXISTS idx_pos_goods_receipts_supplier ON pos_goods_receipts(supplier_id);

CREATE TABLE IF NOT EXISTS pos_goods_receipt_items (
    id SERIAL PRIMARY KEY,
    goods_receipt_id INT NOT NULL REFERENCES pos_goods_receipts(id) ON DELETE CASCADE,
    product_id INT REFERENCES pos_products(id) ON DELETE SET NULL,
    description VARCHAR(255) NOT NULL,
    document_qty INT NOT NULL DEFAULT 0,
    received_qty INT NOT NULL DEFAULT 0,
    damaged_qty INT NOT NULL DEFAULT 0,
    damaged_reason TEXT,
    unit VARCHAR(30) NOT NULL DEFAULT 'PCS',
    unit_price NUMERIC(12, 2) NOT NULL DEFAULT 0.00,
    discrepancy_flag VARCHAR(30),
    ocr_confidence NUMERIC(5, 4),
    matched_by VARCHAR(30) DEFAULT 'manual'
);

CREATE INDEX IF NOT EXISTS idx_pos_goods_receipt_items_gr ON pos_goods_receipt_items(goods_receipt_id);

CREATE TABLE IF NOT EXISTS pos_delivery_documents (
    id SERIAL PRIMARY KEY,
    goods_receipt_id INT NOT NULL REFERENCES pos_goods_receipts(id) ON DELETE CASCADE,
    file_name VARCHAR(255) NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    file_size BIGINT NOT NULL DEFAULT 0,
    storage_path TEXT NOT NULL,
    storage_url TEXT,
    uploaded_by_cashier_id INT REFERENCES pos_cashiers(id) ON DELETE SET NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS pos_ocr_results (
    id SERIAL PRIMARY KEY,
    document_id INT NOT NULL REFERENCES pos_delivery_documents(id) ON DELETE CASCADE,
    status VARCHAR(30) NOT NULL DEFAULT 'pending',
    engine VARCHAR(50) NOT NULL DEFAULT 'felino-ocr',
    raw_text TEXT,
    blocks_json JSONB,
    parsed_json JSONB,
    confidence NUMERIC(5, 4) DEFAULT 0,
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 9. Tabel Stock Movements (Buku Besar Stok)
CREATE TABLE IF NOT EXISTS pos_stock_movements (
    id SERIAL PRIMARY KEY,
    product_id INT NOT NULL REFERENCES pos_products(id) ON DELETE RESTRICT,
    movement_type VARCHAR(30) NOT NULL,
    quantity_change INT NOT NULL,
    balance_after INT NOT NULL,
    reference_type VARCHAR(50),
    reference_id INT,
    actor_cashier_id INT REFERENCES pos_cashiers(id) ON DELETE SET NULL,
    note TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_pos_stock_movements_product ON pos_stock_movements(product_id);
CREATE INDEX IF NOT EXISTS idx_pos_stock_movements_created ON pos_stock_movements(created_at);

-- 10. Tabel Audit Logs & Idempotency Keys
CREATE TABLE IF NOT EXISTS pos_audit_logs (
    id SERIAL PRIMARY KEY,
    entity_type VARCHAR(50) NOT NULL,
    entity_id INT,
    action VARCHAR(50) NOT NULL,
    actor_cashier_id INT REFERENCES pos_cashiers(id) ON DELETE SET NULL,
    actor_name VARCHAR(100),
    details_json JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_pos_audit_logs_entity ON pos_audit_logs(entity_type, entity_id);

CREATE TABLE IF NOT EXISTS pos_idempotency_keys (
    idempotency_key VARCHAR(120) PRIMARY KEY,
    endpoint VARCHAR(100) NOT NULL,
    response_status INT NOT NULL,
    response_body JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- ==========================================================
-- CONTOH DATA AWAL (SEEDER)
-- ==========================================================

INSERT INTO pos_users (name, email, password_hash, role)
VALUES ('Super Admin', 'admin@kasir.com', '$2a$12$DummyHashForDemoPurposeOnly...', 'admin')
ON CONFLICT (email) DO NOTHING;

INSERT INTO pos_cashiers (name, avatar_color, role, is_active)
SELECT 'Kasir Utama', '#2563eb', 'cashier', TRUE
WHERE NOT EXISTS (SELECT 1 FROM pos_cashiers WHERE name = 'Kasir Utama');

INSERT INTO pos_cashiers (name, avatar_color, role, is_active)
SELECT 'Supervisor Toko', '#059669', 'supervisor', TRUE
WHERE NOT EXISTS (SELECT 1 FROM pos_cashiers WHERE name = 'Supervisor Toko');

INSERT INTO pos_cashboxes (code, name, location, single_session, is_active)
VALUES ('CB-01', 'Laci Kasir 1', 'Kasir Depan', TRUE, TRUE)
ON CONFLICT (code) DO NOTHING;

INSERT INTO pos_suppliers (code, name, phone, email, address)
VALUES ('SUP-001', 'PT Sumber Makmur', '021-5550101', 'order@sumbermakmur.co.id', 'Jakarta Barat')
ON CONFLICT (code) DO NOTHING;

INSERT INTO pos_categories (name, description) VALUES
('Makanan', 'Makanan ringan dan berat'),
('Minuman', 'Minuman dingin dan hangat'),
('Elektronik', 'Aksesoris dan perangkat elektronik kecil')
ON CONFLICT DO NOTHING;

INSERT INTO pos_products (category_id, name, sku, barcode, purchase_price, selling_price, stock, unit, reorder_level) VALUES
(1, 'Nasi Goreng Special', 'MKN-001', '8991001001', 12000.00, 18000.00, 50, 'PORSI', 10),
(2, 'Es Teh Manis', 'MNM-001', '8992002002', 2000.00, 5000.00, 100, 'GELAS', 20),
(3, 'Kabel Charger Type-C', 'ELK-001', '8993003003', 15000.00, 35000.00, 25, 'PCS', 5)
ON CONFLICT (sku) DO NOTHING;
