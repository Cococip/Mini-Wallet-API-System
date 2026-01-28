# Mini Wallet API System

Sistem API Mini Wallet yang dibangun menggunakan bahasa pemograman Golang,dengan database PostgreSQL, dan GORM dengan pola arsitektur Service-Repository

## Arsitektur
Proyek ini mengikuti pola **Service-Repository Pattern** untuk memastikan pemisahan tanggung jawab yang clean:
- **Models**: Mendefinisikan struktur data dan skema database.
- **Repositories**: Untuk interaksi database langsung (GORM). Operasi CRUD untuk tabel tunggal.
- **Services**: Berisi logika bisnis yang mengatur transaksi di beberapa repository.
- **Handlers**: Menangani permintaan/tanggapan HTTP dan penanganan input binding.

## Pilihan Teknis
### Penanganan Mata Uang (Money Handling)
- **Tipe Data**: `int64`.
- **Alasan**: Angka floating-point (`float32`/`float64`) biasanya berisiko untuk perhitungan keuangan karena kesalahan presisi (misalnya, `0.1 + 0.2` mungkin menghasilkan `0.30000000000000004`). Dengan menggunakan `int64`, kita menyimpan mata uang dalam satuan terkecil (misalnya, sen), memastikan presisi yang tepat.

### Penanganan Konkurensi (Concurrency Handling)
- **Strategi**: Pessimistic Locking (`SELECT FOR UPDATE`).
- **Alasan**: Dalam sistem fintech, permintaan bersamaan ke dompet yang sama misalnya, dua transfer simultan dapat menyebabkan "Race Condition" di mana perhitungan saldo menjadi salah diisini saya menggunakan `FOR UPDATE` untuk meng-lock baris yang sedang dimodifikasi selama transaksi, dan memaksa commit transaksi berikutnya untuk menunggu hingga transaksi yang sedang ebrjalan selesai (commit atau rollback).

### Transaksi Database
- **Atomisitas**: Proses Transfer dimasukan dalam satu transaksi database tunggal. Jika terjadi langkah yang gagal misalnya, pencatatan mutasi gagal setelah saldo diperbarui, maka akan menghasilkan rollback untuk mencegah ketidak konsistenan data.

## Setup & Cara Menjalankan
1. menggunakan docker Dekstop.
2. kemudian jalankan perintah seperti dibawah di terminal:
   ```bash
   docker-compose up --build -d
   ```
3. API tersedia di `http://localhost:8080`.

## Persiapan Data Awal (Database)
Setelah sistem berjalan, perlu membuat data pengguna dan dompet secara manual di dalam database menggunakan perintah berikut pada terminal:
1. **Masuk ke terminal PostgreSQL di Docker:**
   ```bash
   docker exec -it miniwalletapisystem-db-1 psql -U postgres -d mini_wallet
   ```
2. **Jalankan SQL untuk membuat User & Wallet:**
   ```sql
   -- ini buat tambah user
   INSERT INTO users (name, email, created_at, updated_at) VALUES 
   ('Riska', 'riska@gmail.com', NOW(), NOW()),
   ('Desti', 'desti@gmail.com', NOW(), NOW());
   -- ini buat tambah walet
   INSERT INTO wallets (user_id, balance, created_at, updated_at) VALUES 
   (1, 0, NOW(), NOW()),
   (2, 0, NOW(), NOW());
   ```
3. **Cek data:**
   ```sql
   SELECT * FROM users;
   SELECT * FROM wallets;
   ```
## Cara Pengujian Postman
Untuk memudahkan pengujian API, dapat menggunakan file collection Postman yang sudah disediakan:
1. Buka aplikasi **Postman**.
2. Klik tombol **Import** di pojok kiri atas.
3. Pilih file `postman_collection.json` dari folder proyek ini.
4. Setelah berhasil di-import, folder **Mini Wallet API** akan muncul di sidebar kiri.

## Endpoint API
- `POST /api/topup`: Menambah saldo ke dompet.
- `POST /api/transfer`: Mentransfer uang antar dompet.
- `GET /api/history/:user_id`: Mendapatkan riwayat transaksi untuk pengguna tertentu.
