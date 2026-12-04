# Go API Kerajinan Kulit

REST API backend untuk sistem e-commerce **Kerajinan Kulit** yang dibangun menggunakan **Go (Echo Framework)** dan **PostgreSQL (GORM)**. Sistem ini mendukung manajemen produk, keranjang belanja, pemesanan (COD & kirim paket), verifikasi pembayaran, real-time chat & livechat (Pusher), notifikasi push (Firebase Cloud Messaging), ekspor laporan riwayat pesanan ke PDF, serta integrasi sistem rekomendasi produk berbasis **TF-IDF & Cosine Similarity**.

---

## Daftar Isi

- [Fitur Utama](#fitur-utama)
- [Teknologi yang Digunakan](#teknologi-yang-digunakan)
- [Struktur Proyek](#struktur-proyek)
- [Prasyarat](#prasyarat)
- [Konfigurasi Environment & Keamanan](#konfigurasi-environment--keamanan)
- [Menjalankan Aplikasi](#menjalankan-aplikasi)
  - [Lokal (Go)](#1-menjalankan-secara-lokal)
  - [Docker & Docker Compose](#2-menjalankan-dengan-docker-compose)
- [Daftar Endpoint API](#daftar-endpoint-api)
  - [Publik](#publik)
  - [User (Membutuhkan JWT User)](#user-membutuhkan-jwt-user)
  - [Admin (Membutuhkan JWT Admin)](#admin-membutuhkan-jwt-admin)
- [Background Jobs & Integrasi](#background-jobs--integrasi)
- [Kredit & Referensi](#kredit--referensi)

---

## Fitur Utama

- **Autentikasi & Otorisasi (JWT + Bcrypt)**: Login & registrasi terpisah untuk **User** dan **Admin** dengan validasi role melalui middleware.
- **Manajemen Produk & Kategori**: CRUD produk beserta unggah gambar statis (`/images`), filter berdasarkan kategori, serta detail produk yang dilengkapi rekomendasi produk serupa.
- **Keranjang & Pemesanan**: Tambah/ubah/hapus item keranjang, pemesanan dengan metode **COD** maupun **Kirim Paket** (dengan perhitungan ongkos kirim).
- **Pembayaran & Pengiriman**: Unggah bukti transfer oleh user, konfirmasi pembayaran oleh admin, unggah resi pengiriman, dan pembaruan status pesanan.
- **Laporan Riwayat PDF**: Admin dapat melihat riwayat pesanan selesai dan mengunduh laporan dalam format PDF (`gofpdf`).
- **Real-time Chat & Livechat**: Komunikasi langsung antara user dan admin per pesanan maupun melalui ruang livechat menggunakan **Pusher**.
- **Push Notification**: Pengiriman notifikasi ke perangkat user melalui **Firebase Cloud Messaging (FCM)** dan manajemen device token.
- **Rekomendasi Produk**: Sinkronisasi otomatis ke layanan [FastAPI TF-IDF & Cosine Recommendation](https://github.com/isfafad/Fast-API-TfIdfandCosineRecommendation.git).
- **Pembatalan Pesanan Otomatis**: Background job yang secara berkala membatalkan pesanan kedaluwarsa (COD > 7 hari, Transfer > 24 jam) dan mengembalikan stok produk.

---

## Teknologi yang Digunakan

| Komponen | Teknologi |
| --- | --- |
| Bahasa Pemrograman | Go 1.24 |
| Web Framework | [Echo v4](https://echo.labstack.com/) |
| ORM & Database | [GORM](https://gorm.io/) + PostgreSQL 15 |
| Autentikasi | JWT (`golang-jwt/jwt/v5`) & `bcrypt` |
| Real-time Messaging | [Pusher Channels](https://pusher.com/) (`pusher-http-go/v5`) |
| Push Notification | [Firebase Admin SDK Go v4](https://firebase.google.com/docs/admin/setup) (FCM) |
| Generator PDF | `gofpdf` |
| Sistem Rekomendasi | FastAPI (TF-IDF & Cosine Similarity) |
| Containerization | Docker & Docker Compose |

---

## Struktur Proyek

```text
Go-API-KerajinanKulit/
├── app.go                 # Entry point aplikasi, inisialisasi DB, FCM, Pusher, background job
├── config/                # Konfigurasi database, HTTP client internal, FCM, dan Pusher
├── controller/
│   ├── admin/             # Handler endpoint khusus admin
│   └── user/              # Handler endpoint khusus user
├── middleware/            # Middleware autentikasi JWT (user/admin), kelengkapan profil, 404 handler
├── models/                # Definisi model GORM & DTO (request/response)
├── routes/                # Definisi seluruh rute REST API (api.go)
├── uploads/               # Penyimpanan file unggahan (produk, bukti bayar, resi)
├── utils/                 # Helper, format Rupiah, sync TF-IDF, dan background job expired order
├── .env.example           # Template konfigurasi environment variable
├── .gitignore             # Daftar file sensitif & artefak yang dikecualikan dari Git
├── .dockerignore          # Daftar file yang dikecualikan saat build Docker image
├── Dockerfile             # Multi-stage Docker build (Go builder -> Alpine)
├── docker-compose.yml     # Orkestrasi layanan (Go API, PostgreSQL, FastAPI, Nginx, dll.)
└── go.mod / go.sum        # Daftar dependensi Go
```

---

## Prasyarat

- **Go** versi `1.24` atau lebih baru
- **PostgreSQL** 15+
- Akun **Pusher** (untuk fitur chat & livechat real-time)
- Proyek **Firebase** beserta file kredensial `serviceAccountKey.json` (untuk FCM)
- *(Opsional)* **Docker & Docker Compose** untuk deployment berbasis container
- *(Opsional)* Layanan [FastAPI TF-IDF & Cosine Recommendation](https://github.com/isfafad/Fast-API-TfIdfandCosineRecommendation.git) untuk fitur rekomendasi produk

---

## Konfigurasi Environment & Keamanan

> **Penting:** Jangan pernah melakukan commit file `.env`, `serviceAccountKey.json`, `google-services.json`, atau kunci rahasia lainnya ke repository Git. Semua file tersebut sudah masuk dalam `.gitignore` dan `.dockerignore`.

1. Salin file `.env.example` menjadi `.env`:
   ```bash
   cp .env.example .env
   ```
2. Isi variabel di dalam `.env` sesuai kredensial Anda:

| Variabel | Wajib | Deskripsi |
| --- | --- | --- |
| `PORT` | Tidak | Port HTTP server (default: `8080`) |
| `DB_HOST` | Ya | Host PostgreSQL (mis. `localhost` atau `postgres-db` di Docker) |
| `DB_PORT` | Ya | Port PostgreSQL (default: `5432`) |
| `DB_USER` | Ya | Username database PostgreSQL |
| `DB_PASSWORD` | Ya | Password database PostgreSQL |
| `DB_NAME` | Ya | Nama database PostgreSQL |
| `JWT_SECRET` | Ya | Secret key acak yang kuat untuk menandatangani token JWT |
| `FASTAPI_URL` | Tidak | URL layanan rekomendasi FastAPI (default: `http://localhost:8000`) |
| `PUSHER_APP_ID` | Ya | App ID dari dashboard Pusher |
| `PUSHER_KEY` | Ya | App Key dari dashboard Pusher |
| `PUSHER_SECRET` | Ya | App Secret dari dashboard Pusher |
| `PUSHER_CLUSTER` | Ya | Cluster Pusher (mis. `ap1`) |
| `FIREBASE_CREDENTIALS_FILE` | Tidak | Path file kredensial Firebase Admin SDK (default: `serviceAccountKey.json`) |
| `FIREBASE_PROJECT_ID` | Tidak | Project ID Firebase (opsional jika sudah tercantum di `serviceAccountKey.json`) |
| `N8N_DB_NAME` | Opsional (Docker) | Nama database PostgreSQL untuk n8n (default: `n8n_db`) |
| `N8N_HOST` | Opsional (Docker) | IP publik VPS atau domain untuk n8n (default: `localhost`) |
| `N8N_WEBHOOK_URL` | Opsional (Docker) | URL webhook n8n, mis. `http://<ip-vps>:5678/` |
| `N8N_ENCRYPTION_KEY` | Wajib (jika pakai n8n) | Kunci enkripsi acak untuk layanan n8n di Docker Compose |

3. Letakkan file kredensial Firebase Admin SDK Anda dengan nama `serviceAccountKey.json` di direktori root proyek.

---

## Menjalankan Aplikasi

### 1. Menjalankan Secara Lokal

```bash
# Unduh dependensi
go mod download

# Jalankan aplikasi
go run app.go
```

Aplikasi akan berjalan di `http://localhost:8080` (atau sesuai `PORT` di `.env`) dan secara otomatis menjalankan migrasi tabel database (`AutoMigrate`).

### 2. Menjalankan dengan Docker Compose

Pastikan file `.env` (berisi variabel pada tabel di atas) berada di **folder yang sama dengan `docker-compose.yml`**, dan `serviceAccountKey.json` sudah tersedia, lalu jalankan:

```bash
docker compose up -d --build
```

Atau jika file `.env` berada di lokasi lain:

```bash
docker compose --env-file ./Go-API-KerajinanKulit/.env up -d --build
```

> Semua variabel `${...}` di `docker-compose.yml` akan otomatis diisi dari file `.env`. File `serviceAccountKey.json` dipasang menggunakan Docker volume read-only (`:ro`) sehingga kredensial Firebase tidak tertanam ke dalam Docker image.

---

## Daftar Endpoint API

Semua endpoint yang dilindungi autentikasi membutuhkan header:
```http
Authorization: Bearer <jwt_token>
```

File gambar yang diunggah dapat diakses melalui endpoint statis: `GET /images/<path>`.

### Publik

| Method | Endpoint | Deskripsi |
| --- | --- | --- |
| `GET` | `/` | Health check / pesan selamat datang |
| `POST` | `/user/register` | Registrasi akun user baru |
| `POST` | `/user/login` | Login user & mendapatkan JWT token |
| `POST` | `/admin/login` | Login admin & mendapatkan JWT token |
| `POST` | `/test/pusher` | Pengujian koneksi Pusher |

### User (Membutuhkan JWT User)

| Method | Endpoint | Deskripsi |
| --- | --- | --- |
| `GET` | `/user/getprofile` | Melihat profil user |
| `POST` | `/user/getprofile/edit` | Memperbarui data profil user |
| `POST` | `/user/getprofile/changepassword` | Mengubah password user |
| `GET` | `/user/getallproduct` | Melihat seluruh daftar produk |
| `GET` | `/user/getallproduct/filter/:category_id` | Filter produk berdasarkan kategori |
| `GET` | `/user/getdetailproduct/:id` | Melihat detail produk & rekomendasi produk |
| `GET` | `/user/getcart/items` | Melihat isi keranjang belanja |
| `POST` | `/user/postaddcart/items` | Menambah atau mengubah jumlah item di keranjang |
| `DELETE` | `/user/deletecart/items/:product_id` | Menghapus item dari keranjang |
| `POST` | `/user/postcod/order/:keranjang_id` | Membuat pesanan dengan metode COD *(profil lengkap wajib)* |
| `GET` | `/user/getshipping/order/:keranjang_id` | Melihat opsi/ongkos pengiriman *(profil lengkap wajib)* |
| `POST` | `/user/postshipping/order/:keranjang_id` | Membuat pesanan dengan metode kirim paket |
| `GET` | `/user/getallorder` | Melihat daftar pesanan aktif user |
| `GET` | `/user/getallorder/completed` | Melihat riwayat pesanan selesai user |
| `GET` | `/user/getallorder/order/proofoftransfer/:order_id` | Melihat bukti transfer pesanan |
| `POST` | `/user/post/order/proofoftransfer/:order_id` | Mengunggah bukti transfer pembayaran |
| `GET` | `/user/getallorder/order/receiptshipping/:order_id` | Melihat resi pengiriman pesanan |
| `POST` | `/user/send/message/:order_id` | Mengirim pesan chat terkait pesanan |
| `GET` | `/user/chat/history/:order_id` | Melihat riwayat chat pesanan |
| `POST` | `/user/send/messagelivechat/:room_id` | Mengirim pesan ke ruang livechat |
| `GET` | `/user/livechat/history/:room_id` | Melihat riwayat livechat |
| `POST` | `/user/device-token` | Menyimpan FCM device token user |
| `DELETE` | `/user/device-token` | Menghapus FCM device token user |

### Admin (Membutuhkan JWT Admin)

| Method | Endpoint | Deskripsi |
| --- | --- | --- |
| `GET` | `/admin/getallproduct` | Melihat seluruh produk |
| `GET` | `/admin/getallproduct/filter/:category_id` | Filter produk berdasarkan kategori |
| `GET` | `/admin/category/product` | Melihat daftar kategori produk |
| `POST` | `/admin/addproduct` | Menambah produk baru (dan mengirim notifikasi FCM) |
| `GET` | `/admin/getupdateproduct/:id` | Mengambil data produk untuk form edit |
| `PUT` | `/admin/updateproduct/:id` | Memperbarui data produk |
| `DELETE` | `/admin/deleteproduct/:id` | Menghapus produk |
| `GET` | `/admin/getincoming/order` | Melihat daftar pesanan masuk |
| `GET` | `/admin/getincoming/order/getproof/:order_id` | Melihat bukti pembayaran pesanan |
| `POST` | `/admin/getincoming/order/confirmpayment/:order_id` | Mengonfirmasi pembayaran pesanan |
| `POST` | `/admin/getincoming/order/uploadreceiptshipping/:order_id` | Mengunggah resi pengiriman |
| `GET` | `/admin/getincoming/order/getreceiptshipping/:order_id` | Melihat resi pengiriman |
| `GET` | `/admin/getincoming/order/getgivestatus/:order_id` | Melihat status pesanan saat ini |
| `POST` | `/admin/getincoming/order/createstatus/:order_id` | Memperbarui status pesanan |
| `GET` | `/admin/gethistory/order` | Melihat seluruh riwayat pesanan selesai |
| `GET` | `/admin/gethistory/order/getreceipt/:history_id` | Melihat detail/struk satu riwayat pesanan |
| `GET` | `/admin/gethistory/order/pdf` | Mengunduh laporan riwayat pesanan dalam format PDF |
| `POST` | `/admin/send/message/:order_id` | Membalas chat pesanan ke user |
| `GET` | `/admin/chat/history/:order_id` | Melihat riwayat chat pesanan |
| `POST` | `/admin/send/messagelivechat/:room_id` | Membalas pesan di ruang livechat |
| `GET` | `/admin/livechat/history/:room_id` | Melihat riwayat livechat |

---

## Background Jobs & Integrasi

1. **Sinkronisasi TF-IDF (`utils/sync_tfidf.go`)**: Saat server dijalankan, goroutine akan memanggil endpoint `POST {FASTAPI_URL}/sync-tfidf` untuk menyinkronkan data produk dengan layanan rekomendasi.
2. **Pembatalan Pesanan Kedaluwarsa (`utils/expired_order.go`)**: Berjalan otomatis setiap 8 jam untuk membatalkan:
   - Pesanan **COD** dengan status `Menunggu Pertemuan Janji` yang melewati **7 hari**.
   - Pesanan **Kirim Paket** dengan status `Menunggu Pembayaran` yang melewati **24 jam**.
   Stok produk dari pesanan yang dibatalkan akan dikembalikan secara otomatis.

---

## Kredit & Referensi

- Credit: **Tenpoles** — `"Mini_Project-main"`
- Layanan Sistem Rekomendasi: [Fast-API-TfIdfandCosineRecommendation](https://github.com/isfafad/Fast-API-TfIdfandCosineRecommendation.git)
