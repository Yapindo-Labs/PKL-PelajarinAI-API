# PRD: Pelajarin AI (Backend — Tahap Pertama)

**Repository:** `Yapindo-Labs/PKL-PelajarinAI-API`  
**Lokasi Dokumen:** `docs/PRD.md`  
**Tech Stack:** Go (Golang), Gin Web Framework, MySQL, REST API, JWT Authentication  
**Versi:** v3.0 (Fokus Tahap Pertama)  
**Status:** Ready for Review (Target Branch: `staging`)

---

## 1. Latar Belakang & Tujuan
Membangun backend **Pelajarin.ai** versi tahap pertama sebagai acuan kerja tim Backend dan Frontend. Aplikasi ini membantu pengguna mengelola proses belajar lewat **akun personal, pengelompokan mata pelajaran, catatan belajar, kuis, dan flashcard**.

**Tujuan Tahap Pertama:**
- Menyediakan alur *end-to-end* tanpa integrasi pembayaran: **Register/Login → Kelola Mata Pelajaran → Buat & Kelola Catatan → Kerjakan Kuis & Flashcard**.
- Menyediakan rancangan database **MySQL**, kontrak REST API, serta kriteria selesai yang jelas dan dapat diuji melalui **Bruno**.

---

## 2. Ruang Lingkup (Scope)

### A. Tahap Pertama (In-Scope — 5 Fitur Utama)
1. **Akun:** Register, Login (JWT), Logout, melihat profil sendiri, dan memperbarui nama profil.
2. **Mata Pelajaran:** CRUD mata pelajaran milik pengguna (tambah, daftar dengan pencarian & pagination, detail berisi catatan terkait, edit nama, hapus).
3. **Catatan:** CRUD catatan belajar milik pengguna (opsional terhubung ke mata pelajaran), input teks manual atau unggah dokumen sederhana (opsional), pencarian, filter mata pelajaran, serta urutan terbaru.
4. **Kuis:** Membuat kuis pilihan ganda yang terhubung ke catatan, melihat daftar kuis dan soal, mengirim jawaban untuk dihitung skornya serta melihat pembahasan, riwayat percobaan, dan menghapus kuis.
5. **Flashcard:** CRUD flashcard yang terhubung ke catatan (sisi depan & sisi belakang), serta penandaan sudah direview beserta jadwal review berikutnya (`next_review_at`).

### B. Tahap Berikutnya (Out-of-Scope Tahap Pertama)
Fitur hasil eksplorasi web yang **belum** dikerjakan pada tahap pertama dan dipindahkan ke fase selanjutnya:
- **Onboarding & Personalisasi Belajar** (pilihan tujuan belajar, metode belajar, flag `is_onboarded`, serta 3 pengaturan bahasa terpisah: tampilan, generasi AI, dan speech-to-text).
- **Dashboard Analitik & Gamifikasi / Streaks** (target XP harian, level & gelar sampai Lv 50, streak harian, pelindung streak, log aktivitas `Sen`–`Min`, dan liga/peringkat mingguan).
- **Prediksi Soal Ujian (Exams)** (unggah berkas soal `PDF`/gambar hingga 3 berkas, proses analisis AI *asynchronous*, label tingkat kesulitan, acak soal).
- **Sistem Kuota, Paket Freemium & Pembayaran** (`plan_type` free/pro, `user_quotas` dengan jadwal reset, penguncian bab/soal/kunci jawaban, dan **Upgrade/Tingkatkan Pro**).
- **Integrasi AI Lanjutan & Course Multi-Bab** (obrolan **Pai**, generasi silabus/bab otomatis via *background worker*, serta ringkasan otomatis via LLM API).
- **Sumber Media Berat & Fitur Kolaborasi** (sumber **YouTube/Audio/Video**, **Podcast**, **Mindmap** interaktif, **Papan**, **MABAR**, **Jadi Kreator**, **Chat AI** khusus Pro).
- **Autentikasi Lanjutan** (OAuth Google/Discord, lupa password, dan subdomain `auth.` terpisah).
- **Fitur Sisi Frontend** (widget timer Pomodoro `25:00`, *Mode Gelap*, *Bantuan*, *Coba tampilan baru*).

---

## 3. Alur Pengguna (Tahap Pertama)
1. Pengguna mendaftar (**Register**) lalu masuk (**Login**) untuk mendapatkan JWT token.
2. Pengguna membuat folder **Mata Pelajaran** (contoh: *Matematika*, *Pemrograman Go*).
3. Pengguna membuat **Catatan** baru (dapat dikaitkan ke mata pelajaran tertentu atau tanpa mata pelajaran).
4. Dari sebuah catatan, pengguna membuat/menambahkan **Kuis** (pilihan ganda) dan **Flashcard** (tanya–jawab).
5. Pengguna mengerjakan kuis untuk mendapatkan skor dan pembahasan, lalu mengulas flashcard untuk mencatat waktu review.
6. Pengguna dapat keluar (**Logout**) dari akunnya.

---

## 4. Kriteria Selesai (Acceptance Criteria) per Fitur

### 1) Akun
- [ ] User dapat register dengan `name`, `email`, dan `password`; validasi menolak email duplikat (`409 Conflict`), format email tidak valid, atau password kurang dari 8 karakter (`400 Bad Request`).
- [ ] Password disimpan di database MySQL dalam bentuk hash `bcrypt` (bukan teks biasa) dan tidak pernah dikirim balik di response JSON.
- [ ] User dapat login dengan kredensial valid dan menerima JWT `access_token`; kredensial salah mengembalikan `401 Unauthorized`.
- [ ] `GET /api/v1/auth/me` mengembalikan data user aktif bila token valid, dan `401 Unauthorized` bila token tidak ada/kedaluwarsa.
- [ ] `PATCH /api/v1/auth/me` dapat memperbarui `name` (dan `avatar_url` opsional) milik user yang sedang login.
- [ ] `POST /api/v1/auth/logout` mengembalikan `200 OK` (pada tahap pertama bersifat stateless; client menghapus token).
- [ ] Semua endpoint akun sudah memiliki request tersimpan di koleksi Bruno dan teruji untuk skenario sukses maupun gagal.

### 2) Mata Pelajaran
- [ ] User yang sudah login dapat menambah mata pelajaran baru (`name` wajib diisi, tidak boleh kosong/hanya spasi).
- [ ] User dapat melihat daftar mata pelajaran miliknya sendiri saja, mendukung query pencarian (`search`) dan pagination (`page`, `limit`).
- [ ] User dapat melihat detail satu mata pelajaran beserta daftar catatan yang terhubung dengannya.
- [ ] User dapat mengubah nama dan menghapus mata pelajaran miliknya sendiri.
- [ ] Menghapus mata pelajaran **tidak** menghapus catatan terkait (`notes.subject_id` otomatis menjadi `NULL`).
- [ ] Akses ke mata pelajaran milik user lain ditolak (`403 Forbidden` atau `404 Not Found`).

### 3) Catatan
- [ ] User dapat membuat catatan baru dengan `title` wajib, `content` wajib (atau dokumen pendukung opsional), `summary` opsional, dan `subject_id` opsional.
- [ ] Jika `subject_id` dikirim, sistem memvalidasi bahwa mata pelajaran tersebut ada dan milik user yang bersangkutan (`400`/`404` jika tidak valid).
- [ ] User dapat melihat daftar catatan miliknya dengan dukungan `search` (berdasarkan judul), filter `subject_id`, urutan `sort=latest|oldest`, dan pagination.
- [ ] User dapat melihat detail, mengedit, dan menghapus catatan miliknya sendiri.
- [ ] Menghapus catatan otomatis menghapus kuis dan flashcard yang berada di bawah catatan tersebut (`ON DELETE CASCADE`).
- [ ] Akses ke catatan milik user lain ditolak (`403 Forbidden` atau `404 Not Found`).

### 4) Kuis
- [ ] User dapat membuat kuis di bawah catatan miliknya dengan minimal 1 soal pilihan ganda (`question_text`, `options`, `correct_answer`, dan `explanation` opsional).
- [ ] Sistem memvalidasi bahwa `correct_answer` termasuk salah satu key pilihan pada `options`.
- [ ] User dapat melihat daftar kuis pada suatu catatan (`GET /api/v1/notes/:id/quizzes`).
- [ ] Saat mengambil detail kuis untuk dikerjakan (`GET /api/v1/quizzes/:id`), response **tidak** menyertakan `correct_answer` maupun `explanation`.
- [ ] Saat mengirim jawaban (`POST /api/v1/quizzes/:id/submit`), sistem menghitung jumlah benar dan skor (0–100), menyimpan hasil ke tabel `quiz_attempts`, lalu mengembalikan skor beserta kunci jawaban dan pembahasan per soal.
- [ ] User dapat melihat riwayat percobaan kuis (`GET /api/v1/quizzes/:id/attempts`) dan menghapus kuis miliknya sendiri.
- [ ] Akses ke kuis milik user lain atau catatan milik user lain ditolak.

### 5) Flashcard
- [ ] User dapat membuat flashcard di bawah catatan miliknya dengan `front_text` dan `back_text` wajib diisi.
- [ ] User dapat melihat seluruh daftar flashcard pada suatu catatan (`GET /api/v1/notes/:id/flashcards`).
- [ ] User dapat mengedit (`front_text`, `back_text`) dan menghapus flashcard miliknya sendiri.
- [ ] User dapat menandai flashcard telah direview (`POST /api/v1/flashcards/:id/review`) sehingga `last_reviewed_at` dan `next_review_at` diperbarui di MySQL.
- [ ] Akses ke flashcard milik user lain ditolak.

---

## 5. Rancangan Database (MySQL)

Konfigurasi umum: engine **InnoDB**, charset **`utf8mb4`**, collation **`utf8mb4_unicode_ci`**.

| Tabel | Kolom Utama | Relasi & Catatan |
| :--- | :--- | :--- |
| `users` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `name` (`VARCHAR(100)`), `email` (`VARCHAR(150) UNIQUE`), `password_hash` (`VARCHAR(255)`), `avatar_url` (`VARCHAR(255) NULL`), `created_at` (`DATETIME`), `updated_at` (`DATETIME`) | Data akun pengguna |
| `subjects` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `user_id` (`BIGINT UNSIGNED FK`), `name` (`VARCHAR(100)`), `created_at` (`DATETIME`), `updated_at` (`DATETIME`) | FK ke `users.id` (`ON DELETE CASCADE`); index pada `user_id` |
| `notes` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `user_id` (`BIGINT UNSIGNED FK`), `subject_id` (`BIGINT UNSIGNED FK NULL`), `title` (`VARCHAR(200)`), `content` (`LONGTEXT`), `summary` (`TEXT NULL`), `source_type` (`ENUM('manual','document') DEFAULT 'manual'`), `source_file_name` (`VARCHAR(255) NULL`), `created_at` (`DATETIME`), `updated_at` (`DATETIME`) | FK ke `users.id` (`ON DELETE CASCADE`); FK ke `subjects.id` (`ON DELETE SET NULL`) |
| `quizzes` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `note_id` (`BIGINT UNSIGNED FK`), `user_id` (`BIGINT UNSIGNED FK`), `title` (`VARCHAR(200)`), `created_at` (`DATETIME`), `updated_at` (`DATETIME`) | FK ke `notes.id` (`ON DELETE CASCADE`); FK ke `users.id` (`ON DELETE CASCADE`) |
| `quiz_questions` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `quiz_id` (`BIGINT UNSIGNED FK`), `order_index` (`INT`), `question_text` (`TEXT`), `options_json` (`JSON`), `correct_answer` (`VARCHAR(10)`), `explanation` (`TEXT NULL`) | FK ke `quizzes.id` (`ON DELETE CASCADE`) |
| `quiz_attempts` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `quiz_id` (`BIGINT UNSIGNED FK`), `user_id` (`BIGINT UNSIGNED FK`), `correct_count` (`INT`), `total_questions` (`INT`), `score` (`INT`), `answers_json` (`JSON`), `submitted_at` (`DATETIME`) | FK ke `quizzes.id` (`ON DELETE CASCADE`); FK ke `users.id` (`ON DELETE CASCADE`) |
| `flashcards` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `note_id` (`BIGINT UNSIGNED FK`), `user_id` (`BIGINT UNSIGNED FK`), `front_text` (`TEXT`), `back_text` (`TEXT`), `last_reviewed_at` (`DATETIME NULL`), `next_review_at` (`DATETIME NULL`), `created_at` (`DATETIME`), `updated_at` (`DATETIME`) | FK ke `notes.id` (`ON DELETE CASCADE`); FK ke `users.id` (`ON DELETE CASCADE`) |

---

## 6. Rancangan API Endpoint (Tahap Pertama)

### Standar Format Response
**Sukses:**
```json
{
  "success": true,
  "message": "Pesan deskriptif",
  "data": {}
}
```
**Error:**
```json
{
  "success": false,
  "message": "Pesan error yang jelas",
  "errors": null
}
```

### System
| Method | Endpoint | Auth | Fungsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/health` | Public | Cek status server API *(sudah aktif pada branch setup)* |

### 1) Akun
| Method | Endpoint | Auth | Fungsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/register` | Public | Daftar akun baru |
| `POST` | `/api/v1/auth/login` | Public | Login & dapatkan JWT token |
| `POST` | `/api/v1/auth/logout` | Bearer | Logout (stateless tahap pertama) |
| `GET` | `/api/v1/auth/me` | Bearer | Ambil profil user saat ini |
| `PATCH` | `/api/v1/auth/me` | Bearer | Update `name` / `avatar_url` profil user |

### 2) Mata Pelajaran
| Method | Endpoint | Auth | Fungsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/subjects` | Bearer | Daftar mata pelajaran milik user (`?search=&page=&limit=`) |
| `POST` | `/api/v1/subjects` | Bearer | Tambah mata pelajaran baru |
| `GET` | `/api/v1/subjects/:id` | Bearer | Detail mata pelajaran beserta daftar catatan di dalamnya |
| `PUT` | `/api/v1/subjects/:id` | Bearer | Ubah nama mata pelajaran |
| `DELETE` | `/api/v1/subjects/:id` | Bearer | Hapus mata pelajaran (`notes.subject_id` jadi `NULL`) |

### 3) Catatan
| Method | Endpoint | Auth | Fungsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/notes` | Bearer | Daftar catatan milik user (`?search=&subject_id=&sort=latest&page=&limit=`) |
| `POST` | `/api/v1/notes` | Bearer | Buat catatan baru |
| `GET` | `/api/v1/notes/:id` | Bearer | Detail catatan |
| `PUT` | `/api/v1/notes/:id` | Bearer | Edit catatan |
| `DELETE` | `/api/v1/notes/:id` | Bearer | Hapus catatan (beserta kuis & flashcard di dalamnya) |

### 4) Kuis
| Method | Endpoint | Auth | Fungsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/notes/:id/quizzes` | Bearer | Buat kuis baru pada catatan tertentu |
| `GET` | `/api/v1/notes/:id/quizzes` | Bearer | Daftar kuis pada catatan tertentu |
| `GET` | `/api/v1/quizzes/:id` | Bearer | Detail kuis & daftar soal (tanpa kunci jawaban/pembahasan) |
| `POST` | `/api/v1/quizzes/:id/submit` | Bearer | Kirim jawaban, hitung skor, simpan riwayat, & tampilkan pembahasan |
| `GET` | `/api/v1/quizzes/:id/attempts` | Bearer | Riwayat percobaan & skor kuis |
| `DELETE` | `/api/v1/quizzes/:id` | Bearer | Hapus kuis |

### 5) Flashcard
| Method | Endpoint | Auth | Fungsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/notes/:id/flashcards` | Bearer | Buat flashcard baru pada catatan tertentu |
| `GET` | `/api/v1/notes/:id/flashcards` | Bearer | Daftar flashcard pada catatan tertentu |
| `PUT` | `/api/v1/flashcards/:id` | Bearer | Edit isi flashcard (`front_text`, `back_text`) |
| `DELETE` | `/api/v1/flashcards/:id` | Bearer | Hapus flashcard |
| `POST` | `/api/v1/flashcards/:id/review` | Bearer | Tandai flashcard sudah direview & perbarui `next_review_at` |

---

## 7. Contoh Kontrak Payload

### A. `POST /api/v1/auth/login`
**Request:**
```json
{
  "email": "habibie@example.com",
  "password": "password123"
}
```
**Response (`200 OK`):**
```json
{
  "success": true,
  "message": "Login berhasil",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {
      "id": 1,
      "name": "Habibie",
      "email": "habibie@example.com",
      "avatar_url": null
    }
  }
}
```

### B. `POST /api/v1/notes/:id/quizzes`
**Request:**
```json
{
  "title": "Kuis Dasar Go",
  "questions": [
    {
      "question_text": "Perintah untuk inisialisasi modul Go adalah?",
      "options": [
        { "key": "A", "text": "go start" },
        { "key": "B", "text": "go mod init" },
        { "key": "C", "text": "go init" },
        { "key": "D", "text": "go create" }
      ],
      "correct_answer": "B",
      "explanation": "go mod init membuat file go.mod untuk mengelola dependensi modul."
    }
  ]
}
```

### C. `POST /api/v1/quizzes/:id/submit`
**Request:**
```json
{
  "answers": [
    { "question_id": 1, "selected_answer": "B" }
  ]
}
```
**Response (`200 OK`):**
```json
{
  "success": true,
  "message": "Kuis berhasil dinilai",
  "data": {
    "attempt_id": 10,
    "score": 100,
    "correct_count": 1,
    "total_questions": 1,
    "results": [
      {
        "question_id": 1,
        "selected_answer": "B",
        "correct_answer": "B",
        "is_correct": true,
        "explanation": "go mod init membuat file go.mod untuk mengelola dependensi modul."
      }
    ]
  }
}
```

---

## 8. Kebutuhan Non-Fungsional (NFR)
- **Keamanan:** Hash password dengan `bcrypt`, autentikasi memakai JWT (masa berlaku token dikonfigurasi lewat `.env`, misalnya `24 jam`), serta pembatasan kepemilikan data di setiap endpoint privat.
- **Konfigurasi Database:** Koneksi MySQL dikonfigurasi melalui `.env` (`DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`) dan tidak disimpan di repository.
- **Validasi Input:** Memvalidasi format email, panjang password, field wajib, tipe data JSON, serta kepemilikan foreign key (`subject_id`, `note_id`).
- **CORS:** Mengaktifkan middleware CORS untuk kebutuhan integrasi Frontend lokal dan *staging*.
- **Konsistensi Kode & Error Handling:** Menggunakan HTTP status code standar (`200`, `201`, `400`, `401`, `403`, `404`, `409`, `500`) dan format JSON seragam.

---

## 9. Standar Kolaborasi & Pengumpulan
- **Git Workflow:** Branch integrasi utama adalah `staging`. Setiap tugas dikerjakan pada branch terpisah dari `staging` (dokumen ini di branch `docs/prd`, implementasi nanti misalnya `feat/auth`, `feat/subjects`, `feat/notes`, `feat/quizzes`, `feat/flashcards`).
- **Pull Request:** PR `docs/prd` → `staging` dengan reviewer **Rifqi** dan **mentor (@Ahmad)**. Semua komentar review wajib dijawab atau diperbaiki sebelum merge ke `staging`.
- **Testing API:** Seluruh endpoint didokumentasikan dan diuji menggunakan koleksi **Bruno** dengan environment variable `base_url` dan `token`.

---

## 10. Poin Konfirmasi untuk Review PR
1. Konfirmasi penggunaan driver MySQL di Go (**GORM** + `gorm.io/driver/mysql` atau SQL murni via `go-sql-driver/mysql`) serta alat migrasi database.
2. Konfirmasi apakah input **Catatan** pada tahap pertama cukup teks manual saja, atau perlu langsung menyertakan upload dokumen (`PDF`).
3. Konfirmasi apakah **Kuis** dan **Flashcard** pada tahap pertama dibuat lewat input manual terlebih dahulu sebelum masuk ke integrasi AI di tahap berikutnya.