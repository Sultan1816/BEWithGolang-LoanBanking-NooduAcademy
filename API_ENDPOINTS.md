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
| `DELETE` | `/api/v1/customers/profile` | Bearer | Menghapus profil milik user yang sedang login |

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

### `DELETE /api/v1/customers/profile`

Menghapus hanya profil customer milik user yang sedang login; akun user tidak dihapus. Gambar yang sudah diunggah ke ImgBB tidak otomatis dihapus.

**Request:** tidak ada body. Sertakan header Bearer.

**Response `204 No Content`:** tidak ada response body.

Jika profil belum dibuat, response `404 Not Found` dengan error `profile_not_found`.
