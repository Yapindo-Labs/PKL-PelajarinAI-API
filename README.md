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
├── docs/                     # Kontrak API, skema database, dan koleksi Bruno
├── internal/
│   ├── config/               # Koneksi database MySQL & konfigurasi JWT
│   ├── handlers/             # HTTP handler / controller (health, auth, dll.)
│   ├── middleware/           # Middleware autentikasi Bearer token
│   ├── models/               # Struct data / model
│   ├── routes/               # Registrasi route API
│   └── utils/                # Helper response JSON standar
├── migrations/               # File migrasi SQL (.up.sql & .down.sql)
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

4. **Jalankan migrasi database**
   Jalankan file migrasi awal `migrations/001_init_schema.up.sql` untuk membuat 7 tabel (`users`, `subjects`, `notes`, `quizzes`, `quiz_questions`, `quiz_attempts`, `flashcards`). Sesuaikan nilai `-P 3306` jika MySQL lokalmu memakai port lain (misalnya `3307`).

   - **MySQL CLI (interaktif):**
     ```bash
     mysql -h 127.0.0.1 -P 3306 -u root -p pelajarin_ai
     ```
     Setelah masuk ke prompt `mysql>`, jalankan:
     ```sql
     SOURCE migrations/001_init_schema.up.sql;
     SHOW TABLES;
     ```
   - **One-liner Bash / macOS / Linux:**
     ```bash
     mysql -h 127.0.0.1 -P 3306 -u root -p pelajarin_ai < migrations/001_init_schema.up.sql
     ```
   - **One-liner PowerShell (Windows):**
     ```powershell
     cmd /c "mysql -h 127.0.0.1 -P 3306 -u root -p pelajarin_ai < migrations\001_init_schema.up.sql"
     ```
   - **phpMyAdmin:** pilih database `pelajarin_ai` → buka tab **Import** → pilih file `migrations/001_init_schema.up.sql` → klik **Import / Go**.

   > **Rollback migrasi:** jika perlu menghapus ulang seluruh 7 tabel beserta isinya, jalankan `SOURCE migrations/001_init_schema.down.sql;` di prompt `mysql>` (atau import file `.down.sql` di phpMyAdmin).

5. **Salin & atur konfigurasi environment**
   - **PowerShell (Windows):**
     ```powershell
     Copy-Item .env.example .env
     ```
   - **Bash / macOS / Linux:**
     ```bash
     cp .env.example .env
     ```
   Sesuaikan nilai variabel di dalam file `.env`:
   - **Aplikasi:** `APP_PORT` (default `8080`) dan `GIN_MODE`.
   - **Database:** `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, dan `DB_NAME` sesuai pengaturan MySQL di laptop masing-masing.
   - **JWT:** `JWT_SECRET` (string acak rahasia, disarankan minimal 32 karakter) dan `JWT_EXPIRES_IN` (format durasi Go, contoh: `24h`).

   Contoh membuat `JWT_SECRET` acak di lokal:
   - **PowerShell (Windows):**
     ```powershell
     $bytes = New-Object byte[] 32
     [System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
     [Convert]::ToBase64String($bytes)
     ```
   - **Bash / macOS / Linux:**
     ```bash
     openssl rand -base64 32
     ```

6. **Jalankan server**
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

**Autentikasi & Endpoint Lainnya**
- `POST /api/v1/auth/register` — registrasi akun baru (public)
- `POST /api/v1/auth/login` — login untuk mendapatkan JWT `access_token` (public)
- `GET /api/v1/auth/me` — profil pengguna yang sedang login (`Authorization: Bearer <token>`)

Detail lengkap request, response sukses, dan response error tersedia di `docs/API_CONTRACT.md`. Untuk menguji dengan **Bruno**, pilih **Open Collection** → arahkan ke folder `docs/bruno/` → pilih environment **`local`**.

## Catatan Keamanan
- Repository ini bersifat **publik**. Jangan pernah melakukan commit file `.env`, password, `JWT_SECRET`, token JWT asli, atau secret lainnya.
- File `.env` sudah masuk ke `.gitignore`. Di Bruno, simpan token pada variabel secret (`vars:secret`) dan pastikan selalu mengecek `git status` sebelum commit.