# Dokumentasi API

Dokumentasi endpoint untuk Noodu Login Service.

## Informasi umum

- Base URL lokal: `http://127.0.0.1:8080`
- Semua path API menggunakan prefix `/api/v1`.
- Request JSON harus memakai header `Content-Type: application/json`.
- Endpoint terproteksi memerlukan header `Authorization: Bearer <access_token>`.
- Token diperoleh dari endpoint register atau login.
- Field JSON yang tidak dikenal ditolak.
- Password tidak pernah dikembalikan pada response.

## Daftar endpoint

| Method | Path | Auth | Fungsi |
|---|---|---|---|
| `GET` | `/healthz` | Tidak | Memeriksa apakah proses service berjalan |
| `GET` | `/readyz` | Tidak | Memeriksa koneksi database |
| `POST` | `/api/v1/auth/register` | Tidak | Membuat akun dan menerbitkan token |
| `POST` | `/api/v1/auth/login` | Tidak | Login dan menerbitkan token |
| `GET` | `/api/v1/auth/me` | Bearer | Membaca akun yang sedang login |
| `PATCH` | `/api/v1/auth/me` | Bearer | Mengubah username dan/atau email |
| `DELETE` | `/api/v1/auth/me` | Bearer | Menghapus akun yang sedang login |
| `DELETE` | `/api/v1/auth/account` | Tidak | Menghapus akun dengan verifikasi email dan password |
| `POST` | `/api/v1/customers/profile` | Bearer | Membuat profil customer dan mengunggah dokumen |
| `GET` | `/api/v1/customers/profile` | Bearer | Membaca profil customer |
| `PATCH` | `/api/v1/customers/profile` | Bearer | Mengubah field profil milik user yang sedang login |
| `PATCH` | `/api/v1/customers/profile/images` | Bearer | Mengubah dokumen gambar profil customer (KTP, selfie, slip gaji) |
| `DELETE` | `/api/v1/customers/profile` | Bearer | Menghapus profil milik user yang sedang login |
| `POST` | `/api/v1/customers/emergency-contacts` | Bearer | Menambah kontak darurat untuk customer yang sudah mengisi profil |
| `GET` | `/api/v1/customers/emergency-contacts` | Bearer | Membaca daftar kontak darurat milik customer |
| `POST` | `/api/v1/audit-logs` | Opsional | Mencatat aktivitas audit log ke tabel api_audit_logs |
| `GET` | `/api/v1/audit-logs` | Bearer | Melihat/mengawasi daftar catatan audit logs |
| `GET` | `/auth/google/login` | Tidak | Mengarahkan browser ke halaman login Google |
| `GET` | `/auth/google/signup` | Tidak | Mengarahkan browser ke halaman pendaftaran (Sign Up) Google |
| `GET` | `/auth/google/callback` | Tidak | Menerima hasil verifikasi dari Google dan menerbitkan token |

`OPTIONS` juga ditangani sebagai CORS preflight dan memberikan response `204 No Content`. Endpoint profil customer didaftarkan oleh service utama.

## Format error

Error API menggunakan format berikut. Nilai `code` dan `message` bergantung pada endpoint dan masalahnya.

```json
{
  "error": {
    "code": "invalid_request",
    "message": "Permintaan tidak valid"
  }
}
```

## Health check

### `GET /healthz`

Memeriksa bahwa proses aplikasi berjalan. Tidak memerlukan request body.

**Response `200 OK`:**

```json
{
  "status": "ok"
}
```

### `GET /readyz`

Memeriksa koneksi ke PostgreSQL. Tidak memerlukan request body.

**Response `200 OK`:**

```json
{
  "status": "ready"
}
```

Jika database belum siap, response `503 Service Unavailable`:

```json
{
  "error": {
    "code": "database_unavailable",
    "message": "Database belum siap"
  }
}
```

## Autentikasi

### `POST /api/v1/auth/register`

Membuat akun baru. Username 3-50 karakter dan hanya boleh berisi huruf, angka, titik, garis bawah, atau tanda hubung. Password harus 12-72 byte.

**Request JSON:**

```json
{
  "username": "alice",
  "email": "alice@example.com",
  "password": "GantiDenganPassword12!"
}
```

**Response `201 Created`:**

```json
{
  "data": {
    "access_token": "<access_token>",
    "token_type": "Bearer",
    "expires_at": "2026-11-14T14:30:00Z",
    "user": {
      "id": 8,
      "username": "alice",
      "email": "alice@example.com"
    }
  }
}
```

Kemungkinan error: `400 Bad Request` (`invalid_request`), `409 Conflict` (`account_exists`), atau `500 Internal Server Error`.

### `POST /api/v1/auth/login`

**Request JSON:**

```json
{
  "email": "alice@example.com",
  "password": "GantiDenganPassword12!"
}
```

**Response `200 OK`:**

```json
{
  "data": {
    "access_token": "<access_token>",
    "token_type": "Bearer",
    "expires_at": "2026-11-14T14:30:00Z",
    "user": {
      "id": 8,
      "username": "alice",
      "email": "alice@example.com"
    }
  }
}
```

Kredensial salah menghasilkan `401 Unauthorized` (`invalid_credentials`). Login dibatasi 10 percobaan per IP per menit; jika melewati batas, response `429 Too Many Requests` (`rate_limited`).

### `GET /api/v1/auth/me`

**Request:** tidak ada body. Sertakan header:

```http
Authorization: Bearer <access_token>
```

**Response `200 OK`:**

```json
{
  "data": {
    "id": 8,
    "username": "alice",
    "email": "alice@example.com"
  }
}
```

### `PATCH /api/v1/auth/me`

Kirim minimal satu field. Field yang tidak dikirim tidak diubah.

**Request JSON:**

```json
{
  "username": "alice_baru",
  "email": "alice-baru@example.com"
}
```

**Response `200 OK`:**

```json
{
  "data": {
    "id": 8,
    "username": "alice_baru",
    "email": "alice-baru@example.com"
  }
}
```

Kemungkinan error: `400 Bad Request` (`invalid_request`, `invalid_username`, atau `invalid_email`), `401 Unauthorized`, atau `409 Conflict` (`account_exists`).

### `DELETE /api/v1/auth/me`

Menghapus permanen akun yang sedang login.

**Request:** tidak ada body. Gunakan header Bearer.

**Response `204 No Content`:** tidak ada response body.

### `DELETE /api/v1/auth/account`

Menghapus akun dengan memverifikasi email dan password. Tidak memerlukan Bearer token; dapat digunakan untuk akun yang sudah soft-deleted.

**Request JSON:**

```json
{
  "email": "alice@example.com",
  "password": "PasswordAkunYangBenar"
}
```

**Response `204 No Content`:** tidak ada response body.

Email atau password yang salah menghasilkan `401 Unauthorized` (`invalid_credentials`). Endpoint dibatasi 10 percobaan per IP per menit (`429 rate_limited`). Penghapusan akun bersifat permanen.

## Profil customer

Endpoint berikut memerlukan Bearer token. `user_id` berasal dari token, bukan dari request.

### `POST /api/v1/customers/profile`

Endpoint ini menerima `multipart/form-data`, bukan JSON, karena request menyertakan tiga file gambar wajib. Di Postman/Thunder Client, pilih **Body > form-data**.

**Field teks:**

| Field | Wajib | Keterangan |
|---|---|---|
| `nik` | Ya | Tepat 16 digit |
| `address` | Tidak | Alamat |
| `date_of_birth` | Tidak | Format `YYYY-MM-DD`, tidak boleh tanggal di masa depan |
| `monthly_income` | Tidak | Angka dan tidak boleh negatif |
| `phone` | Tidak | Nomor telepon |
| `current_address` | Tidak | Alamat saat ini |
| `mother_maiden_name` | Tidak | Nama gadis ibu |
| `occupation` | Tidak | Pekerjaan |
| `place_of_birth` | Tidak | Tempat lahir |
| `account_number` | Tidak | Nomor rekening |
| `account_holder_name` | Tidak | Nama pemilik rekening |

**Field file wajib:** `ktp_image`, `selfie_image`, dan `payslip_image`. Masing-masing harus berupa JPEG atau PNG dan berukuran maksimal 8 MiB.
Nama file yang dikirim ke penyimpanan dibuat otomatis dari username akun dan jenis dokumen, bukan dari nama file lokal: `{username}_ktp`, `{username}_selfie`, dan `{username}_payslip` (contoh: `alice_payslip`).

Contoh gambaran field form-data:

```text
nik                 1234567890123456
address             Jalan Merdeka
date_of_birth       1995-06-15
monthly_income      7500000
phone               081234567890
current_address     Jalan Merdeka No. 10
mother_maiden_name  Siti
occupation          Karyawan
place_of_birth      Bandung
account_number      1234567890
account_holder_name Alice
ktp_image           <file JPEG/PNG>
selfie_image        <file JPEG/PNG>
payslip_image       <file JPEG/PNG>
```

**Response `201 Created` (contoh):**

```json
{
  "data": {
    "id": 14,
    "user_id": 8,
    "nik": "1234567890123456",
    "address": "Jalan Merdeka",
    "date_of_birth": "1995-06-15T00:00:00Z",
    "monthly_income": 7500000,
    "phone": "081234567890",
    "current_address": "Jalan Merdeka No. 10",
    "mother_maiden_name": "Siti",
    "occupation": "Karyawan",
    "place_of_birth": "Bandung",
    "ktp_image_id": "imgbb-ktp-id",
    "ktp_image_url": "https://i.ibb.co/example/ktp.jpg",
    "selfie_image_id": "imgbb-selfie-id",
    "selfie_image_url": "https://i.ibb.co/example/selfie.jpg",
    "payslip_image_id": "imgbb-payslip-id",
    "payslip_image_url": "https://i.ibb.co/example/payslip.jpg",
    "account_number": "1234567890",
    "account_holder_name": "Alice",
    "current_total_debt": null,
    "created_at": "2026-11-14T14:20:00Z"
  }
}
```

Field opsional yang belum diisi dapat bernilai `null`. Kemungkinan error: `400 Bad Request` (`invalid_request`, `invalid_profile`, atau `invalid_image`), `401 Unauthorized`, `409 Conflict` (`profile_exists`), atau `500 Internal Server Error`.

Kegagalan layanan ImgBB menghasilkan `502 Bad Gateway` (`image_upload_failed`); detail respons ImgBB dicatat pada log backend. Kegagalan penyimpanan database tetap menghasilkan `500`. Pastikan migrasi `migrations/004_customer_image_ids.sql` sudah dijalankan pada database yang sama dengan `DATABASE_URL`.

### `GET /api/v1/customers/profile`

**Request:** tidak ada body. Sertakan header Bearer.

**Response `200 OK`:** objek `data` memiliki bentuk profil yang sama dengan response pembuatan profil, termasuk field `*_image_id` dan `*_image_url`. Contoh ringkas:

```json
{
  "data": {
    "id": 14,
    "user_id": 8,
    "nik": "1234567890123456",
    "address": "Jalan Merdeka",
    "date_of_birth": "1995-06-15T00:00:00Z",
    "monthly_income": 7500000,
    "phone": "081234567890",
    "current_address": "Jalan Merdeka No. 10",
    "mother_maiden_name": "Siti",
    "occupation": "Karyawan",
    "place_of_birth": "Bandung",
    "ktp_image_id": "imgbb-ktp-id",
    "ktp_image_url": "https://i.ibb.co/example/ktp.jpg",
    "selfie_image_id": "imgbb-selfie-id",
    "selfie_image_url": "https://i.ibb.co/example/selfie.jpg",
    "payslip_image_id": "imgbb-payslip-id",
    "payslip_image_url": "https://i.ibb.co/example/payslip.jpg",
    "account_number": "1234567890",
    "account_holder_name": "Alice",
    "current_total_debt": null,
    "created_at": "2026-11-14T14:20:00Z"
  }
}
```

Jika profil belum dibuat, response `404 Not Found`:

```json
{
  "error": {
    "code": "profile_not_found",
    "message": "Profil customer belum diisi"
  }
}
```

### `PATCH /api/v1/customers/profile`

Mengubah satu atau lebih field profil milik akun yang sedang login. Field yang tidak dikirim tidak berubah. Kirim string kosong untuk mengosongkan field teks opsional atau `date_of_birth`; `nik` harus tetap 16 digit. `current_total_debt`, `user_id`, dan field gambar tidak dapat diubah melalui endpoint ini.

**Request JSON:**

```json
{
  "address": "Jalan Baru No. 5",
  "phone": "081234567890",
  "monthly_income": 8500000
}
```

**Response `200 OK`:** objek `data` berisi profil customer yang sudah diperbarui dengan bentuk sama seperti response GET.

Kemungkinan error: `400 Bad Request` (`invalid_request` atau `invalid_profile`), `401 Unauthorized`, `404 Not Found` (`profile_not_found`), `409 Conflict` (`profile_conflict` jika NIK sudah dipakai), atau `500 Internal Server Error`.

### `PATCH /api/v1/customers/profile/images` *(alias: `PUT /api/v1/customers/profile/images` atau `PATCH /api/v1/customers/profile` dengan multipart)*

Mengubah satu atau lebih gambar dokumen milik customer dalam **satu endpoint tunggal**.
Hanya gambar yang dikirimkan yang akan di-upload ke ImgBB dan diperbarui; gambar yang tidak dikirimkan akan tetap menggunakan gambar yang lama (tidak terhapus/tertimpa).

**Request Multipart Form Data (`multipart/form-data`):**
Sertakan header `Authorization: Bearer <access_token>`. Minimal salah satu file berikut harus dikirim:

- `ktp_image` (opsional): file gambar KTP (JPEG / PNG, maks 8 MiB)
- `selfie_image` (opsional): file foto selfie (JPEG / PNG, maks 8 MiB)
- `payslip_image` (opsional): file foto slip gaji (JPEG / PNG, maks 8 MiB)

**Response `200 OK`:** mengembalikan objek `data` profil customer yang sudah diperbarui dengan URL gambar baru dari ImgBB:

```json
{
  "data": {
    "id": 1,
    "user_id": 7,
    "nik": "1234567890123456",
    "ktp_image_url": "https://i.ibb.co/old_ktp/image.jpg",
    "selfie_image_url": "https://i.ibb.co/new_selfie/image.jpg",
    "payslip_image_url": "https://i.ibb.co/old_payslip/image.jpg"
  }
}
```

Kemungkinan error:
- `400 Bad Request`:
  - `invalid_request`: request bukan multipart atau tidak ada gambar yang disertakan.
  - `invalid_image`: format gambar bukan JPEG/PNG atau ukuran melebihi 8 MiB.
- `401 Unauthorized`: token tidak valid atau tidak disertakan.
- `404 Not Found`: profil customer belum dibuat (`profile_not_found`).
- `502 Bad Gateway`: layanan ImgBB gagal menerima upload (`image_upload_failed`).
- `500 Internal Server Error`: server database gagal menyimpan.

### `DELETE /api/v1/customers/profile`

Menghapus hanya profil customer milik user yang sedang login; akun user tidak dihapus. Gambar yang sudah diunggah ke ImgBB tidak otomatis dihapus.

**Request:** tidak ada body. Sertakan header Bearer.

**Response `204 No Content`:** tidak ada response body.

Jika profil belum dibuat, response `404 Not Found` dengan error `profile_not_found`.

### `POST /api/v1/customers/emergency-contacts` *(alias: `/api/v1/customers/emergency-contact`)*

Menambahkan kontak darurat untuk customer yang sedang login. **Syarat:** user harus sudah mengisi profil customer terlebih dahulu, karena `customer_id` diambil dari data profil customer (`customers.id`).

**Header:**
- `Authorization: Bearer <access_token>`
- `Content-Type: application/json`

**Request JSON:**

```json
{
  "contact_name": "Budi Santoso",
  "contact_phone": "081234567890",
  "relationship": "Orang Tua"
}
```

**Response `201 Created`:**

```json
{
  "data": {
    "id": 1,
    "customer_id": 14,
    "contact_name": "Budi Santoso",
    "contact_phone": "081234567890",
    "relationship": "Orang Tua"
  }
}
```

Kemungkinan error:
- `400 Bad Request` (`invalid_request`): format JSON tidak valid atau field `contact_name`, `contact_phone`, atau `relationship` kosong.
- `401 Unauthorized` (`unauthorized` / `invalid_token`): token tidak disertakan atau kedaluwarsa.
- `404 Not Found` (`profile_not_found`): profil customer belum dibuat.
- `500 Internal Server Error` (`internal_error`): kesalahan internal database.

### `GET /api/v1/customers/emergency-contacts` *(alias: `/api/v1/customers/emergency-contact`)*

Membaca daftar kontak darurat milik customer yang sedang login.

**Header:**
- `Authorization: Bearer <access_token>`

**Response `200 OK`:**

```json
{
  "data": [
    {
      "id": 1,
      "customer_id": 14,
      "contact_name": "Budi Santoso",
      "contact_phone": "081234567890",
      "relationship": "Orang Tua"
    }
  ]
}
```

## Audit Logs (Pencatatan & Pengawasan Aktivitas)

Sistem secara otomatis mencatat setiap aktivitas user saat memanggil endpoint API (misal register, login, create/update/delete profile, emergency contact, pencairan pinjaman, dll) ke tabel `api_audit_logs`. Selain itu, tersedia juga endpoint khusus untuk mencatat aktivitas secara manual dan melihat riwayat audit logs.

### `POST /api/v1/audit-logs` *(alias: `/api/v1/audit-log`)*

Mencatat aktivitas audit secara eksplisit ke tabel `api_audit_logs`.
Jika request menyertakan header `Authorization: Bearer <token>`, kolom `user_id` otomatis diambil dari akun user yang login.

**Header:**
- `Content-Type: application/json`
- `Authorization: Bearer <access_token>` *(opsional)*

**Request JSON:**

```json
{
  "endpoint": "/api/v1/loans/disburse",
  "http_method": "POST",
  "status_code": 200
}
```

**Response `201 Created`:**

```json
{
  "data": {
    "id": 1,
    "user_id": 7,
    "endpoint": "/api/v1/loans/disburse",
    "http_method": "POST",
    "status_code": 200
  }
}
```

### `GET /api/v1/audit-logs` *(alias: `/api/v1/audit-log`)*

Mengawasi dan melihat catatan audit logs.
- Secara default menampilkan audit logs milik user yang sedang login.
- Tambahkan query parameter `?all=true` untuk melihat semua catatan audit log dari seluruh sistem.
- Parameter `?limit=50` (maksimal 100) untuk membatasi jumlah data yang ditampilkan.

**Header:**
- `Authorization: Bearer <access_token>`

**Response `200 OK`:**

```json
{
  "data": [
    {
      "id": 2,
      "user_id": 7,
      "endpoint": "/api/v1/customers/profile",
      "http_method": "PATCH",
      "status_code": 200
    },
    {
      "id": 1,
      "user_id": 7,
      "endpoint": "/api/v1/auth/login",
      "http_method": "POST",
      "status_code": 200
    }
  ]
}
```


## Google OAuth

### `GET /auth/google/login` *(alias: `/api/v1/auth/google/login`)*

Mengarahkan browser ke halaman login Google. Endpoint ini harus dibuka di browser, bukan via Postman/Thunder Client.
Jika akun belum ada, sistem akan otomatis membuatnya saat login. Jika sudah ada, sistem langsung mengaitkannya.

**Request:** tidak ada body atau header khusus. Cukup buka URL ini di browser.

**Response:** redirect `307 Temporary Redirect` ke `accounts.google.com`. Cookie `oauth_state` dan `oauth_mode=login` di-set untuk keamanan.

### `GET /auth/google/signup` *(alias: `/api/v1/auth/google/signup`, `/auth/google/register`)*

Mengarahkan browser ke halaman pendaftaran akun baru menggunakan Google.
Khusus untuk alur pendaftaran (Sign Up): jika email yang dipilih **sudah terdaftar**, sistem akan menolak dengan error `409 Conflict` agar user mengetahui bahwa akunnya sudah ada dan disarankan login. Jika belum terdaftar, akun baru akan dibuat dengan response `201 Created`.

**Request:** tidak ada body atau header khusus. Buka URL ini di browser.

**Response:** redirect `307 Temporary Redirect` ke `accounts.google.com`. Cookie `oauth_state` dan `oauth_mode=signup` di-set untuk keamanan.

### `GET /auth/google/callback` *(alias: `/api/v1/auth/google/callback`)*

Menerima hasil verifikasi dari Google (tidak dipanggil manual; Google yang mengarahkan browser ke sini setelah user menyelesaikan autentikasi).

1. Memverifikasi parameter `state` untuk mencegah serangan CSRF.
2. Membaca `oauth_mode` (`login` atau `signup`).
3. Menukar `code` dari Google dengan data profil user (email, nama).
4. Pemrosesan database:
   - **Mode `signup`:** Jika email sudah terdaftar, kembalikan `409 Conflict` (`account_exists`). Jika belum, buat akun baru di tabel `users`.
   - **Mode `login`:** Jika email belum terdaftar, buat akun baru. Jika sudah, gunakan akun yang ada.
5. Menerbitkan JWT token.

**Response `200 OK` (Login) atau `201 Created` (Sign Up):**

```json
{
  "data": {
    "access_token": "eyJhbGciOi...",
    "token_type": "Bearer",
    "expires_at": "2026-11-15T21:00:00Z",
    "user": {
      "id": 1,
      "username": "sultan",
      "email": "sultan@gmail.com"
    },
    "auth_method": "google_signup"
  }
}
```

Kemungkinan error:
- `400 Bad Request` (`invalid_state`, `missing_code`, `google_auth_failed`): session tidak valid atau login dibatalkan.
- `409 Conflict` (`account_exists`): khusus pada alur signup, email Google sudah terdaftar di database.
- `502 Bad Gateway` (`google_exchange_failed`): gagal berkomunikasi dengan server Google.
- `500 Internal Server Error` (`internal_error`, `token_error`): gagal menyimpan user atau membuat token.

### Catatan penting tentang email unik

Sistem menjamin satu email hanya dimiliki satu akun:

- Jika user sudah register dengan `sultan@gmail.com` lewat endpoint register biasa, lalu login dengan akun Google yang emailnya juga `sultan@gmail.com`, sistem akan **mengenali** akun yang sudah ada dan langsung login (bukan membuat akun baru).
- Sebaliknya, jika user pertama kali login lewat Google, lalu mencoba register dengan email yang sama, endpoint register akan menolak karena email sudah dipakai (`409 Conflict`).
