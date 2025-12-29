-- Dummy Data untuk Testing
-- Jalankan setelah aplikasi running dan auto-migrate selesai

USE evermos_db;

-- Note: Password untuk semua user adalah "123456"
-- Hash bcrypt untuk "123456": $2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy

-- Insert Categories (sebagai admin nanti)
INSERT INTO categories (nama_category, created_at, updated_at) VALUES
('Elektronik', NOW(), NOW()),
('Fashion', NOW(), NOW()),
('Makanan', NOW(), NOW()),
('Buku', NOW(), NOW());

-- Sample untuk test (setelah ada user):
-- Update user pertama jadi admin:
-- UPDATE users SET is_admin = true WHERE id = 1;

-- Query berguna untuk monitoring:
-- SELECT * FROM users;
-- SELECT * FROM tokos;
-- SELECT * FROM categories;
-- SELECT * FROM products;
-- SELECT * FROM alamats;
-- SELECT * FROM trxs;
-- SELECT * FROM detail_trxs;
-- SELECT * FROM log_products;
