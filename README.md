# Finance Tracker Dashboard (Go + net/http + MariaDB)

## Deskripsi Project

Finance Tracker adalah aplikasi dashboard sederhana untuk mencatat **Income (Pemasukan)** dan **Expense (Pengeluaran)**. Project ini dibangun menggunakan:

- Go (net/http)
- MariaDB
- HTML + Bootstrap 5 + GSAP
- Tanpa framework berat
- Cocok untuk solo developer

Fitur utama:
- CRUD Income
- CRUD Expense
- Summary (Income, Expense, Balance)
- Dashboard UI responsive

---

## Struktur Folder

```
finance-tracker/
├── database/
│   └── config.go
├── handler/
│   └── finance.go
├── model/
│   └── finance.go
├── route/
│   ├── get.go
│   └── post.go
├── views/
│   └── finance.html
├── .env
├── .gitignore
├── go.mod
├── go.sum
└── main.go
```

---

## Flowchart Project (ASCII)

```
[Browser]
    │
    ▼
[HTTP Request]
    │
    ▼
[main.go]
    │
    ▼
[route/get.go | route/post.go]
    │
    ▼
[handler/finance.go]
    │
    ▼
[model/finance.go]
    │
    ▼
[MariaDB]
```

---

## Cara Clone Project

```bash
git clone https://github.com/jojohyperbackend-hub/finance-tracker-dashboard.git
cd finance-tracker-dashboard
```

---

## Konfigurasi Environment (.env)

Buat file `.env` di root project:

```
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASS=
DB_NAME=masukin_database
APP_PORT=8080
```

> ⚠️ `.env` **tidak boleh di-push ke GitHub**

---

## Cara Buat Database MariaDB (HeidiSQL)

1. Buka **HeidiSQL**
2. Login ke MariaDB
3. Buat database baru:

```sql
CREATE DATABASE finance_tracker;
USE finance_tracker;

CREATE TABLE finance (
  id INT AUTO_INCREMENT PRIMARY KEY,
  type ENUM('income','expense') NOT NULL,
  title VARCHAR(100) NOT NULL,
  amount DECIMAL(15,2) NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

---

## Install Dependency Go

```bash
go mod tidy
```

---

## Cara Run Project

```bash
go run main.go
```

Buka browser:

```
http://localhost:8080/dashboard
```

---

## Endpoint API

### GET

- `GET /dashboard`
- `GET /income`
- `GET /expense`
- `GET /summary`

### POST

- `POST /income/create`
- `POST /expense/create`
- `POST /income/update`
- `POST /expense/update`
- `POST /income/delete`
- `POST /expense/delete`

---

## Import Postman Collection

1. Buka **Postman**
2. Klik **Import**
3. Pilih **Raw Text / File**
4. Import file:

```
postman/finance-tracker.postman_collection.json
```

5. Semua endpoint siap digunakan

---

## Catatan Developer

```
DB_NAME=masukin_database


```
sesuai dari yang di buat query di database
pake query 
---

## Lisensi

Project ini bebas digunakan untuk pembelajaran dan pengembangan pribadi.

