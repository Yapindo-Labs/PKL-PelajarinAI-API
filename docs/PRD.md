# PRD: Pelajarin AI (Backend — Tahap Pertama)

**Repository:** `Yapindo-Labs/PKL-PelajarinAI-API`  
**Lokasi Dokumen:** `docs/PRD.md`  
**Tech Stack:** Go (Golang), Gin Web Framework, MySQL (`database/sql` + `go-sql-driver/mysql`), REST API, JWT Authentication  
**Versi:** v3.1 (Hasil Review PR Tahap Pertama)  
**Status:** Revised (Ready for Re-review)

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
3. **Catatan:** CRUD catatan belajar milik pengguna berbasis teks manual (opsional terhubung ke mata pelajaran), pencarian, filter mata pelajaran, serta urutan terbaru/terlama.
4. **Kuis:** Membuat kuis pilihan ganda secara manual yang terhubung ke catatan, melihat daftar kuis dan soal, mengirim jawaban untuk dihitung skornya serta melihat pembahasan, riwayat percobaan, dan menghapus kuis.
5. **Flashcard:** CRUD flashcard secara manual yang terhubung ke catatan (sisi depan & sisi belakang), serta penandaan hasil review (`remember`/`forgot`) untuk menjadwalkan `next_review_at` menggunakan `review_streak`.

### B. Tahap Berikutnya (Out-of-Scope Tahap Pertama)
Fitur hasil eksplorasi web maupun pengembangan lanjutan yang **belum** dikerjakan pada tahap pertama:
- **Unggah Dokumen pada Catatan** (unggah file `PDF`/dokumen pendukung, termasuk kolom `source_type` dan `source_file_name` pada tabel `notes`).
- **Onboarding & Personalisasi Belajar** (pilihan tujuan belajar, metode belajar, flag `is_onboarded`, serta 3 pengaturan bahasa terpisah: tampilan, generasi AI, dan speech-to-text).
- **Dashboard Analitik & Gamifikasi / Streaks** (target XP harian, level & gelar sampai Lv 50, streak harian, pelindung streak, log aktivitas `Sen`–`Min`, dan liga/peringkat mingguan).
- **Prediksi Soal Ujian (Exams)** (unggah berkas soal `PDF`/gambar hingga 3 berkas, proses analisis AI *asynchronous*, label tingkat kesulitan, acak soal).
- **Sistem Kuota, Paket Freemium & Pembayaran** (`plan_type` free/pro, `user_quotas` dengan jadwal reset, penguncian bab/soal/kunci jawaban, dan **Upgrade/Tingkatkan Pro**).
- **Integrasi AI Lanjutan & Course Multi-Bab** (obrolan **Pai**, generasi catatan/kuis/flashcard/silabus otomatis via LLM API & *background worker*).
- **Sumber Media Berat & Fitur Kolaborasi** (sumber **YouTube/Audio/Video**, **Podcast**, **Mindmap** interaktif, **Papan**, **MABAR**, **Jadi Kreator**, **Chat AI** khusus Pro).
- **Autentikasi & Keamanan Lanjutan** (OAuth Google/Discord, lupa password, subdomain `auth.` terpisah, *rate limiting* login/register, serta *token blacklist*/refresh token untuk pencabutan sesi logout).
- **Fitur Sisi Frontend** (widget timer Pomodoro `25:00`, *Mode Gelap*, *Coba tampilan baru*, *Bantuan*).

---

## 3. Alur Pengguna (Tahap Pertama)
1. Pengguna mendaftar (**Register**) lalu masuk (**Login**) untuk mendapatkan JWT token.
2. Pengguna membuat folder **Mata Pelajaran** (contoh: *Matematika*, *Pemrograman Go*).
3. Pengguna membuat **Catatan** baru berbasis teks manual (dapat dikaitkan ke mata pelajaran tertentu atau tanpa mata pelajaran).
4. Dari sebuah catatan, pengguna menambahkan **Kuis** (pilihan ganda) dan **Flashcard** (tanya–jawab) secara manual.
5. Pengguna mengerjakan kuis untuk mendapatkan skor dan pembahasan, lalu mengulas flashcard dengan memilih hasil **ingat** (`remember`) atau **lupa** (`forgot`) untuk memperbarui jadwal review berikutnya.
6. Pengguna dapat keluar (**Logout**) dari akunnya.

---

## 4. Kriteria Selesai (Acceptance Criteria) per Fitur

### 1) Akun
- [ ] User dapat register dengan `name`, `email`, dan `password`; validasi menolak email duplikat (`409 Conflict`), format email tidak valid, atau password kurang dari 8 karakter (`400 Bad Request`).
- [ ] Password disimpan di database MySQL dalam bentuk hash `bcrypt` (bukan teks biasa) dan tidak pernah dikirim balik di response JSON.
- [ ] User dapat login dengan kredensial valid dan menerima JWT `access_token`; kredensial salah mengembalikan `401 Unauthorized`.
- [ ] `GET /api/v1/auth/me` mengembalikan data user aktif bila token valid, dan `401 Unauthorized` bila token tidak ada/tidak valid/kedaluwarsa.
- [ ] `PATCH /api/v1/auth/me` dapat memperbarui `name` (dan `avatar_url` opsional) milik user yang sedang login.
- [ ] `POST /api/v1/auth/logout` mengembalikan `200 OK` (pada tahap pertama bersifat stateless; client menghapus token).
- [ ] Semua endpoint akun sudah memiliki request tersimpan di koleksi Bruno dan teruji untuk skenario sukses maupun gagal.

### 2) Mata Pelajaran
- [ ] User yang sudah login dapat menambah mata pelajaran baru (`name` wajib diisi, tidak boleh kosong/hanya spasi).
- [ ] User dapat melihat daftar mata pelajaran miliknya sendiri saja, mendukung query pencarian (`search`) dan pagination (`page`, `limit`).
- [ ] User dapat melihat detail satu mata pelajaran beserta daftar catatan yang terhubung dengannya.
- [ ] User dapat mengubah nama dan menghapus mata pelajaran miliknya sendiri.
- [ ] Menghapus mata pelajaran **tidak** menghapus catatan terkait (`notes.subject_id` otomatis menjadi `NULL`).
- [ ] Akses (detail, edit, hapus) ke mata pelajaran yang tidak ada atau milik user lain mengembalikan `404 Not Found`.

### 3) Catatan
- [ ] User dapat membuat catatan baru berbasis teks manual dengan `title` wajib, `content` selalu wajib (tidak boleh kosong/hanya spasi), `summary` opsional, dan `subject_id` opsional.
- [ ] Jika `subject_id` dikirim, sistem memvalidasi bahwa format ID valid (jika tidak valid: `400 Bad Request`) serta mata pelajaran tersebut ada dan milik user yang bersangkutan (jika tidak ada atau milik user lain: `404 Not Found`).
- [ ] User dapat melihat daftar catatan miliknya dengan dukungan `search` (berdasarkan judul), filter `subject_id`, urutan `sort=latest|oldest`, dan pagination.
- [ ] User dapat melihat detail, mengedit, dan menghapus catatan miliknya sendiri.
- [ ] Menghapus catatan otomatis menghapus kuis dan flashcard yang berada di bawah catatan tersebut (`ON DELETE CASCADE`).
- [ ] Akses (detail, edit, hapus) ke catatan yang tidak ada atau milik user lain mengembalikan `404 Not Found`.

### 4) Kuis
- [ ] User dapat membuat kuis di bawah catatan miliknya dengan minimal 1 soal pilihan ganda (`question_text`, `options`, `correct_answer`, dan `explanation` opsional).
- [ ] Sistem memvalidasi bahwa `correct_answer` termasuk salah satu key pilihan pada `options` (`400 Bad Request` jika tidak valid).
- [ ] User dapat melihat daftar kuis pada suatu catatan (`GET /api/v1/notes/:id/quizzes`).
- [ ] Saat mengambil detail kuis untuk dikerjakan (`GET /api/v1/quizzes/:id`), response **tidak** menyertakan `correct_answer` maupun `explanation`.
- [ ] Aturan kirim jawaban (`POST /api/v1/quizzes/:id/submit`):
  - Field `answers` wajib dikirim sebagai array (`null`/hilang mengembalikan `400 Bad Request`; array kosong `[]` tetap diproses dengan skor `0`).
  - **Skor dihitung dari semua soal di kuis (`total_questions`)**, bukan hanya soal yang dijawab: `score = ROUND((correct_count / total_questions) * 100)`.
  - **Soal yang tidak dijawab** diperbolehkan, dianggap **salah** (`selected_answer: null`, `is_correct: false`), dan tetap ditampilkan di `results` beserta `correct_answer` dan `explanation`.
  - **`question_id` dikirim lebih dari satu kali (duplikat)** ditolak dengan `400 Bad Request`.
  - **`question_id` tidak ditemukan atau milik kuis lain** ditolak dengan `400 Bad Request` dan pesan umum (`"question_id tidak valid untuk kuis ini"`), tanpa membocorkan apakah ID tersebut ada di kuis lain.
  - **`selected_answer` tidak termasuk key `options` pada soal tersebut** ditolak dengan `400 Bad Request`.
  - Hasil penilaian disimpan ke tabel `quiz_attempts`, lalu response mengembalikan skor beserta kunci jawaban dan pembahasan per soal.
- [ ] User dapat melihat riwayat percobaan kuis (`GET /api/v1/quizzes/:id/attempts`) dan menghapus kuis miliknya sendiri.
- [ ] Akses ke catatan (`POST`/`GET /notes/:id/quizzes`) atau kuis (`GET`/`DELETE /quizzes/:id`, `POST /quizzes/:id/submit`, `GET /quizzes/:id/attempts`) yang tidak ada atau milik user lain mengembalikan `404 Not Found`.

### 5) Flashcard
- [ ] User dapat membuat flashcard di bawah catatan miliknya dengan `front_text` dan `back_text` wajib diisi (tidak boleh kosong/hanya spasi).
- [ ] User dapat melihat seluruh daftar flashcard pada suatu catatan (`GET /api/v1/notes/:id/flashcards`).
- [ ] User dapat mengedit (`front_text`, `back_text`) dan menghapus flashcard miliknya sendiri.
- [ ] Aturan review flashcard (`POST /api/v1/flashcards/:id/review`):
  - Request body wajib mengirim `result` bernilai `"remember"` (ingat) atau `"forgot"` (lupa); nilai lain atau kosong ditolak dengan `400 Bad Request`.
  - Waktu `last_reviewed_at` diisi waktu saat ini (UTC), lalu `review_streak` dan `next_review_at` diperbarui di MySQL dengan aturan:
    - Jika **`"forgot"`**: `review_streak` di-reset menjadi `0`, `next_review_at` = `last_reviewed_at + 10 menit`.
    - Jika **`"remember"`**: `review_streak` bertambah `+1`, lalu interval mengikuti tabel:
      - `review_streak = 1` → `last_reviewed_at + 1 hari`
      - `review_streak = 2` → `last_reviewed_at + 3 hari`
      - `review_streak = 3` → `last_reviewed_at + 7 hari`
      - `review_streak >= 4` → `last_reviewed_at + 14 hari`
- [ ] Akses ke catatan (`POST`/`GET /notes/:id/flashcards`) atau flashcard (`PUT`/`DELETE /flashcards/:id`, `POST /flashcards/:id/review`) yang tidak ada atau milik user lain mengembalikan `404 Not Found`.

---

## 5. Rancangan Database (MySQL)

Konfigurasi umum: engine **InnoDB**, charset **`utf8mb4`**, collation **`utf8mb4_unicode_ci`**. Skema dikelola melalui file SQL di folder **`migrations/`**.

| Tabel | Kolom Utama | Relasi & Catatan |
| :--- | :--- | :--- |
| `users` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `name` (`VARCHAR(100) NOT NULL`), `email` (`VARCHAR(150) UNIQUE NOT NULL`), `password_hash` (`VARCHAR(255) NOT NULL`), `avatar_url` (`VARCHAR(255) NULL`), `created_at` (`DATETIME`), `updated_at` (`DATETIME`) | Data akun pengguna |
| `subjects` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `user_id` (`BIGINT UNSIGNED FK NOT NULL`), `name` (`VARCHAR(100) NOT NULL`), `created_at` (`DATETIME`), `updated_at` (`DATETIME`) | FK ke `users.id` (`ON DELETE CASCADE`); index pada `user_id` |
| `notes` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `user_id` (`BIGINT UNSIGNED FK NOT NULL`), `subject_id` (`BIGINT UNSIGNED FK NULL`), `title` (`VARCHAR(200) NOT NULL`), `content` (`LONGTEXT NOT NULL`), `summary` (`TEXT NULL`), `created_at` (`DATETIME`), `updated_at` (`DATETIME`) | FK ke `users.id` (`ON DELETE CASCADE`); FK ke `subjects.id` (`ON DELETE SET NULL`); teks manual saja pada tahap pertama |
| `quizzes` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `note_id` (`BIGINT UNSIGNED FK NOT NULL`), `user_id` (`BIGINT UNSIGNED FK NOT NULL`), `title` (`VARCHAR(200) NOT NULL`), `created_at` (`DATETIME`), `updated_at` (`DATETIME`) | FK ke `notes.id` (`ON DELETE CASCADE`); FK ke `users.id` (`ON DELETE CASCADE`) |
| `quiz_questions` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `quiz_id` (`BIGINT UNSIGNED FK NOT NULL`), `order_index` (`INT NOT NULL`), `question_text` (`TEXT NOT NULL`), `options_json` (`JSON NOT NULL`), `correct_answer` (`VARCHAR(10) NOT NULL`), `explanation` (`TEXT NULL`) | FK ke `quizzes.id` (`ON DELETE CASCADE`) |
| `quiz_attempts` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `quiz_id` (`BIGINT UNSIGNED FK NOT NULL`), `user_id` (`BIGINT UNSIGNED FK NOT NULL`), `correct_count` (`INT NOT NULL`), `total_questions` (`INT NOT NULL`), `score` (`INT NOT NULL`), `answers_json` (`JSON NOT NULL`), `submitted_at` (`DATETIME NOT NULL`) | FK ke `quizzes.id` (`ON DELETE CASCADE`); FK ke `users.id` (`ON DELETE CASCADE`) |
| `flashcards` | `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`), `note_id` (`BIGINT UNSIGNED FK NOT NULL`), `user_id` (`BIGINT UNSIGNED FK NOT NULL`), `front_text` (`TEXT NOT NULL`), `back_text` (`TEXT NOT NULL`), `review_streak` (`INT UNSIGNED NOT NULL DEFAULT 0`), `last_reviewed_at` (`DATETIME NULL`), `next_review_at` (`DATETIME NULL`), `created_at` (`DATETIME`), `updated_at` (`DATETIME`) | FK ke `notes.id` (`ON DELETE CASCADE`); FK ke `users.id` (`ON DELETE CASCADE`); `review_streak` diperlukan untuk menghitung interval `next_review_at` |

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
*(Bentuk field `meta` untuk endpoint yang menggunakan pagination akan disepakati pada task **PA-4**.)*

### System
| Method | Endpoint | Auth | Fungsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/health` | Public | Cek status server API |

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
| `POST` | `/api/v1/notes` | Bearer | Buat catatan baru (teks manual) |
| `GET` | `/api/v1/notes/:id` | Bearer | Detail catatan |
| `PUT` | `/api/v1/notes/:id` | Bearer | Edit catatan |
| `DELETE` | `/api/v1/notes/:id` | Bearer | Hapus catatan (beserta kuis & flashcard di dalamnya) |

### 4) Kuis
| Method | Endpoint | Auth | Fungsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/notes/:id/quizzes` | Bearer | Buat kuis baru pada catatan tertentu |
| `GET` | `/api/v1/notes/:id/quizzes` | Bearer | Daftar kuis pada catatan tertentu |
| `GET` | `/api/v1/quizzes/:id` | Bearer | Detail kuis & daftar soal (tanpa kunci jawaban/pembahasan) |
| `POST` | `/api/v1/quizzes/:id/submit` | Bearer | Kirim jawaban, hitung skor dari seluruh soal, simpan riwayat, & tampilkan pembahasan |
| `GET` | `/api/v1/quizzes/:id/attempts` | Bearer | Riwayat percobaan & skor kuis |
| `DELETE` | `/api/v1/quizzes/:id` | Bearer | Hapus kuis |

### 5) Flashcard
| Method | Endpoint | Auth | Fungsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/notes/:id/flashcards` | Bearer | Buat flashcard baru pada catatan tertentu |
| `GET` | `/api/v1/notes/:id/flashcards` | Bearer | Daftar flashcard pada catatan tertentu |
| `PUT` | `/api/v1/flashcards/:id` | Bearer | Edit isi flashcard (`front_text`, `back_text`) |
| `DELETE` | `/api/v1/flashcards/:id` | Bearer | Hapus flashcard |
| `POST` | `/api/v1/flashcards/:id/review` | Bearer | Kirim hasil review (`remember`/`forgot`), perbarui `review_streak`, `last_reviewed_at`, & `next_review_at` |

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
    },
    {
      "question_text": "Fungsi titik masuk utama pada program Go adalah?",
      "options": [
        { "key": "A", "text": "start()" },
        { "key": "B", "text": "run()" },
        { "key": "C", "text": "main()" },
        { "key": "D", "text": "init()" }
      ],
      "correct_answer": "C",
      "explanation": "Program executable Go selalu dimulai dari func main() di package main."
    }
  ]
}
```

### C. `POST /api/v1/quizzes/:id/submit`
*(Contoh: dari 2 soal di kuis, user hanya menjawab soal 1.)*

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
    "score": 50,
    "correct_count": 1,
    "total_questions": 2,
    "results": [
      {
        "question_id": 1,
        "selected_answer": "B",
        "correct_answer": "B",
        "is_correct": true,
        "explanation": "go mod init membuat file go.mod untuk mengelola dependensi modul."
      },
      {
        "question_id": 2,
        "selected_answer": null,
        "correct_answer": "C",
        "is_correct": false,
        "explanation": "Program executable Go selalu dimulai dari func main() di package main."
      }
    ]
  }
}
```

### D. `POST /api/v1/flashcards/:id/review`
**Request:**
```json
{
  "result": "remember"
}
```
**Response (`200 OK`):**
```json
{
  "success": true,
  "message": "Review flashcard berhasil disimpan",
  "data": {
    "id": 5,
    "result": "remember",
    "review_streak": 1,
    "last_reviewed_at": "2026-12-28T03:00:00Z",
    "next_review_at": "2026-12-29T03:00:00Z"
  }
}
```

---

## 8. Kebutuhan Non-Fungsional (NFR)
- **Keamanan & Pencegahan Enumerasi ID:** Hash password dengan `bcrypt`, autentikasi memakai JWT (masa berlaku token dikonfigurasi lewat `.env`, misalnya `24 jam`), serta pembatasan kepemilikan data di setiap endpoint privat. Akses ke resource yang tidak ada atau milik user lain **selalu mengembalikan `404 Not Found`** (bukan `403 Forbidden`) agar tidak membocorkan keberadaan ID di database.
- **Konfigurasi Database:** Koneksi MySQL menggunakan `database/sql` dan `go-sql-driver/mysql` (tanpa ORM), dikonfigurasi melalui `.env` (`DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`) dan tidak disimpan di repository. Migrasi dijalankan melalui file `.sql` di folder `migrations/`.
- **Validasi Input:** Memvalidasi format email, panjang password, field wajib, tipe data JSON, format ID parameter, serta aturan kepemilikan foreign key (`subject_id`, `note_id`, `quiz_id`).
- **CORS:** Mengaktifkan middleware CORS untuk kebutuhan integrasi Frontend lokal dan *staging*.
- **Konsistensi Kode & Error Handling:** Menggunakan HTTP status code standar (`200`, `201`, `400`, `401`, `404`, `409`, `500`) dan format JSON seragam.

---

## 9. Standar Kolaborasi & Pengumpulan
- **Git Workflow:** Branch integrasi utama adalah `staging`. Setiap tugas dikerjakan pada branch terpisah dari `staging` (dokumen ini di branch `docs/prd`, implementasi nanti misalnya `feat/auth`, `feat/subjects`, `feat/notes`, `feat/quizzes`, `feat/flashcards`).
- **Pull Request:** PR `docs/prd` → `staging` dengan reviewer **Rifqi** dan **mentor (@prana10)**. Semua komentar review wajib dijawab atau diperbaiki sebelum merge ke `staging`.
- **Testing API:** Seluruh endpoint didokumentasikan dan diuji menggunakan koleksi **Bruno** (`Pelajarin-AI-API`) dengan environment variable `base_url` dan `token`.

---

## 10. Keputusan Teknis (Sudah Disepakati)
1. **Driver & Migrasi MySQL:** Menggunakan SQL murni lewat `database/sql` dan `go-sql-driver/mysql` (**tanpa GORM**). Migrasi menggunakan file SQL di folder **`migrations/`** (mengikuti pola di LaporRT).
2. **Input Catatan Tahap Pertama:** Teks manual saja (`content` wajib). Fitur unggah dokumen dipindahkan ke Tahap Berikutnya.
3. **Pembuatan Kuis & Flashcard Tahap Pertama:** Input manual terlebih dahulu; integrasi AI masuk di Tahap Berikutnya.
4. **Pagination `meta`:** Bentuk field `meta` untuk respons pagination (catatan Rifqi) akan dibahas dan disepakati pada task **PA-4**.