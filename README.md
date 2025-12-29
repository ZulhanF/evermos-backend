# Evermos Backend (Rakamin Internship)

Golang backend built with Clean Architecture for the Rakamin × Evermos internship.

Quick start

- Copy `.env.example` → `.env` and set `DB_*` and `JWT_SECRET`
- Create DB: `CREATE DATABASE evermos_db;`
- Run: `go run cmd/app/main.go` (server → http://localhost:8080)

Essentials

- Auth: register/login with JWT (auto-create toko on register)
- CRUD for users, toko, categories, products (product photos supported)
- Address management, transactions (with product logs)
- Pagination, filtering, ownership & admin checks

Docs & testing

- Full API reference: [API_DOCUMENTATION.md](API_DOCUMENTATION.md)
- Quick testing guide: [QUICKSTART.md](QUICKSTART.md)

Notes

- Set a strong `JWT_SECRET` in `.env` for production
- Use Postman: register → login → set `Authorization: Bearer <token>`

License: MIT

Run from scratch

1. Prerequisites: Go >= 1.21, MySQL 5.7+, Git. Postman for testing.

2. Clone & prepare

```bash
git clone <repository-url>
cd evermos-backend
# Windows: copy .env.example .env
cp .env.example .env
```

3. Configure `.env` (update DB credentials and set a strong `JWT_SECRET`).

4. Create database

```sql
-- MySQL shell
CREATE DATABASE evermos_db;
```

5. Install deps & run

```bash
go mod tidy
go run cmd/app/main.go
# or build: go build -o evermos-backend.exe cmd/app/main.go
```

6. Quick test flow

- Register: `POST /auth/register`
- Login: `POST /auth/login` → copy token
- Use header: `Authorization: Bearer <token>` for protected endpoints

Tech stack (key)

- Language: Go 1.21
- Router: `github.com/gorilla/mux` (v1.8.x)
- ORM: `gorm.io/gorm` (v1.25.x) + `gorm.io/driver/mysql`
- Auth: `github.com/golang-jwt/jwt/v5`
- Password: `golang.org/x/crypto/bcrypt`
- Env: `github.com/joho/godotenv`
- Database: MySQL 5.7+

How this project satisfies Rakamin Evermos internship requirements

- 8 services implemented (auth, user, toko, category, product, alamat, trx, provcity): see [internal/service](internal/service)
- JWT authentication & authorization: implemented in [pkg/utils/jwt.go](pkg/utils/jwt.go) and middleware [internal/middleware/auth.go](internal/middleware/auth.go)
- Auto-create `toko` on register: logic in [internal/service/auth_service.go](internal/service/auth_service.go)
- File upload support (toko single photo, product multiple photos): [pkg/utils/file.go](pkg/utils/file.go) and handlers in [internal/handler](internal/handler)
- Pagination & filtering for products/toko: utilities in [pkg/utils/pagination.go](pkg/utils/pagination.go) and repository filters in [internal/repository](internal/repository)
- Admin-only category management: enforced via middleware [internal/middleware/auth.go](internal/middleware/auth.go) and endpoints in [internal/handler/category_handler.go](internal/handler/category_handler.go)
- Transaction handling with stock validation and log snapshot: implemented in [internal/service/trx_service.go](internal/service/trx_service.go) and repository [internal/repository/trx_repository.go](internal/repository/trx_repository.go)
- Ownership validation (users can only edit their data): enforced in services and handlers across `internal/service` and `internal/handler`