# Todo List API

REST API sederhana untuk mengelola data todo, dibangun menggunakan Go, Gin, GORM, dan PostgreSQL dengan JWT authentication.

## Tech Stack

- **Go** — bahasa pemrograman utama
- **Gin** — HTTP web framework
- **GORM** — ORM untuk interaksi dengan database
- **PostgreSQL** — database relasional
- **JWT** — token-based authentication

## Struktur Project

```
todo-list-api/
├── config/
│   ├── config.go
│   └── database/
│       └── database.go
├── contract/
│   ├── repository.go
│   └── service.go
├── controller/
│   ├── auth.go
│   ├── controller.go
│   └── todo.go
├── database/
│   └── migration.go
├── dto/
│   ├── auth.go
│   └── todo.go
├── middleware/
│   └── auth.go
├── repository/
│   ├── auth.go
│   ├── repository.go
│   └── todo.go
├── service/
│   ├── auth.go
│   ├── service.go
│   └── todo.go
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── main.go
```

## Setup

**1. Clone repository**

```bash
git clone <url-repo>
cd todo-list-api
```

**2. Install dependencies**

```bash
go mod download
```

**3. Konfigurasi environment**

Salin file `.env.example` menjadi `.env`:

```bash
cp .env.example .env
```

Isi nilai yang sesuai di file `.env`:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password_here
DB_NAME=todo_db
JWT_SECRET=your_jwt_secret_here
```

**4. Jalankan server**

```bash
go run main.go
```

Migrasi database akan berjalan otomatis saat server pertama kali dijalankan.

Server berjalan di:

```
http://localhost:8080
```

## Endpoints

### Auth

```
POST /api/auth/register   — Registrasi user baru
POST /api/auth/login      — Login dan mendapatkan token
```

### Todo (wajib menyertakan Authorization header)

```
POST   /api/todos         — Membuat todo baru
GET    /api/todos         — Mengambil seluruh daftar todo
DELETE /api/todos/:id     — Menghapus todo berdasarkan ID
```

## Authentication

Seluruh endpoint Todo wajib menyertakan header berikut:

```
Authorization: Bearer <token>
```

Token diperoleh dari response endpoint `/api/auth/login`.

## Contoh Penggunaan

**Register:**

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "testpass123"
  }'
```

**Login:**

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "testpass123"
  }'
```

**Buat todo baru:**

```bash
curl -X POST http://localhost:8080/api/todos \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "title": "Belajar REST API",
    "description": "Membuat endpoint sederhana untuk todo list"
  }'
```

**Ambil semua todo:**

```bash
curl -X GET http://localhost:8080/api/todos \
  -H "Authorization: Bearer <token>"
```

**Hapus todo:**

```bash
curl -X DELETE http://localhost:8080/api/todos/1 \
  -H "Authorization: Bearer <token>"
```