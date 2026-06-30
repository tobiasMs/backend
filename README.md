# Backend Go - Kasir & Pemesanan Online

Backend ini dibangun dengan menggunakan Clean Architecture di Go, router Gin, GORM, dan MySQL.

## Persyaratan
- Go 1.20+ atau versi terbaru
- MySQL server berjalan secara lokal atau remote

## Cara Penggunaan

1. **Konfigurasi .env**
   Sesuaikan detail koneksi database MySQL di file `.env`:
   ```env
   DB_HOST=127.0.0.1
   DB_PORT=3306
   DB_USER=root
   DB_PASSWORD=your_password
   DB_NAME=app_kasir
   JWT_SECRET=supersecretkey
   PORT=8080
   ```
   *Catatan: Pastikan database `app_kasir` sudah dibuat di MySQL.*

2. **Jalankan Seeder (Auto-Migrate & Setup Data Dummy)**
   Jalankan perintah ini untuk membuat tabel otomatis dan mengisi data seeder awal (admin, kasir, produk, kategori, diskon, member):
   ```bash
   go run cmd/seed/main.go
   ```

3. **Jalankan REST API Server**
   Mulai server backend API:
   ```bash
   go run cmd/api/main.go
   ```
