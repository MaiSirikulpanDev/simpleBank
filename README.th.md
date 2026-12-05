# SimpleBank

[English](README.md) | **ไทย**

REST API ธนาคารอย่างง่าย เขียนด้วย Go (Gin + GORM + PostgreSQL) จัดการบัญชีและโอนเงินระหว่างบัญชี

## Features

- CRUD บัญชี (accounts)
- โอนเงินระหว่างบัญชีแบบ transaction (`TransferTx`)
- Swagger UI สำหรับดู/ทดลอง API

## Tech Stack

Go 1.25 · [Gin](https://github.com/gin-gonic/gin) · [GORM](https://gorm.io) · PostgreSQL · [swaggo](https://github.com/swaggo/swag)

## โครงสร้างโปรเจกต์

```
cmd/api/                 entrypoint + routing
internal/delivery/http/  HTTP handlers + request structs
internal/usecase/        business logic
internal/repository/     เข้าถึงฐานข้อมูล
internal/domain/         models (Account, Entry, Transfer)
pkg/database/            เชื่อมต่อ PostgreSQL
docs/                    swagger ที่ generate แล้ว
```

## เริ่มต้นใช้งาน

1. ติดตั้ง Go 1.25+ และมี PostgreSQL รันอยู่
2. สร้างไฟล์ `.env` ที่ root:

   ```env
   DB_HOST=localhost
   DB_USERNAME=postgres
   DB_PASSWORD=your_password
   DB_NAME=simplebank
   DB_PORT=5432
   ```

3. รันเซิร์ฟเวอร์:

   ```bash
   go run ./cmd/api
   ```

เซิร์ฟเวอร์เปิดที่ `http://localhost:8080` — Swagger UI ที่ `http://localhost:8080/swagger/index.html`

## API

| Method | Path            | คำอธิบาย              |
|--------|-----------------|------------------------|
| POST   | `/accounts`     | สร้างบัญชี             |
| GET    | `/accounts`     | ดูบัญชีทั้งหมด         |
| GET    | `/accounts/:id` | ดูบัญชีตาม ID          |
| PUT    | `/accounts/:id` | แก้ไขบัญชี             |
| DELETE | `/accounts/:id` | ลบบัญชี                |
| POST   | `/transfers`    | โอนเงินระหว่างบัญชี    |

ตัวอย่าง:

```bash
curl -X POST localhost:8080/accounts \
  -H 'Content-Type: application/json' \
  -d '{"owner":"Mai","balance":1000,"currency":"THB"}'

curl -X POST localhost:8080/transfers \
  -H 'Content-Type: application/json' \
  -d '{"from_account_id":1,"to_account_id":2,"amount":100}'
```

## Regenerate Swagger

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/api/main.go
```
