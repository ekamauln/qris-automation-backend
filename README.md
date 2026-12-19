# QRIS Automation Backend (Anuku)

Backend replikasi otomasi pembayaran QRIS statis (konsep Anuku) menggunakan Go, Gin, PostgreSQL, Casbin, Huma v2, dan Scalar.

## Fitur Utama

1. **Pembuatan Invoice dengan Kode Nominal Unik**:
   - Alokasi kode unik (`001` - `999`) secara atomik agar tidak terjadi bentrok nominal antara invoice aktif.
   - Status invoice lifecycle: `PENDING`, `PAID`, `EXPIRED`, `CANCELLED`, `LATE_PAYMENT_REVIEW`.
   - Dukungan idempotensi dengan header `Idempotency-Key`.
2. **Device Management & Android Listener Ingestion**:
   - Pairing device dengan kode 6-digit sekali pakai berbatas waktu.
   - Autentikasi device menggunakan token acak 256-bit (disimpan dalam bentuk SHA-256 hash).
   - Ingest payment notification event dengan deduplikasi `(device_id, device_event_id)` dan payload hash.
3. **Atomic Reconciliation (Matching Engine)**:
   - Pencocokan otomatis transaksi berdasarkan nominal total unik dalam PostgreSQL transaction (`FOR UPDATE`).
   - Penanganan kejadian ambigu atau pembayaran terlambat (*late payment*) ke antrean review manual.
4. **Outbox Webhook Engine**:
   - Signature HMAC-SHA256 pada header `X-Payment-Signature`, `X-Payment-Timestamp`, dan `X-Payment-Event`.
   - Retry otomatis dengan *exponential backoff* dan perlindungan anti-SSRF.
5. **Autentikasi & Otorisasi RBAC**:
   - Argon2id password hashing untuk akun admin.
   - JWT session tokens untuk Dashboard.
   - API Key (`csk_live_...`) untuk Public API.
   - Casbin RBAC engine untuk kontrol akses berbasis role (`admin`, `api_client`, `device`, `anonymous`).
6. **Dokumentasi API Terintegrasi**:
   - Menggunakan **Huma v2** untuk deklarasi tipe DTO request/response otomatis.
   - UI dokumentasi interaktif **Scalar** di endpoint `/docs`.
   - File OpenAPI 3.1 otomatis digenerate dan disimpan di folder [`/docs/openapi.json`](file:///home/nuxx/Projects/QRIS-automation/qris-automation-backend/docs/openapi.json) dan [`/docs/openapi.yaml`](file:///home/nuxx/Projects/QRIS-automation/qris-automation-backend/docs/openapi.yaml).

---

## Konfigurasi Environment (`.env`)

Konfigurasi untuk API dan Background Worker digabung dalam satu file [`.env`](file:///home/nuxx/Projects/QRIS-automation/qris-automation-backend/.env).

Contoh isi:
```env
APP_ENV=development
APP_NAME=qris-automation-api
APP_PORT=8080
APP_BASE_URL=http://localhost:8080
JWT_SECRET=supersecretkey...
STORAGE_DIR=./storage/qris

# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=qris-automation
DB_USER=postgres
DB_PASSWORD=postgres
DB_SSL_MODE=disable

# Worker
WORKER_ENABLED=true
EXPIRY_INTERVAL_SECONDS=10
MATCHING_INTERVAL_SECONDS=5
WEBHOOK_INTERVAL_SECONDS=5

# Business
UNIQUE_CODE_MIN=1
UNIQUE_CODE_MAX=999
DEFAULT_INVOICE_EXPIRY_SECONDS=900
WEBHOOK_MAX_RETRIES=5
WEBHOOK_TIMEOUT_SECONDS=10
```

---

## Menjalankan Aplikasi

### 1. Menjalankan API Server
```bash
go run cmd/api/main.go
```
- Akses Scalar API Documentation: `http://localhost:8080/docs`
- Akses OpenAPI Spec JSON: `http://localhost:8080/docs/openapi.json`
- Akses Health Check: `http://localhost:8080/health`

### 2. Menjalankan Background Worker Daemon
```bash
go run cmd/worker/main.go
```

### 3. Menjalankan Test Suite
```bash
go test -v ./...
```
