


# Nama : Rafid Muhammad
# Email : rafid.muhammad12@gmail.com

## Cinema Ticketing Backend System

Project ini merupakan implementasi **backend system untuk platform pembelian tiket bioskop secara online**, yang dirancang sebagai jawaban dari **System Design Test, Database Design Test, dan Skill Test** pada tahap technical test.

Fokus utama dari sistem ini adalah:
- Memastikan **kursi tidak dapat digunakan oleh lebih dari satu user** (seat locking)
- Mendukung **pembelian tiket secara online kapanpun**
- Menangani **restok kursi**, **refund/pembatalan jadwal oleh pihak bioskop**
- Dirancang agar **scalable dan aman diakses banyak user secara bersamaan**

> Penjelasan detail mengenai **Flowchart** dan **Database Design (DBML)** telah dituliskan pada file markdown terpisah di repository ini. 

### [Penjelasan Poin A](PENJELASAN%20POIN%20A2.md)

### [ERD Poin B](DATABASE%20DESIGN%20POIN%20B.png)

---

## Arsitektur & Pendekatan

Aplikasi ini dibangun menggunakan pendekatan **Clean Architecture** dengan pemisahan yang jelas antara:
- **Controller/Handler (HTTP layer)**
- **Service/Usecase (business logic)**
- **Domain (entity & rule)**
- **Repository (data access)**

Untuk mencegah **race condition pada pemilihan kursi**, sistem menggunakan:
- **PostgreSQL** untuk penyimpanan data utama
- **Redis** untuk mekanisme **seat locking berbasis waktu (temporary lock)**

---

## Tech Stack

### Backend
- **Golang**
- **Gin Framework** (HTTP framework)
- **GORM** (ORM)
- **JWT** (Authentication & Authorization)
- **UUID**

### Database & Cache
- **PostgreSQL**
- **Redis**
- **golang-migrate**

### Infrastructure & Tools
- **Docker & Docker Compose**
- **Makefile**
- **Environment-based configuration (.env)**
- **Rate Limiter (IP-based & User-based)**

---

## Cara Menjalankan Aplikasi

### Rekomendasi: Menggunakan Docker Compose

Pastikan **Docker** dan **Docker Compose** sudah terinstall.

1. Buat file `.env` (contoh variabel tersedia di `.env.example`) (jika APP_ENV=development maka migration dan seeder aktif)
2. Jalankan perintah berikut:

```bash
docker compose up -d --build
````

3. Aplikasi akan berjalan di:

```
http://localhost:8080
```

PostgreSQL dan Redis akan otomatis dijalankan beserta inisialisasi awal database.

---

### Menjalankan Secara Lokal (Tanpa Docker)

Pastikan:

* PostgreSQL dan Redis sudah berjalan
* Konfigurasi `.env` sudah sesuai

```bash
go run cmd/server/main.go
```

---

## Authentication

Aplikasi menggunakan **JWT-based Authentication**.

* Endpoint publik: register, login, list movies, lihat kursi
* Endpoint terproteksi:

  * User: transaksi, seat lock
  * Admin: CRUD schedule

---

## Daftar Endpoint API

### Auth

```
POST   /api/auth/register
POST   /api/auth/login
```

### Public

```
GET    /api/movies
GET    /api/schedules/:id/seats
```

### Schedule (JWT + Admin Only)

```
GET    /api/schedules
POST   /api/schedules
PUT    /api/schedules/:id
DELETE /api/schedules/:id
```

### Seat Management (JWT)

```
POST   /api/schedules/:schedule_id/seats/:seat_id/lock
POST   /api/schedules/:schedule_id/seats/:seat_id/unlock
```

### Transactions (JWT)

```
GET    /api/transactions
POST   /api/transactions/checkout
POST   /api/transactions/confirm
GET    /api/transactions/:id
```

> Endpoint `confirm` mensimulasikan konfirmasi dari payment gateway. Detail lebih lengkap dapat meng-import postman yang sudah tersedia.

---

## Mekanisme Seat Locking (Ringkas)

* Kursi dikunci sementara menggunakan **Redis**
* Lock memiliki **expired time**
* Jika pembayaran berhasil → kursi menjadi **BOOKED**
* Jika timeout / cancel → kursi otomatis **AVAILABLE kembali**

Pendekatan ini memastikan:

* Tidak terjadi double booking
* Performa tetap optimal untuk high concurrency

---

## Environment

* `development` → seeder + migration aktif
* `production` → tanpa seeder dan migration
