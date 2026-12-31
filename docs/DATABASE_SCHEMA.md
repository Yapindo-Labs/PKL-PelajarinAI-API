# Skema Database — Pelajarin AI (Tahap Pertama)

**Engine:** MySQL (InnoDB)  
**Charset / Collation:** `utf8mb4` / `utf8mb4_unicode_ci`  
**Acuan:** `docs/PRD.md` (5 fitur tahap pertama)  
**File Migrasi:** `migrations/001_init_schema.up.sql` dan `migrations/001_init_schema.down.sql`

---

## 1. Diagram Relasi Antar Tabel (ERD)

```mermaid
erDiagram
    users ||--o{ subjects : "memiliki (CASCADE)"
    users ||--o{ notes : "memiliki (CASCADE)"
    users ||--o{ quizzes : "membuat (CASCADE)"
    users ||--o{ quiz_attempts : "mengerjakan (CASCADE)"
    users ||--o{ flashcards : "membuat (CASCADE)"
    subjects |o--o{ notes : "mengelompokkan (SET NULL)"
    notes ||--o{ quizzes : "memiliki (CASCADE)"
    notes ||--o{ flashcards : "memiliki (CASCADE)"
    quizzes ||--o{ quiz_questions : "berisi (CASCADE)"
    quizzes ||--o{ quiz_attempts : "memiliki riwayat (CASCADE)"

    users {
        BIGINT id PK
        VARCHAR name
        VARCHAR email UK
        VARCHAR password_hash
        VARCHAR avatar_url
        DATETIME created_at
        DATETIME updated_at
    }

    subjects {
        BIGINT id PK
        BIGINT user_id FK
        VARCHAR name
        DATETIME created_at
        DATETIME updated_at
    }

    notes {
        BIGINT id PK
        BIGINT user_id FK
        BIGINT subject_id FK
        VARCHAR title
        LONGTEXT content
        TEXT summary
        DATETIME created_at
        DATETIME updated_at
    }

    quizzes {
        BIGINT id PK
        BIGINT note_id FK
        BIGINT user_id FK
        VARCHAR title
        DATETIME created_at
        DATETIME updated_at
    }

    quiz_questions {
        BIGINT id PK
        BIGINT quiz_id FK
        INT order_index
        TEXT question_text
        JSON options_json
        VARCHAR correct_answer
        TEXT explanation
    }

    quiz_attempts {
        BIGINT id PK
        BIGINT quiz_id FK
        BIGINT user_id FK
        INT correct_count
        INT total_questions
        INT score
        JSON answers_json
        DATETIME submitted_at
    }

    flashcards {
        BIGINT id PK
        BIGINT note_id FK
        BIGINT user_id FK
        TEXT front_text
        TEXT back_text
        INT review_streak
        DATETIME last_reviewed_at
        DATETIME next_review_at
        DATETIME created_at
        DATETIME updated_at
    }
```

---

## 2. Detail Kolom, Foreign Key, dan Data Unik

### 1) `users`
| Kolom | Tipe | Null | Default / Extra | Keterangan |
| :--- | :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | NO | `AUTO_INCREMENT` | Primary Key |
| `name` | `VARCHAR(100)` | NO | — | Nama pengguna |
| `email` | `VARCHAR(150)` | NO | — | **UNIQUE** (`uq_users_email`) |
| `password_hash` | `VARCHAR(255)` | NO | — | Hash `bcrypt` |
| `avatar_url` | `VARCHAR(255)` | YES | `NULL` | URL foto profil (opsional) |
| `created_at` | `DATETIME` | NO | `CURRENT_TIMESTAMP` | Waktu pembuatan (UTC) |
| `updated_at` | `DATETIME` | NO | `CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP` | Waktu pembaruan |

### 2) `subjects`
| Kolom | Tipe | Null | Default / Extra | Keterangan |
| :--- | :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | NO | `AUTO_INCREMENT` | Primary Key |
| `user_id` | `BIGINT UNSIGNED` | NO | — | FK → `users.id` (`ON DELETE CASCADE`) |
| `name` | `VARCHAR(100)` | NO | — | Nama mata pelajaran |
| `created_at` | `DATETIME` | NO | `CURRENT_TIMESTAMP` | Waktu pembuatan |
| `updated_at` | `DATETIME` | NO | `CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP` | Waktu pembaruan |

- **Constraint Unik:** `uq_subjects_user_name (user_id, name)` — satu pengguna tidak bisa membuat dua mata pelajaran bernama sama (mengikuti collation `utf8mb4_unicode_ci`), sementara pengguna berbeda tetap boleh memakai nama yang sama.

### 3) `notes`
| Kolom | Tipe | Null | Default / Extra | Keterangan |
| :--- | :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | NO | `AUTO_INCREMENT` | Primary Key |
| `user_id` | `BIGINT UNSIGNED` | NO | — | FK → `users.id` (`ON DELETE CASCADE`) |
| `subject_id` | `BIGINT UNSIGNED` | YES | `NULL` | FK → `subjects.id` (`ON DELETE SET NULL`) |
| `title` | `VARCHAR(200)` | NO | — | Judul catatan |
| `content` | `LONGTEXT` | NO | — | Isi catatan teks manual (selalu wajib di tahap pertama) |
| `summary` | `TEXT` | YES | `NULL` | Ringkasan singkat (opsional) |
| `created_at` | `DATETIME` | NO | `CURRENT_TIMESTAMP` | Waktu pembuatan |
| `updated_at` | `DATETIME` | NO | `CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP` | Waktu pembaruan |

- **Index:** `idx_notes_user_created_at (user_id, created_at)` untuk daftar & pengurutan terbaru/terlama per pengguna, dan `idx_notes_subject_id (subject_id)` untuk filter berdasarkan mata pelajaran.

### 4) `quizzes`
| Kolom | Tipe | Null | Default / Extra | Keterangan |
| :--- | :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | NO | `AUTO_INCREMENT` | Primary Key |
| `note_id` | `BIGINT UNSIGNED` | NO | — | FK → `notes.id` (`ON DELETE CASCADE`) |
| `user_id` | `BIGINT UNSIGNED` | NO | — | FK → `users.id` (`ON DELETE CASCADE`) |
| `title` | `VARCHAR(200)` | NO | — | Judul kuis |
| `created_at` | `DATETIME` | NO | `CURRENT_TIMESTAMP` | Waktu pembuatan |
| `updated_at` | `DATETIME` | NO | `CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP` | Waktu pembaruan |

- **Index:** `idx_quizzes_note_id (note_id)` dan `idx_quizzes_user_id (user_id)`.

### 5) `quiz_questions`
| Kolom | Tipe | Null | Default / Extra | Keterangan |
| :--- | :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | NO | `AUTO_INCREMENT` | Primary Key |
| `quiz_id` | `BIGINT UNSIGNED` | NO | — | FK → `quizzes.id` (`ON DELETE CASCADE`) |
| `order_index` | `INT UNSIGNED` | NO | — | Nomor urutan soal di dalam kuis |
| `question_text` | `TEXT` | NO | — | Teks pertanyaan |
| `options_json` | `JSON` | NO | — | Daftar pilihan jawaban (`[{"key":"A","text":"..."}]`) |
| `correct_answer` | `VARCHAR(10)` | NO | — | Key jawaban benar (misal `"A"`, `"B"`, `"C"`, `"D"`) |
| `explanation` | `TEXT` | YES | `NULL` | Pembahasan jawaban (opsional) |

- **Constraint Unik:** `uq_quiz_questions_quiz_order (quiz_id, order_index)` — tidak boleh ada dua soal di kuis yang sama dengan nomor urutan kembar.

### 6) `quiz_attempts`
| Kolom | Tipe | Null | Default / Extra | Keterangan |
| :--- | :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | NO | `AUTO_INCREMENT` | Primary Key |
| `quiz_id` | `BIGINT UNSIGNED` | NO | — | FK → `quizzes.id` (`ON DELETE CASCADE`) |
| `user_id` | `BIGINT UNSIGNED` | NO | — | FK → `users.id` (`ON DELETE CASCADE`) |
| `correct_count` | `INT UNSIGNED` | NO | `0` | Jumlah jawaban benar |
| `total_questions` | `INT UNSIGNED` | NO | — | Total seluruh soal di kuis saat dinilai |
| `score` | `INT UNSIGNED` | NO | `0` | Skor akhir (`ROUND((correct_count / total_questions) * 100)`) |
| `answers_json` | `JSON` | NO | — | Detail jawaban user dan hasil penilaian per soal |
| `submitted_at` | `DATETIME` | NO | `CURRENT_TIMESTAMP` | Waktu pengumpulan jawaban |

- **Index:** `idx_quiz_attempts_quiz_id (quiz_id)` dan `idx_quiz_attempts_user_id (user_id)`.

### 7) `flashcards`
| Kolom | Tipe | Null | Default / Extra | Keterangan |
| :--- | :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | NO | `AUTO_INCREMENT` | Primary Key |
| `note_id` | `BIGINT UNSIGNED` | NO | — | FK → `notes.id` (`ON DELETE CASCADE`) |
| `user_id` | `BIGINT UNSIGNED` | NO | — | FK → `users.id` (`ON DELETE CASCADE`) |
| `front_text` | `TEXT` | NO | — | Sisi depan (pertanyaan / istilah) |
| `back_text` | `TEXT` | NO | — | Sisi belakang (jawaban / definisi) |
| `review_streak` | `INT UNSIGNED` | NO | `0` | Penghitung jawaban `remember` berturut-turut untuk menentukan interval review |
| `last_reviewed_at` | `DATETIME` | YES | `NULL` | Waktu review terakhir (UTC) |
| `next_review_at` | `DATETIME` | YES | `NULL` | Jadwal review berikutnya (`+10 menit` / `+1` / `+3` / `+7` / `+14 hari`) |
| `created_at` | `DATETIME` | NO | `CURRENT_TIMESTAMP` | Waktu pembuatan |
| `updated_at` | `DATETIME` | NO | `CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP` | Waktu pembaruan |

- **Index:** `idx_flashcards_note_id (note_id)` dan `idx_flashcards_user_next_review (user_id, next_review_at)`.

---

## 3. Aturan Saat Data Induk Dihapus

| Data yang Dihapus | Dampak ke Data Terkait | Mekanisme Foreign Key |
| :--- | :--- | :--- |
| **Mata Pelajaran (`subjects`)** | **Catatan tidak ikut terhapus.** Catatan dilepas dari mata pelajaran sehingga `notes.subject_id` otomatis berubah menjadi `NULL` (tetap bisa diakses di daftar semua catatan milik user). | `ON DELETE SET NULL` |
| **Catatan (`notes`)** | Kuis (`quizzes`) dan flashcard (`flashcards`) di bawah catatan tersebut ikut terhapus (beserta `quiz_questions` dan `quiz_attempts`). | `ON DELETE CASCADE` |
| **Kuis (`quizzes`)** | Semua soal (`quiz_questions`) dan riwayat percobaan (`quiz_attempts`) ikut terhapus. | `ON DELETE CASCADE` |
| **Akun (`users`)** | Seluruh mata pelajaran, catatan, kuis, soal, riwayat percobaan, dan flashcard milik pengguna ikut terhapus. | `ON DELETE CASCADE` |

---

## 4. Keterkaitan Setiap Tabel dengan Fitur PRD Tahap Pertama

| Tabel | Fitur di PRD Tahap Pertama |
| :--- | :--- |
| `users` | **1) Akun** (`register`, `login`, `me`, update profil) |
| `subjects` | **2) Mata Pelajaran** (CRUD folder mata pelajaran) |
| `notes` | **3) Catatan** (CRUD catatan teks manual, filter mata pelajaran, pencarian, urutan) |
| `quizzes` | **4) Kuis** (header kuis yang terhubung ke catatan) |
| `quiz_questions` | **4) Kuis** (daftar soal pilihan ganda, opsi, kunci jawaban, pembahasan) |
| `quiz_attempts` | **4) Kuis** (riwayat pengerjaan dan skor pengguna) |
| `flashcards` | **5) Flashcard** (CRUD kartu & penjadwalan review dengan `review_streak` dan `next_review_at`) |

*(Fitur tahap berikutnya seperti unggah dokumen/`source_type`/`source_file_name`, streak harian, kuota, dan AI belum dimasukkan ke skema ini.)*