# PKL-PelajarinAI-API

Backend REST API untuk proyek **Pelajarin AI** menggunakan **Go (Gin)** dan **MySQL** (`database/sql` + `go-sql-driver/mysql`, tanpa ORM).

## Prasyarat
- **Go** (sesuai versi pada `go.mod`)
- **MySQL** (bisa lewat MySQL lokal, Laragon, XAMPP, atau Docker)
- **Bruno** / `curl` / Postman untuk pengujian endpoint

## Struktur Folder
```text
.
├── cmd/api/main.go           # Entry point aplikasi
├── internal/
│   ├── config/               # Koneksi database MySQL
│   ├── handlers/             # HTTP handler / controller
│   ├── middleware/           # Middleware (tahap selanjutnya)
│   ├── models/               # Struct data / model (tahap selanjutnya)
│   └── routes/               # Registrasi route API
├── migrations/               # File migrasi SQL (.sql)
├── .env.example              # Contoh konfigurasi environment
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## Cara Menjalankan di Lokal

1. **Clone repository & masuk ke folder project**
   ```bash
   git clone [https://github.com/Yapindo-Labs/PKL-PelajarinAI-API.git](https://github.com/Yapindo-Labs/PKL-PelajarinAI-API.git)
   cd PKL-PelajarinAI-API
   ```

2. **Unduh dependensi Go**
   ```bash
   go mod download
   ```

3. **Siapkan database MySQL**
   Jalankan service MySQL, lalu buat database kosong (contoh nama: `pelajarin_ai`):
   ```sql
   CREATE DATABASE pelajarin_ai CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```

4. **Salin konfigurasi environment**
   - **PowerShell (Windows):**
     ```powershell
     Copy-Item .env.example .env
     ```
   - **Bash / macOS / Linux:**
     ```bash
     cp .env.example .env
     ```
   Sesuaikan nilai `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, dan `DB_NAME` di dalam file `.env` dengan pengaturan MySQL di laptop masing-masing.

5. **Jalankan server**
   ```bash
   go run cmd/api/main.go
   ```
   Jika berhasil, terminal akan menampilkan:
   ```text
   Berhasil terhubung ke MySQL
   Server berjalan di port 8080
   ```

## Pengujian Endpoint

**Health Check**
- Method: `GET`
- URL: `http://localhost:8080/api/v1/health`

Contoh lewat `curl`:
```bash
curl http://localhost:8080/api/v1/health
```

**Response `200 OK` (database terhubung):**
```json
{
  "data": {
    "database": "connected"
  },
  "message": "Pelajarin AI API is running",
  "success": true
}
```

**Response `503 Service Unavailable` (database terputus):**
```json
{
  "errors": null,
  "message": "Database tidak terhubung",
  "success": false
}
```

## Catatan Keamanan
- Repository ini bersifat **publik**. Jangan pernah melakukan commit file `.env`, password, atau secret lainnya.
- File `.env` sudah masuk ke `.gitignore`. Pastikan selalu mengecek `git status` sebelum commit.