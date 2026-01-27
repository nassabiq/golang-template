# Golang Template

Template project untuk aplikasi backend berbasis Go dengan arsitektur clean architecture. Project ini menyediakan struktur dasar yang siap pakai untuk membangun aplikasi microservice dengan gRPC dan REST API.

## ✨ Fitur

- **gRPC Server** - Server gRPC dengan dukungan reflection
- **REST API Gateway** - HTTP Gateway menggunakan grpc-gateway
- **Clean Architecture** - Struktur modular dengan domain, usecase, repository, dan handler
- **Authentication** - JWT-based authentication dengan refresh token
- **Rate Limiting** - Rate limiter berbasis Redis atau in-memory
- **Event-Driven** - NATS JetStream untuk messaging async
- **Mail Worker** - Background worker untuk pengiriman email
- **Database Migration** - Menggunakan Goose untuk migration management
- **Swagger UI** - Dokumentasi API otomatis
- **Module Generator** - Script untuk generate module baru

## 🛠️ Tech Stack

| Teknologi | Keterangan |
|-----------|------------|
| Go 1.25+ | Programming language |
| gRPC | RPC framework |
| grpc-gateway | HTTP gateway untuk gRPC |
| PostgreSQL | Primary database |
| Redis | Rate limiting & caching |
| NATS JetStream | Message broker |
| Goose | Database migration |
| Buf | Protocol buffer toolchain |
| JWT | Authentication |

## 📁 Struktur Projek

```
.
├── cmd/
│   ├── grpc/           # gRPC server entry point
│   ├── http/           # HTTP gateway entry point
│   └── mail_worker/    # Email worker entry point
├── internal/
│   ├── infrastructure/ # Cache, mail, messaging, token
│   ├── modules/        # Feature modules (auth, user, etc.)
│   └── shared/         # Shared utilities (config, database, middleware)
├── migrations/         # Database migrations
├── proto/              # Protocol buffer definitions
├── scripts/            # Helper scripts
├── templates/          # Module code templates
└── docs/               # Documentation & Swagger files
```

## 🚀 Konfigurasi Awal

### Prerequisites

Pastikan software berikut sudah terinstall:

1. **Go 1.25+**
   ```bash
   go version
   ```

2. **PostgreSQL**
   ```bash
   # Ubuntu/Debian
   sudo apt install postgresql postgresql-contrib
   
   # macOS
   brew install postgresql
   ```

3. **Redis** (opsional, untuk rate limiting)
   ```bash
   # Ubuntu/Debian
   sudo apt install redis-server
   
   # macOS
   brew install redis
   ```

4. **NATS Server**
   ```bash
   # Docker
   docker run -p 4222:4222 nats:latest -js
   
   # Atau install langsung
   go install github.com/nats-io/nats-server/v2@latest
   ```

5. **Goose** (database migration)
   ```bash
   go install github.com/pressly/goose/v3/cmd/goose@latest
   ```

6. **Buf** (protobuf toolchain)
   ```bash
   # macOS
   brew install bufbuild/buf/buf
   
   # Linux
   curl -sSL https://github.com/bufbuild/buf/releases/latest/download/buf-Linux-x86_64 -o buf
   chmod +x buf
   sudo mv buf /usr/local/bin/
   ```

### Setup Environment

1. **Clone repository**
   ```bash
   git clone https://github.com/nassabiq/golang-template.git
   cd golang-template
   ```

2. **Copy file environment**
   ```bash
   cp .env.example .env
   ```

3. **Edit file `.env`** sesuai konfigurasi lokal:
   ```env
   APP_ENV=local
   
   GRPC_PORT=8081
   HTTP_PORT=8080
   
   DATABASE_URL=postgres://username:password@localhost:5432/db_name?sslmode=disable
   DB_DSN=postgres://username:password@localhost:5432/db_name?sslmode=disable
   
   JWT_SECRET=your-secure-jwt-secret-key
   
   # NATS Configuration
   NATS_URL=nats://localhost:4222
   
   # SMTP Configuration
   SMTP_HOST=localhost
   SMTP_PORT=1025
   SMTP_FROM=noreply@app.local
   SMTP_USERNAME=
   SMTP_PASSWORD=
   
   # Redis Configuration (optional)
   REDIS_URL=redis://localhost:6379
   ```

4. **Install dependencies**
   ```bash
   go mod download
   ```

5. **Generate protobuf**
   ```bash
   make proto
   ```

### Setup Database

1. **Buat database baru di PostgreSQL**
   ```bash
   createdb db_name
   ```

2. **Jalankan migration**
   ```bash
   make migrate
   ```

3. **Cek status migration**
   ```bash
   make migrate-status
   ```

## 🏃 Cara Menjalankan

### Menjalankan Semua Service

Jalankan semua service (gRPC, HTTP Gateway, Mail Worker) secara bersamaan:

```bash
make run
```

### Menjalankan Service Secara Terpisah

**gRPC Server** (port 8081):
```bash
make grpc
```

**HTTP Gateway** (port 8080):
```bash
make http
```

**Mail Worker**:
```bash
make mail
```

### Akses Aplikasi

| Service | URL |
|---------|-----|
| HTTP API | http://localhost:8080 |
| Swagger UI | http://localhost:8080/swagger/ |
| gRPC | localhost:8081 |

## 📚 Panduan Pengembangan

### Membuat Module Baru

Generate module baru dengan struktur lengkap:

```bash
make module name=product
```

Ini akan membuat:
- `internal/modules/product/domain/entity.go`
- `internal/modules/product/domain/repository.go`
- `internal/modules/product/usecase/product_usecase.go`
- `internal/modules/product/repository/product_repository.go`
- `internal/modules/product/handler/product_handler.go`
- `internal/modules/product/dto/request.go`
- `internal/modules/product/dto/response.go`
- `proto/product/product.proto`

Setelah generate, jangan lupa:
1. Buat migration: `make migrate-create name=create_products`
2. Generate proto: `make proto`
3. Register module di `cmd/grpc/main.go`

### Database Migration

**Membuat migration baru:**
```bash
make migrate-create name=create_products
```

**Menjalankan migration:**
```bash
make migrate
```

**Rollback migration:**
```bash
make migrate-down
```

**Reset database (hati-hati!):**
```bash
make db-reset
```

**Refresh database (reset + migrate):**
```bash
make db-refresh
```

### Generate Protocol Buffer

Setelah mengubah file `.proto`, jalankan:

```bash
make proto
```

## 🧪 Testing

Jalankan unit tests:

```bash
go test ./...
```

Dengan coverage:

```bash
go test -cover ./...
```

## 📄 Referensi Makefile

| Command | Keterangan |
|---------|------------|
| `make run` | Jalankan semua service |
| `make grpc` | Jalankan gRPC server |
| `make http` | Jalankan HTTP gateway |
| `make mail` | Jalankan mail worker |
| `make proto` | Generate protobuf |
| `make migrate` | Jalankan migration |
| `make migrate-down` | Rollback migration |
| `make migrate-status` | Cek status migration |
| `make migrate-create name=xxx` | Buat migration baru |
| `make db-reset` | Reset database |
| `make db-refresh` | Reset + migrate |
| `make module name=xxx` | Generate module baru |

## 📝 Lisensi

MIT License
