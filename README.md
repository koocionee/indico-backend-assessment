# 🛒 Go Ordering Service (Indico Assessment)

## 📌 Overview

This project is a simple backend service built with **Go (Gin)** that handles:

* Ordering a product with limited stock
* Preventing overselling under high concurrency
* Providing order detail endpoint

---

## ⚙️ Tech Stack

* Go (Gin)
* PostgreSQL
* Docker & Docker Compose

---

## 🚀 How to Run

### 1. Clone Repository

```bash
git clone https://github.com/ciwanridwan/indico-backend-assessment.git
cd indico-backend-assessment
```

* After cloning the repository, dont forget to running 
```bash 
go mod tidy 
``` 
* This will automatically download all required Go modules (Gin, PostgreSQL driver, etc).

### 2. Run database with Docker

```bash
docker-compose up -d
```

---

### 3. Run Migrations

* This project uses golang-migrate

* Install Migrate CLI: 
```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

* Migrate command:
```bash
migrate -path migrations -database "postgres://indico_user:password123@localhost:5433/indico_db?sslmode=disable" up
```

* Rollback command: 
```bash
migrate -path migrations -database "postgres://indico_user:password123@localhost:5433/indico_db?sslmode=disable" down
```

---

### 4. Run Application (without Docker)

* First execute seeder for product and transaction
```bash
go run cmd/seeder/main.go
```

* Then, running the application with custom worker from env, default fallback set to 4
```bash
WORKERS=8 go run cmd/api/main.go
```

---

## 📦 API Endpoints

### ➤ Create Order

**POST /orders**

Request:

```json
{
  "productId": 1
  "quantity": 1,
  "buyer_id": "user-123"
}
```

Response:

```json
{
  "orderId": 1
}
```

Error:

```json
{
  "error": "OUT_OF_STOCK"
}
```

---

### ➤ Get Order Detail

**GET /orders/:id**

Response:

```json
{
  "orderId": 1,
  "productId": 1,
  "quantity": 1,
  "buyerId": "user-123"
}
```

---

## 🔒 Concurrency Handling

Stock is updated using an **atomic SQL query**:

```sql
UPDATE products
SET stock = stock - 1
WHERE id = $1 AND stock > 0
RETURNING id;
```

This ensures:

* No race condition
* No overselling
* Only available stock can be ordered

---

## 🧪 Load Test (500 Concurrent Requests)

### Tool: curl

* Execute in your terminal

```bash
for i in {1..500}; do
  curl -s -X POST http://localhost:8080/orders \
    -H "Content-Type: application/json" \
    -d "{\"product_id\":1,\"quantity\":1,\"buyer_id\":\"user-$i\"}" &
done
wait
```

---

### Verification

```sql
SELECT COUNT(*) FROM orders;
-- will not be more than 100, if quatity set 1, will pass to 100 rows
```

```sql
SELECT stock FROM products WHERE id = 1;
-- should be 0
```

---

### ✅ Expected Result

* Total Orders Created: **100**
* Remaining Stock: **0**
* Failed Requests: **400 (OUT_OF_STOCK)**

---

# 📌 Settlement Job
This feature implements a background job system that aggregates transaction data into daily settlements per merchant.

## 🚀 Overview
The system processes transactions in batches using concurrent workers, computes settlement data, stores results in the database, and generates a downloadable CSV file.

### ⚙️ Key Features
* Asynchronous job processing
* Batch processing (5,000 rows per batch)
* Worker pool with configurable concurrency
* Cursor-based pagination (no full table scan)
* Streaming aggregation (memory efficient)
* Idempotent upsert into settlements table
* CSV file generation
* Progress tracking
* Job cancellation support

---

## API Endpoint OF Settlements Job
1. Create Settlement Job
* POST /jobs/settlement

* Request
```bash
{
    "from": "2026-03-01",
    "to": "2026-04-30"
}
```

* Response 
```bash
{
  "job_id": "job_123",
  "status": "QUEUED"
}
```

2. Get Job Status
* GET /jobs/:id

* Response Running
```bash
{
    "file": "",
    "job_id": "6a1922c0-753b-4e88-9052-c65644f4d485",
    "processed": 80000,
    "progress": 24,
    "status": "RUNNING",
    "total": 329787
}
```

* Response Done 
```bash 
{
    "download_url": "/downloads/7d226b7e-a2c0-4455-8d9b-8ad153482731.csv",
    "file": "/tmp/settlements/7d226b7e-a2c0-4455-8d9b-8ad153482731.csv",
    "job_id": "7d226b7e-a2c0-4455-8d9b-8ad153482731",
    "processed": 900114,
    "progress": 100,
    "status": "DONE",
    "total": 900114
}
```

* Respon Cancelled 
```bash 
{
    "file": "",
    "job_id": "6a1922c0-753b-4e88-9052-c65644f4d485",
    "processed": 329787,
    "progress": 100,
    "status": "CANCELLED",
    "total": 329787
}
```

3. Cancel Job 
* POST /jobs/:id/cancel
```bash
Best-effort cancellation using context.Context
```

---

## 📂 CSV Output
* Location 
```bash
/tmp/settlements/<job_id>.csv
```

* Format
```bash 
merchant_id,date,gross,fee,net,txn_count
1,2025-01-01,100000,1000,99000,10
```

* Can download via 
```bash 
GET /downloads/<job_id>.csv
```

### ⚡ Concurrency Design
* Worker pool using Go channels:
```bash
jobQueue := make(chan JobBatch)
```

* Configurable workers via environment variable:
```bash
WORKERS=8
```
### 🔄 Processing Flow 
```bash 
Create Job
   ↓
Fetch transactions in batches (cursor-based)
   ↓
Send batches to worker pool
   ↓
Workers aggregate per (merchant_id, date)
   ↓
Stream results:
   → Upsert into DB
   → Write CSV
   ↓
Update progress
   ↓
Mark job as DONE
```

### ❌ Cancellation Flow
```bash
POST /jobs/:id/cancel
   ↓
Cancel context
   ↓
Workers stop between batches
   ↓
Job marked CANCELLED
```

## 🐳 Docker Setup

### docker-compose.yml includes:

* PostgreSQL

Run:

```bash
docker-compose up --build
```

---

## 🧩 Project Structure

```
cmd/
  api/main.go
  seeder/main.go
internal/
  handlers/
  services/
  repositories/
migrations/
```

---

## ✅ Notes

* Concurrency handled at DB level
* Clean architecture (handler → service → repository)
* Safe for high concurrent requests
