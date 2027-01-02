# Kontrak API — Pelajarin AI (Tahap Pertama)

**Repository:** `Yapindo-Labs/PKL-PelajarinAI-API`  
**Acuan:** `docs/PRD.md` (v3.1)  
**Koleksi Bruno:** `docs/bruno/` (27 endpoint)  
**Base URL Lokal:** `http://localhost:8080/api/v1` (variabel environment Bruno: `{{base_url}}`)

---

## 1. Aturan Umum

- **Format Data & Waktu:** `Content-Type: application/json`, seluruh timestamp menggunakan ISO 8601 UTC (contoh: `"2026-12-29T09:20:00Z"`).
- **Autentikasi:** Menggunakan header `Authorization: Bearer {{token}}` untuk seluruh endpoint privat. Variabel `token` disimpan pada `vars:secret` di `docs/bruno/environments/local.bru` sehingga nilainya tidak ikut ter-commit ke repository publik.
- **Amplop Response Standar:**
  - **Sukses:**
    ```json
    {
      "success": true,
      "message": "Pesan deskriptif",
      "data": {}
    }
    ```
  - **Error:**
    ```json
    {
      "success": false,
      "message": "Pesan error yang jelas",
      "errors": null
    }
    ```
    *(Field `errors` bernilai object `{ "nama_field": "pesan error" }` pada error validasi `400`, dan `null` pada error umum.)*
- **Aturan Pagination (`meta`):** Endpoint ber-pagination (`GET /subjects` dan `GET /notes`) menaruh `items` dan `meta` di dalam `data`:
  ```json
  {
    "success": true,
    "message": "Daftar berhasil diambil",
    "data": {
      "items": [],
      "meta": {
        "page": 1,
        "limit": 10,
        "total": 0,
        "total_pages": 0
      }
    }
  }
  ```
  - Nilai default: `page = 1`, `limit = 10`.
  - Batas valid `limit` adalah `1` sampai `100`. Jika `limit < 1` atau `limit > 100`, API mengembalikan `400 Bad Request` dengan pesan `"Parameter limit harus antara 1 sampai 100"`.
- **Kode Status HTTP Utama:** `200 OK`, `201 Created`, `400 Bad Request`, `401 Unauthorized`, `404 Not Found`, `409 Conflict`, `500 Internal Server Error`, `503 Service Unavailable` (khusus DB putus pada `/health`).

---

## 2. Aturan Keamanan & Bisnis Penting

1. **Akses data yang tidak ada atau milik user lain selalu mengembalikan `404 Not Found`** (bukan `403 Forbidden`) dengan pesan umum seperti `"Mata pelajaran tidak ditemukan"`, `"Catatan tidak ditemukan"`, `"Kuis tidak ditemukan"`, atau `"Flashcard tidak ditemukan"` agar tidak membocorkan keberadaan ID milik pengguna lain.
   - Khusus pada `PUT /api/v1/notes/:id` (dan `POST /api/v1/notes`), pesan `404` dibedakan agar jelas: jika catatan tidak ditemukan atau milik user lain balas `"Catatan tidak ditemukan"`; jika `subject_id` tidak ditemukan atau milik user lain balas `"Mata pelajaran tidak ditemukan"`.
2. **Data sensitif tidak pernah dikirim balik:** `password_hash` tidak pernah muncul pada response mana pun.
3. **Kunci jawaban kuis disembunyikan sebelum submit:** `GET /api/v1/quizzes/:id` tidak menyertakan field `correct_answer` maupun `explanation`. Keduanya baru dikembalikan pada `POST /api/v1/quizzes/:id/submit`.
4. **Aturan penilaian kuis (`POST /api/v1/quizzes/:id/submit`):**
   - `answers` wajib berupa array (`null` atau hilang → `400`; array kosong `[]` tetap diproses dengan skor `0`).
   - Skor dihitung dari seluruh soal (`total_questions`): `ROUND((correct_count / total_questions) * 100)`.
   - Soal yang kosong cukup tidak dikirim (di-omit) di array `answers`. Jika tetap dikirim dengan `selected_answer: null`, tetap diterima (bukan error `400`), dianggap tidak dijawab/salah (`selected_answer: null`, `is_correct: false`), dan tetap tampil di `results`.
   - `question_id` duplikat, tidak ditemukan, atau milik kuis lain → `400 Bad Request` dengan pesan umum `"question_id tidak valid untuk kuis ini"` untuk kasus ID tidak valid.
   - `selected_answer` bernilai string yang tidak termasuk key `options` pada soal tersebut (termasuk `""`) → `400 Bad Request`.
5. **Aturan review flashcard (`POST /api/v1/flashcards/:id/review`):**
   - Nilai `result` hanya menerima `"remember"` atau `"forgot"` (nilai lain → `400`).
   - `"forgot"`: `review_streak = 0`, `next_review_at = last_reviewed_at + 10 menit`.
   - `"remember"`: `review_streak += 1`, interval `+1 hari` (streak 1), `+3 hari` (streak 2), `+7 hari` (streak 3), `+14 hari` (streak `>= 4`).
6. **Aturan penghapusan data induk:**
   - Menghapus **mata pelajaran** tidak menghapus catatan terkait (`notes.subject_id` menjadi `null`).
   - Menghapus **catatan** ikut menghapus kuis dan flashcard di bawahnya (`ON DELETE CASCADE`).
   - Menghapus **kuis** ikut menghapus soal (`quiz_questions`) dan riwayat (`quiz_attempts`).
7. **Pembaruan profil bersifat *partial update* (`PATCH /api/v1/auth/me`):**
   - Boleh mengirim `avatar_url` tanpa `name` (atau `name` tanpa `avatar_url`). Field yang tidak dikirim tetap tidak berubah.
   - Jika field `name` tetap dikirim tetapi kosong atau hanya berisi spasi, API mengembalikan `400 Bad Request`.
8. **Batas panjang input registrasi (`POST /api/v1/auth/register`):**
   - `name`: wajib diisi, maksimal **100 karakter**.
   - `email`: wajib diisi, format email valid, maksimal **150 karakter**.
   - `password`: wajib diisi, minimal **8 karakter**, maksimal **72 byte UTF-8** (mengikuti batas input algoritma `bcrypt`). Karakter non-ASCII seperti emoji memakai beberapa byte per karakter (misalnya 30 emoji umum berukuran ~120 byte, sehingga ditolak dengan `400 Bad Request` dan pesan `"Password maksimal 72 byte"`). Untuk validasi di frontend JS/TS, gunakan `new TextEncoder().encode(password).length <= 72` (bukan `.length`).

---

## 3. Daftar Lengkap Endpoint (27 Endpoint)

Contoh lengkap request, response sukses, dan response error per endpoint tersedia di blok `docs` pada masing-masing file `.bru` di `docs/bruno/`.

### `00-health`
| Method | Path | Auth | File Bruno | Status |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/health` | Public | `health-check.bru` | `200`, `503` |

### `01-auth`
| Method | Path | Auth | Catatan | File Bruno | Status |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/register` | Public | Daftar akun baru (`name` maks. 100 karakter, `email` maks. 150 karakter, `password` min. 8 karakter & maks. 72 byte UTF-8) | `register.bru` | `201`, `400`, `409` |
| `POST` | `/api/v1/auth/login` | Public | Mengembalikan `access_token` | `login.bru` | `200`, `400`, `401` |
| `POST` | `/api/v1/auth/logout` | Bearer | Stateless pada tahap pertama | `logout.bru` | `200`, `401` |
| `GET` | `/api/v1/auth/me` | Bearer | Profil user aktif | `get-me.bru` | `200`, `401` |
| `PATCH` | `/api/v1/auth/me` | Bearer | *Partial update* (`avatar_url` boleh tanpa `name`; field yang tidak dikirim tidak berubah; `name` kosong/spasi → `400`) | `update-me.bru` | `200`, `400`, `401` |

### `02-subjects`
| Method | Path | Auth | Query / Catatan | File Bruno | Status |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/subjects` | Bearer | `?search=&page=1&limit=10` (pagination `meta`, `limit` `1–100`) | `list-subjects.bru` | `200`, `400`, `401` |
| `POST` | `/api/v1/subjects` | Bearer | Nama unik per user (`user_id`, `name`) | `create-subject.bru` | `201`, `400`, `401`, `409` |
| `GET` | `/api/v1/subjects/:id` | Bearer | Menyertakan daftar `notes` terkait | `get-subject-detail.bru` | `200`, `400`, `401`, `404` |
| `PUT` | `/api/v1/subjects/:id` | Bearer | Nama unik per user (`user_id`, `name`) | `update-subject.bru` | `200`, `400`, `401`, `404`, `409` |
| `DELETE` | `/api/v1/subjects/:id` | Bearer | Catatan terkait tetap ada (`subject_id: null`) | `delete-subject.bru` | `200`, `400`, `401`, `404` |

### `03-notes`
| Method | Path | Auth | Query / Catatan | File Bruno | Status |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/notes` | Bearer | `?search=&subject_id=&sort=latest\|oldest&page=1&limit=10` (tanpa `content`, `limit` `1–100`) | `list-notes.bru` | `200`, `400`, `401` |
| `POST` | `/api/v1/notes` | Bearer | Teks manual (`content` wajib, `subject_id` & `summary` opsional; `404` `subject_id` → `"Mata pelajaran tidak ditemukan"`) | `create-note.bru` | `201`, `400`, `401`, `404` |
| `GET` | `/api/v1/notes/:id` | Bearer | Termasuk `content` lengkap | `get-note-detail.bru` | `200`, `400`, `401`, `404` |
| `PUT` | `/api/v1/notes/:id` | Bearer | `subject_id` dan `summary` boleh `null`; `404` → `"Catatan tidak ditemukan"` / `"Mata pelajaran tidak ditemukan"` | `update-note.bru` | `200`, `400`, `401`, `404` |
| `DELETE` | `/api/v1/notes/:id` | Bearer | Cascade hapus kuis & flashcard terkait | `delete-note.bru` | `200`, `400`, `401`, `404` |

### `04-quizzes`
| Method | Path | Auth | Catatan | File Bruno | Status |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/notes/:id/quizzes` | Bearer | Min. 1 soal; `order_index` otomatis mulai `1` | `create-quiz.bru` | `201`, `400`, `401`, `404` |
| `GET` | `/api/v1/notes/:id/quizzes` | Bearer | Daftar kuis pada catatan | `list-quizzes.bru` | `200`, `400`, `401`, `404` |
| `GET` | `/api/v1/quizzes/:id` | Bearer | **Tanpa `correct_answer` & `explanation`** | `get-quiz-detail.bru` | `200`, `400`, `401`, `404` |
| `POST` | `/api/v1/quizzes/:id/submit` | Bearer | Mengembalikan `attempt_id`, `score`, `results` lengkap; soal kosong boleh di-omit atau `selected_answer: null` | `submit-quiz.bru` | `200`, `400`, `401`, `404` |
| `GET` | `/api/v1/quizzes/:id/attempts` | Bearer | Riwayat percobaan & skor | `list-quiz-attempts.bru` | `200`, `400`, `401`, `404` |
| `DELETE` | `/api/v1/quizzes/:id` | Bearer | Cascade hapus soal & riwayat | `delete-quiz.bru` | `200`, `400`, `401`, `404` |

### `05-flashcards`
| Method | Path | Auth | Catatan | File Bruno | Status |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/notes/:id/flashcards` | Bearer | `front_text` & `back_text` wajib | `create-flashcard.bru` | `201`, `400`, `401`, `404` |
| `GET` | `/api/v1/notes/:id/flashcards` | Bearer | Daftar flashcard pada catatan | `list-flashcards.bru` | `200`, `400`, `401`, `404` |
| `PUT` | `/api/v1/flashcards/:id` | Bearer | Tidak mereset jadwal review | `update-flashcard.bru` | `200`, `400`, `401`, `404` |
| `DELETE` | `/api/v1/flashcards/:id` | Bearer | Hapus satu flashcard | `delete-flashcard.bru` | `200`, `400`, `401`, `404` |
| `POST` | `/api/v1/flashcards/:id/review` | Bearer | `result`: `"remember"` / `"forgot"` | `review-flashcard.bru` | `200`, `400`, `401`, `404` |

---

## 4. Cara Membuka Koleksi di Bruno

1. Buka aplikasi atau ekstensi **Bruno**.
2. Pilih **Open Collection** → arahkan ke folder `docs/bruno/`.
3. Pilih environment **`local`** (berisi `base_url: http://localhost:8080/api/v1`).
4. Lihat tab **Docs** pada setiap request untuk membaca detail aturan, contoh response sukses, dan seluruh contoh response error.