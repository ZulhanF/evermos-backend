-- Create database
CREATE DATABASE IF NOT EXISTS evermos_db;
USE evermos_db;

-- The application will auto-migrate tables using GORM
-- But you can manually create tables if needed

-- Optional: Create admin user (after running the application)
-- First, register a user normally via API, then run:
-- UPDATE users SET is_admin = true WHERE email = 'admin@example.com';
