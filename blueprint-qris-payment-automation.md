# Blueprint Pengembangan QRIS Payment Automation

## Arsitektur Fungsional Anuku dengan QRIS Statis

**Versi:** 1.1\
**Tanggal:** 16 November 2026\
**Status:** Revisi teknis MVP (Integrasi Huma v2, Scalar, Casbin RBAC, Unified .env)\
**Model:** Personal payment automation\
**Stack:** Go, Gin, Huma v2, Scalar, Casbin, PostgreSQL, GORM, Flutter, Kotlin Android, SvelteKit

------------------------------------------------------------------------

## 1. Ringkasan Eksekutif

Dokumen ini menjadi acuan pengembangan platform otomasi pembayaran QRIS
statis yang meniru **alur dan kapabilitas produk** seperti Anuku:
invoice dibuat oleh backend, customer membayar melalui QRIS statis,
aplikasi Android mendeteksi notifikasi transaksi dari aplikasi
perbankan/e-wallet, backend melakukan rekonsiliasi, lalu status
pembayaran dan webhook diperbarui.

Istilah *cloning* dalam dokumen ini berarti membangun implementasi
independen dengan fungsi dan alur serupa. Dokumen ini tidak mengusulkan
menyalin kode sumber, merek, desain proprietary, API privat, atau materi
milik Anuku.

### 1.1 Sasaran MVP

1.  Pemilik sistem dapat mendaftarkan QRIS statis miliknya.
2.  Aplikasi eksternal dapat membuat invoice melalui REST API.
3.  Backend mengalokasikan nominal pembayaran unik untuk invoice yang
    masih aktif.
4.  Dashboard menampilkan QRIS, nominal, batas waktu, dan status
    invoice.
5.  Aplikasi Android menerima notifikasi pembayaran yang diizinkan
    pengguna.
6.  Flutter/Kotlin mengirim payment event ke backend secara aman.
7.  Backend mencocokkan event dengan invoice dan mencegah pemrosesan
    ganda.
8.  Backend mengirim webhook ketika pembayaran terkonfirmasi menurut
    aturan sistem.
9.  Pembayaran ambigu, terlambat, atau tidak dikenal masuk antrean
    pemeriksaan manual.

### 1.2 Batasan MVP

-   Satu pemilik akun/sistem (single-owner).
-   QRIS statis milik sendiri dan digunakan sesuai ketentuan
    PJP/acquirer.
-   Tidak menampung, menyimpan, memindahkan, atau mencairkan dana.
-   Tidak menerbitkan QRIS dinamis resmi.
-   Tidak mengakses sistem internal bank atau switching QRIS.
-   Tidak melakukan scraping atau otomasi login mobile banking.
-   Android Notification Listener hanya membaca notifikasi dari aplikasi
    yang dipilih secara eksplisit.
-   Notifikasi adalah sinyal untuk rekonsiliasi, bukan bukti settlement
    resmi yang setara dengan konfirmasi PJP.
-   Pembayaran dengan identitas/nominal yang tidak cukup harus
    memerlukan verifikasi manual.

------------------------------------------------------------------------

## 2. Prinsip Produk dan Asumsi

### 2.1 Model operasi

Platform adalah **payment automation / reconciliation tool** untuk
pemilik QRIS. Dana pembayaran tetap diproses oleh PJP/acquirer dan masuk
ke rekening/akun merchant sesuai pengaturan PJP.

Sebelum penggunaan nyata, pemilik wajib memastikan QRIS dan aktivitas
penerimaan pembayaran sesuai perjanjian merchant, ketentuan PJP, serta
peraturan yang berlaku. Jika produk dikembangkan untuk melayani merchant
lain, mengagregasi merchant, atau melakukan aktivitas
pemrosesan/penerusan dana, model regulasi dan kerja sama harus
dievaluasi ulang.

### 2.2 Perbedaan QRIS statis dan invoice

QRIS statis tidak menjadi QRIS dinamis hanya karena backend membuat
invoice. Pada flow MVP:

-   QRIS payload/gambar tetap sama untuk QRIS profile yang dipilih.
-   Invoice menyimpan nominal dasar dan nominal total yang harus
    dibayar.
-   Customer memindai QRIS dan memasukkan nominal total secara manual
    jika aplikasi pembayaran meminta nominal.
-   Backend mencocokkan notifikasi transaksi dengan invoice.
-   Nominal unik hanya alat rekonsiliasi; bukan identitas transaksi yang
    dijamin unik oleh jaringan QRIS.

### 2.3 Asumsi operasional

-   Android listener selalu terhubung ke internet secara berkala, tetapi
    sistem harus mendukung offline queue.
-   Notifikasi tiap bank/e-wallet memiliki format dan tingkat detail
    berbeda.
-   Sebagian aplikasi dapat tidak mengirim notifikasi, menyamarkan
    nominal, atau mengubah format.
-   Android OEM dapat membatasi proses background dan pengiriman data.
-   Satu event bisa diterima lebih dari sekali.
-   Customer dapat salah memasukkan nominal atau membayar setelah
    invoice kedaluwarsa.

------------------------------------------------------------------------

## 3. Ruang Lingkup Fitur

  -----------------------------------------------------------------------
  Area                    MVP                     Tahap lanjutan
  ----------------------- ----------------------- -----------------------
  Single owner            Ya                      Multi-user dengan role

  QRIS profile            Upload dan validasi     Multi-profile/routing
                          dasar                   

  Invoice                 Create, read, cancel,   Recurring/bulk
                          expire                  

  Nominal unik            Reservation dengan lock Advanced allocation

  Android listener        Whitelist package +     Parser tambahan per
                          parser                  aplikasi

  Payment event           Ingest, dedupe, audit   Integrasi sumber resmi

  Matching                Exact amount + time     Reference/merchant
                          window                  identity scoring

  Manual review           Ya                      Approval workflow

  Webhook                 HMAC + retry            Multiple destinations

  Dashboard               Overview dan tabel      Analytics lanjutan

  API key                 Ya                      Scope granular

  Device management       Satu/perangkat terbatas Multi-device failover
  -----------------------------------------------------------------------

### 3.1 Di luar ruang lingkup

-   Wallet atau saldo customer.
-   Payout/disbursement.
-   Refund otomatis.
-   QRIS acquiring.
-   Settlement atau transfer dana.
-   KYC merchant skala platform.
-   Dukungan semua aplikasi bank sejak hari pertama.
-   Jaminan deteksi pembayaran 100%.

------------------------------------------------------------------------

## 4. Arsitektur Sistem

### 4.1 Gaya arsitektur

Gunakan **modular monolith** untuk backend. Pisahkan modul berdasarkan
domain, tetapi deploy sebagai satu API dan satu worker (dapat memakai
binary yang sama dengan mode berbeda). Ini lebih sederhana daripada
microservices untuk penggunaan personal.

### 4.2 Diagram konteks

``` mermaid
flowchart TB
    Customer[Customer]
    External[Website / Aplikasi Pemilik]
    Dashboard[SvelteKit Dashboard]
    Android[Flutter Android App]
    Native[Kotlin NotificationListenerService]
    Bank[Mobile Banking / E-wallet]
    API[Go Gin API]
    Worker[Go Background Workers]
    DB[(PostgreSQL)]
    Storage[(Private QRIS Storage)]

    Customer --> Bank
    Customer --> External
    External -->|REST API| API
    API --> DB
    API --> Storage
    Dashboard -->|HTTPS API| API
    Bank -->|Notifikasi OS| Native
    Native --> Android
    Android -->|Authenticated event API| API
    API --> DB
    Worker <--> DB
    Worker -->|Webhook| External
```

### 4.3 Komponen

  Komponen          Teknologi               Tanggung jawab
  ----------------- ----------------------- -------------------------------------
  API Engine        Go + Gin + Huma v2      REST API typed handlers, OpenAPI 3.1 generation, validasi DTO
  Documentation     Scalar + OpenAPI        Interactive UI di `/docs`, auto-export `/docs/openapi.json` & `.yaml`
  Authorization     Casbin (RBAC)           Access control role (`admin`, `api_client`, `device`, `anonymous`)
  Domain services   Go (Layered Arch)       Invoice allocation, atomic matching, outbox webhook
  ORM               GORM                    Akses database PostgreSQL
  Database          PostgreSQL              Data transaksi, audit, outbox, dan lock atomik
  Worker            Go                      Expiration worker, matching worker, webhook retry daemon
  Configuration     Unified .env            Satu file konfigurasi bersama untuk API dan Worker
  Android UI        Flutter                 Pairing, konfigurasi, status listener
  Android native    Kotlin                  NotificationListenerService
  Dashboard         SvelteKit               Administrasi dan monitoring
  File storage      Local private storage   QRIS image (`/storage/qris`)
  Reverse proxy     Caddy                   HTTPS dan routing

### 4.4 Aturan arsitektur

1.  Backend adalah sumber kebenaran untuk status invoice.
2.  Flutter tidak boleh mengubah invoice menjadi `PAID`.
3.  Browser/dashboard tidak boleh mengirim payment event seolah-olah
    berasal dari bank.
4.  Event Android harus diautentikasi, dideduplikasi, dan diaudit.
5.  Webhook hanya dibuat setelah perubahan status berhasil commit ke
    database.
6.  Matching dan perubahan status harus atomik di dalam database
    transaction.
7.  Semua nominal disimpan sebagai integer rupiah (`BIGINT`), bukan
    floating point.

------------------------------------------------------------------------

## 5. Arsitektur Android Listener

### 5.1 Pembagian Flutter dan Kotlin

**Flutter (Dart):** - Login dan pairing perangkat. - Konfigurasi API
base URL. - Memeriksa status Notification Access. - Memilih aplikasi
sumber notifikasi yang diizinkan. - Menampilkan status listener dan
koneksi. - Melihat event yang terdeteksi dan status upload. -
Menampilkan instruksi pengaturan baterai/background.

**Kotlin (Android native):** - Implementasi
`NotificationListenerService`. - Menerima callback notifikasi yang
diposting/dihapus. - Membaca package name, title, text, timestamp dan
metadata minimum. - Menjalankan parser berdasarkan package yang
diizinkan. - Menulis event ke antrean lokal. - Menyediakan event ke
Flutter atau mengirimkannya melalui repository native. - Melaporkan
status service.

Gunakan Platform Channels atau Pigeon untuk komunikasi Flutter--Kotlin.
Jangan mengandalkan plugin generik sebelum memastikan ia mendukung
service lifecycle yang dibutuhkan.

### 5.2 Notification flow

``` mermaid
flowchart TD
    A[Notification posted by Android] --> B[NotificationListenerService]
    B --> C{Package in user whitelist?}
    C -->|No| X[Ignore]
    C -->|Yes| D[Extract minimum fields]
    D --> E[Parser for source app]
    E --> F{Recognized payment notification?}
    F -->|No| G[Diagnostic result only]
    F -->|Yes| H[Normalize payment event]
    H --> I[Generate stable local event ID]
    I --> J[Persist encrypted local queue]
    J --> K[Upload to backend]
    K --> L{Backend accepted?}
    L -->|No| M[Retry with backoff]
    M --> K
    L -->|Yes| N[Mark delivered]
```

### 5.3 Data event yang dinormalisasi

``` json
{
  "event_id": "UUID",
  "source_package": "com.example.bank",
  "event_type": "PAYMENT_IN",
  "amount": 50137,
  "currency": "IDR",
  "transaction_reference": null,
  "occurred_at": "2026-11-16T08:35:12+07:00",
  "parser_id": "example-bank",
  "parser_version": "1.0.0",
  "confidence": 0.85
}
```

`confidence` adalah ukuran kualitas ekstraksi/parser, bukan bukti final
bahwa dana telah diterima.

### 5.4 Parser strategy

Setiap aplikasi sumber harus memiliki parser terpisah. Parser hanya
boleh mengklasifikasikan notifikasi yang formatnya telah diuji.

``` text
android/
  app/src/main/kotlin/.../
    listener/
      PaymentNotificationListener.kt
      NotificationFilter.kt
      EventNormalizer.kt
      LocalEventQueue.kt
    parser/
      NotificationParser.kt
      ExampleBankParser.kt
      ExampleWalletParser.kt
```

Parser wajib: - Menguji variasi bahasa dan format nominal. - Menolak
notifikasi yang tidak cukup jelas. - Menangani pemisah ribuan/desimal
secara eksplisit. - Tidak menebak nominal jika parsing gagal. -
Menyimpan versi parser untuk audit. - Tidak mengumpulkan OTP, PIN,
password, saldo, atau notifikasi yang tidak relevan.

### 5.5 Offline queue dan keandalan

-   Simpan event sebelum mencoba upload.
-   Gunakan ID event stabil agar retry tidak membuat event baru.
-   Retry dengan exponential backoff dan jitter.
-   Tandai delivered hanya setelah backend mengonfirmasi event
    tersimpan.
-   Pertahankan event yang gagal sampai retensi berakhir atau pengguna
    menghapusnya.
-   Tampilkan jumlah event yang menunggu upload.
-   Kirim heartbeat berkala.
-   Jelaskan bahwa Android/OEM dapat menghentikan atau membatasi
    background service.

### 5.6 Device authentication

-   Pairing dimulai dari dashboard dengan kode sekali pakai, masa
    berlaku pendek.
-   Backend menukar pairing code dengan device token acak minimal
    256-bit.
-   Simpan token di Android Keystore melalui secure storage yang sesuai.
-   Backend hanya menyimpan hash token.
-   Sediakan revoke device dan rotasi token.
-   Jangan menanam API key public di APK.

------------------------------------------------------------------------

## 6. Desain Database

Gunakan UUID primary key, `TIMESTAMPTZ`, `BIGINT` untuk nominal rupiah,
dan migration SQL yang terversi.

### 6.1 Tabel

  Tabel                    Tujuan
  ------------------------ ------------------------------------
  `users`                  Pemilik sistem
  `sessions`               Sesi dashboard
  `api_keys`               Kredensial aplikasi pemanggil
  `qris_profiles`          QRIS statis yang terdaftar
  `android_devices`        Perangkat listener
  `device_pairing_codes`   Pairing sekali pakai
  `invoices`               Tagihan pembayaran
  `payment_events`         Event notifikasi yang diterima
  `payment_matches`        Hasil dan riwayat matching
  `webhook_endpoints`      Endpoint callback
  `webhook_deliveries`     Pengiriman dan retry
  `audit_logs`             Audit tindakan sensitif
  `idempotency_keys`       Idempotensi request create invoice
  `system_settings`        Konfigurasi global

### 6.2 Kolom inti yang disarankan

**`qris_profiles`** - `id UUID PK` - `name` - `merchant_label` -
`qr_payload` (jika diperlukan dan aman) - `image_path` - `is_active` -
`created_at`, `updated_at`

**`android_devices`** - `id UUID PK` - `name` - `device_token_hash` -
`platform` - `app_version` - `last_seen_at` -
`notification_access_enabled` - `status` - `revoked_at`

**`invoices`** - `id UUID PK` - `invoice_number UNIQUE` -
`external_id` - `qris_profile_id FK` - `base_amount BIGINT` -
`unique_code INTEGER` - `total_amount BIGINT` - `currency` -
`description` - `status` - `created_at` - `expired_at` - `paid_at` -
`paid_event_id` (nullable) - `idempotency_key`

**`payment_events`** - `id UUID PK` - `device_id FK` -
`device_event_id` - `source_package` - `amount BIGINT NULL` -
`currency` - `transaction_reference NULL` - `occurred_at` -
`received_at` - `parser_id` - `parser_version` - `confidence` -
`processing_status` - `payload_hash` - `redacted_metadata JSONB`

**`payment_matches`** - `id UUID PK` - `invoice_id FK` -
`payment_event_id FK` - `match_status` - `match_reason` - `matched_at` -
`reviewed_by NULL` - `reviewed_at NULL`

**`webhook_deliveries`** - `id UUID PK` - `event_id` -
`endpoint_id FK` - `invoice_id FK` - `status` - `attempt_count` -
`next_attempt_at` - `last_http_status` - `last_error` - `delivered_at`

### 6.3 Constraint dan index

-   Unique: `invoices.invoice_number`.
-   Unique: `(device_id, device_event_id)` pada `payment_events`.
-   Unique: `idempotency_keys` sesuai scope API key.
-   Unique: `payment_matches.payment_event_id` untuk mencegah satu event
    dipakai dua invoice.
-   Partial unique index untuk satu invoice yang memiliki satu
    pembayaran sukses.
-   Index: `invoices(status, total_amount, expired_at)`.
-   Index: `payment_events(processing_status, occurred_at)`.
-   Index: `webhook_deliveries(status, next_attempt_at)`.

Jangan mengandalkan validasi aplikasi saja; aturan integritas penting
harus ditegakkan oleh database.

------------------------------------------------------------------------

## 7. Invoice Engine dan Nominal Unik

### 7.1 Alur create invoice

1.  Validasi API key dan request.
2.  Validasi `amount` sebagai integer positif.
3.  Periksa idempotency key.
4.  Pilih QRIS profile aktif.
5.  Alokasikan kode unik yang belum dipakai oleh invoice aktif.
6.  Hitung `total_amount = base_amount + unique_code`.
7.  Pastikan total masih dalam batas transaksi yang berlaku.
8.  Simpan invoice dan reservation dalam satu transaction.
9.  Kembalikan invoice, QRIS image URL, nominal dan expiry.

### 7.2 Alokasi kode unik

Jangan menggunakan random tanpa constraint. Lakukan reservation secara
atomik menggunakan transaction dan row/advisory lock atau tabel
reservation khusus.

Aturan: - Kode unik dapat dikonfigurasi, misalnya 001--999. - Kode tidak
boleh dipakai oleh invoice aktif lain dengan nominal total sama. -
Expired/cancelled invoice melepaskan reservation setelah kebijakan masa
tenggang. - Jika ruang kode habis, tolak pembuatan invoice dengan error
yang jelas. - Jangan menjanjikan bahwa kode unik menghilangkan seluruh
risiko salah matching.

### 7.3 Batas nominal

Validasi batas transaksi berdasarkan ketentuan QRIS/PJP terkini,
termasuk apakah batas berlaku terhadap nominal pembayaran total. Jangan
hardcode batas regulasi tanpa konfigurasi dan pemeriksaan berkala.

### 7.4 Invoice states

``` mermaid
stateDiagram-v2
    [*] --> PENDING
    PENDING --> PAID: Unique valid match
    PENDING --> EXPIRED: Expiry worker
    PENDING --> CANCELLED: Owner/API cancel
    EXPIRED --> LATE_PAYMENT_REVIEW: Payment event arrives
    CANCELLED --> LATE_PAYMENT_REVIEW: Payment event arrives
    LATE_PAYMENT_REVIEW --> PAID: Manual verified
    LATE_PAYMENT_REVIEW --> REJECTED: Not applicable / invalid
```

Invoice yang telah `PAID` tidak boleh kembali menjadi `PENDING`.
Perubahan manual harus tercatat di audit log dan tidak boleh menghapus
histori.

------------------------------------------------------------------------

## 8. Payment Event Ingestion dan Reconciliation

### 8.1 Ingestion

Saat backend menerima event: 1. Autentikasi device token. 2. Validasi
ukuran dan skema payload. 3. Validasi package terhadap whitelist. 4.
Deduplicate berdasarkan device dan event ID. 5. Simpan event secara
durable. 6. Kembalikan `RECEIVED`. 7. Jalankan matcher melalui worker.

HTTP 200/202 hanya berarti event diterima backend, bukan pembayaran
sudah `PAID`.

### 8.2 Matching rules

Urutan pemeriksaan: 1. Event belum pernah diproses. 2. Nominal dan mata
uang valid. 3. Jenis notifikasi terklasifikasi sebagai pembayaran masuk.
4. Sumber notifikasi termasuk sumber yang diizinkan. 5. Kandidat invoice
memiliki nominal total yang sama. 6. Waktu transaksi masuk akal terhadap
waktu invoice. 7. Invoice belum dibayar. 8. Event belum dipakai untuk
invoice lain. 9. Referensi transaksi/merchant identity diperiksa jika
tersedia. 10. Jika hanya ada satu kandidat dan seluruh aturan lolos,
auto-match sesuai kebijakan pemilik.

### 8.3 Hasil matching

  Status                  Arti                          Tindakan
  ----------------------- ----------------------------- --------------------------
  `MATCHED`               Satu kandidat valid           Konfirmasi sesuai policy
  `UNMATCHED`             Tidak ada kandidat            Manual review
  `AMBIGUOUS`             Lebih dari satu kandidat      Manual review
  `REJECTED`              Event tidak valid             Audit
  `LATE_PAYMENT_REVIEW`   Event setelah expiry/cancel   Manual review
  `DUPLICATE`             Event duplikat                Abaikan pemrosesan ulang

### 8.4 Atomic confirmation

Dalam satu PostgreSQL transaction: - Lock event dan invoice. - Pastikan
keduanya masih eligible. - Insert payment match. - Update invoice
menjadi `PAID`. - Set `paid_at` dan `paid_event_id`. - Insert webhook
outbox/delivery job. - Commit.

Gunakan conditional update atau row lock untuk mencegah dua worker
mengonfirmasi invoice yang sama.

### 8.5 Keterbatasan nominal matching

Nominal unik bukan identitas transaksi QRIS. Risiko: - Dua pembayaran
bernilai sama. - Customer salah memasukkan nominal. - Notifikasi tidak
memuat referensi. - Notifikasi terlambat. - Notifikasi palsu atau format
tidak dikenali. - Satu invoice dibayar lebih dari sekali.

Karena itu, event yang ambigu tidak boleh auto-confirm. Sediakan halaman
Unmatched/Review dan rekonsiliasi terhadap mutasi atau kanal resmi PJP
bila tersedia.

------------------------------------------------------------------------

## 9. API Specification

Base URL contoh: `https://payment.example.com`

### 9.1 Documentation & System Endpoints

  Method   Endpoint               Fungsi
  -------- ---------------------- ----------------------------------------------------
  `GET`    `/docs`                Interactive API Reference UI (Scalar)
  `GET`    `/docs/openapi.json`   OpenAPI 3.1 JSON Specification (Auto-generated)
  `GET`    `/docs/openapi.yaml`   OpenAPI 3.1 YAML Specification (Auto-generated)
  `GET`    `/health`              Health check & version status
  `GET`    `/qris/image/{file}`   Static QRIS image file serving

### 9.2 Public API (Client Integration)

  Method   Endpoint                     Fungsi
  -------- ---------------------------- ------------------------------------------
  `POST`   `/api/v1/invoices`           Buat invoice & alokasi nominal unik atomik
  `GET`    `/api/v1/invoices/{id}`      Detail invoice (UUID atau invoice number)
  `GET`    `/api/v1/invoices/{id}/status` Status polling invoice
  `POST`   `/api/v1/invoices/{id}/cancel` Batalkan invoice & rilis kode unik
  `GET`    `/api/v1/transactions`      Riwayat transaksi dengan pagination
  `GET`    `/api/v1/qris`              QRIS aktif yang dapat dipakai

Semua endpoint public memerlukan API key (header `X-API-Key` atau `Authorization: Bearer csk_...`). Terapkan rate limit, scope, dan idempotency (`Idempotency-Key`).

### 9.3 Internal Device API (Android Listener)

  Method   Endpoint                        Fungsi
  -------- ------------------------------- -------------------------------------------
  `POST`   `/internal/devices/pair`        Tukar 6-digit pairing code dengan device token
  `POST`   `/internal/devices/refresh`     Rotasi device token
  `POST`   `/internal/devices/heartbeat`   Heartbeat & status notification access
  `POST`   `/internal/payment-events`      Upload notifikasi event pembayaran bank
  `GET`    `/internal/devices/config`      Ambil konfigurasi & package whitelist bank
  `POST`   `/internal/devices/revoke`      Revoke perangkat

Endpoint internal memerlukan Device Token pada header `X-Device-Token` (kecuali `/internal/devices/pair` yang bersifat publik dengan kode sekali pakai).

### 9.4 Dashboard & Admin API (SvelteKit)

  Method       Endpoint                      Fungsi
  ------------ ----------------------------- --------------------------------------------
  `POST`       `/auth/login`                 Login admin & penerbitan token JWT sesi
  `POST`       `/admin/api-keys`             Buat API Key baru (`csk_live_...`)
  `GET`        `/admin/api-keys`             Daftar API Key
  `DELETE`     `/admin/api-keys/{id}`        Revoke API Key
  `POST`       `/admin/qris`                 Tambah profil QRIS baru (upload gambar)
  `GET`        `/admin/qris`                 Daftar profil QRIS
  `PUT`        `/admin/qris/{id}/activate`   Set profil QRIS menjadi aktif
  `POST`       `/admin/devices/pairing-code` Generate 6-digit pairing code
  `GET`        `/admin/devices`              Status & daftar perangkat Android
  `POST`       `/admin/devices/{id}/revoke`  Revoke perangkat Android oleh admin
  `GET`        `/admin/invoices`             Daftar invoice & pencarian/filter
  `GET`        `/admin/payment-events`       Daftar payment event dari listener
  `POST`       `/admin/events/{id}/review`   Review manual event (`CONFIRM` / `REJECT`)
  `POST`       `/admin/webhooks`             Daftarkan webhook target callback
  `GET`        `/admin/webhooks`             Daftar webhook target
  `DELETE`     `/admin/webhooks/{id}`        Hapus webhook target
  `GET`        `/admin/webhooks/deliveries`  Log antrean pengiriman & retry webhook
  `GET`        `/dashboard/summary`          Metrik ringkasan untuk dashboard

Semua endpoint admin dilindungi oleh autentikasi JWT dan otorisasi role `admin` melalui Casbin RBAC middleware.

### 9.4 Create invoice example

Request:

``` http
POST /api/v1/invoices
Authorization: Bearer <API_KEY>
Idempotency-Key: order-12345
Content-Type: application/json
```

``` json
{
  "external_id": "ORDER-12345",
  "amount": 50000,
  "description": "Pembelian produk A",
  "expires_in": 900
}
```

Response:

``` json
{
  "success": true,
  "data": {
    "id": "invoice-uuid",
    "invoice_number": "INV-20261116-00001",
    "external_id": "ORDER-12345",
    "amount": 50000,
    "unique_code": 137,
    "total_amount": 50137,
    "currency": "IDR",
    "status": "PENDING",
    "qr_image_url": "https://payment.example.com/qr/invoice-uuid",
    "expired_at": "2026-11-16T09:00:00+07:00"
  }
}
```

### 9.5 Payment event example

``` json
{
  "event_id": "device-event-uuid",
  "source_package": "com.example.bank",
  "event_type": "PAYMENT_IN",
  "amount": 50137,
  "currency": "IDR",
  "transaction_reference": null,
  "occurred_at": "2026-11-16T08:35:12+07:00",
  "parser_id": "example-bank",
  "parser_version": "1.0.0",
  "confidence": 0.85
}
```

### 9.6 API error format

``` json
{
  "success": false,
  "error": {
    "code": "INVOICE_AMOUNT_UNAVAILABLE",
    "message": "No unique payment amount is currently available."
  }
}
```

------------------------------------------------------------------------

## 10. Webhook Engine

### 10.1 Event types

-   `payment.success`
-   `payment.unmatched` (opsional, internal/private)
-   `payment.review_required` (opsional)
-   `invoice.expired`
-   `invoice.cancelled`

### 10.2 Success payload

``` json
{
  "id": "evt_uuid",
  "type": "payment.success",
  "created_at": "2026-11-16T08:35:12+07:00",
  "data": {
    "invoice_id": "invoice-uuid",
    "invoice_number": "INV-20261116-00001",
    "external_id": "ORDER-12345",
    "amount": 50000,
    "paid_amount": 50137,
    "currency": "IDR",
    "status": "PAID",
    "paid_at": "2026-11-16T08:35:12+07:00"
  }
}
```

### 10.3 Signature

Gunakan HMAC-SHA256 atas raw request body. Kirim: - `X-Payment-Event` -
`X-Payment-Timestamp` - `X-Payment-Signature`

Penerima harus memverifikasi signature dengan constant-time comparison,
memeriksa timestamp/replay window, dan menyimpan event ID agar callback
duplikat aman.

### 10.4 Retry

Contoh kebijakan awal: - Percobaan pertama: segera. - Retry berikutnya:
30 detik, 2 menit, 10 menit, 30 menit, 2 jam. - Timeout request: 10
detik. - Respons 2xx: sukses. - Respons non-2xx/timeout: retry sampai
batas. - Setelah batas: `DEAD` dan tampilkan di dashboard.

Gunakan PostgreSQL outbox/job table dengan `FOR UPDATE SKIP LOCKED`.
Jangan mengirim webhook di dalam transaksi database utama.

------------------------------------------------------------------------

## 11. Dashboard SvelteKit

### 11.1 Navigasi

1.  Overview
2.  QRIS Profiles
3.  Invoices
4.  Payment Events
5.  Unmatched / Review
6.  Android Devices
7.  Webhooks
8.  API Keys
9.  Audit Logs
10. Settings

### 11.2 Overview metrics

-   Invoice hari ini.
-   Total nominal invoice.
-   Pembayaran terkonfirmasi.
-   Invoice pending.
-   Event unmatched/ambiguous.
-   Webhook gagal.
-   Status perangkat listener.
-   Waktu heartbeat terakhir.

### 11.3 Device page

Tampilkan: - Nama perangkat. - App version. - Status online/offline
berdasarkan heartbeat. - Notification Access granted/disabled. - Package
whitelist. - Last seen. - Pending upload count. - Tombol revoke device.

### 11.4 Review page

Operator dapat: - Melihat event yang tidak cocok. - Melihat alasan
matching gagal. - Membandingkan nominal dan waktu kandidat. - Memasukkan
bukti/referensi pemeriksaan. - Menyetujui atau menolak secara manual. -
Melihat audit trail.

Manual confirmation harus membutuhkan tindakan eksplisit dan alasan.
Jangan menyediakan tombol yang dapat mengubah event arbitrer menjadi
paid tanpa pemeriksaan.

------------------------------------------------------------------------

## 12. Security dan Privacy

### 12.1 Backend

-   HTTPS wajib.
-   Password dashboard di-hash menggunakan Argon2id.
-   Session cookie `HttpOnly`, `Secure`, `SameSite`.
-   API key ditampilkan sekali dan hanya hash disimpan.
-   Device token acak minimal 256-bit dan hash disimpan.
-   Webhook secret dienkripsi saat tersimpan.
-   Rate limiting.
-   Request body size limit.
-   Validasi input.
-   Audit log untuk perubahan status dan konfigurasi.
-   Database hanya di private network.
-   Backup terenkripsi dan uji restore.

### 12.2 Android

-   Minta Notification Access secara eksplisit.
-   Jelaskan tujuan dan jenis data yang dikumpulkan.
-   Whitelist package sumber notifikasi.
-   Jangan membaca OTP/PIN/password.
-   Jangan mengambil notifikasi pribadi yang tidak relevan.
-   Minimalkan penyimpanan raw text.
-   Enkripsi antrean lokal.
-   Token disimpan menggunakan Android Keystore-backed storage.
-   Sediakan revoke dan clear local data.
-   Jangan menyatakan listener selalu aktif 24/7.

### 12.3 Webhook SSRF protection

Karena pemilik dapat memasukkan callback URL: - Izinkan HTTPS saja pada
production. - Blok alamat loopback, private IP, link-local, metadata IP,
dan skema non-HTTP. - Validasi DNS dan alamat hasil resolusi. - Cegah
DNS rebinding. - Batasi redirect atau nonaktifkan redirect. - Batasi
timeout dan ukuran response. - Jangan meneruskan credential internal.

### 12.4 Data retention

Tetapkan kebijakan retensi untuk: - Notification metadata. - Payment
events. - Audit logs. - Webhook payload. - Local Android queue.

Simpan data sesedikit mungkin dan berikan kemampuan penghapusan sesuai
kebutuhan hukum/operasional.

------------------------------------------------------------------------

## 13. Deployment

### 13.1 Topologi

``` mermaid
flowchart TB
    Internet --> Proxy[Caddy / Reverse Proxy]
    Proxy --> API[Go API :8080]
    Proxy --> Web[SvelteKit :3000]
    API --> DB[(PostgreSQL :5432)]
    Worker[Go Worker] <--> DB
    API --> Storage[Private QRIS Storage]
    Android[Android Device] -->|Outbound HTTPS| Proxy
```

### 13.2 Spesifikasi awal

Untuk penggunaan personal dengan volume rendah: - 2 vCPU. - RAM 2--4
GB. - SSD 30--50 GB. - PostgreSQL. - Linux server. - Backup harian. -
Monitoring disk, memory, database, dan worker.

Sesuaikan berdasarkan jumlah invoice, retensi event, dan log.

### 13.3 Service

Jalankan: - `qris-api.service` - `qris-worker.service` -
`qris-dashboard.service` - `postgresql.service` - `caddy.service`

Gunakan user Linux non-root, environment file dengan permission ketat,
dan direktori storage yang tidak dapat diakses langsung dari web.

------------------------------------------------------------------------

## 14. Struktur Repository

Gunakan tiga repository terpisah.

### 14.1 Backend

``` text
qris-automation-backend/
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── worker/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── database/
│   │   └── database.go
│   ├── middleware/
│   │   ├── auth.go
│   │   └── cors.go
│   ├── platform/
│   │   ├── casbin/
│   │   ├── crypto/
│   │   ├── docserver/
│   │   ├── jwt/
│   │   ├── storage/
│   │   └── webhook/
│   ├── modules/
│   │   ├── audit/
│   │   ├── auth/
│   │   ├── dashboard/
│   │   ├── device/
│   │   ├── invoice/
│   │   ├── payment/
│   │   ├── qris/
│   │   └── webhook/
│   └── workers/
│       └── workers.go
├── docs/
│   ├── openapi.json
│   ├── openapi.yaml
│   └── README.md
├── storage/
│   └── qris/
├── tests/
├── .env
├── go.mod
├── go.sum
└── README.md
```

### 14.2 Flutter Android

``` text
qris-automation-mobile/
├── lib/
│   ├── app/
│   ├── core/
│   ├── features/
│   │   ├── pairing/
│   │   ├── listener/
│   │   ├── event_history/
│   │   └── settings/
│   └── main.dart
├── android/
│   └── app/src/main/kotlin/
│       └── .../listener/
├── test/
└── pubspec.yaml
```

### 14.3 Dashboard

``` text
qris-automation-dashboard/
├── src/
│   ├── lib/
│   ├── routes/
│   └── app.html
├── static/
├── tests/
└── package.json
```

### 14.4 Dokumentasi bersama

``` text
docs/
├── 01-overview.md
├── 02-architecture.md
├── 03-database-erd.md
├── 04-payment-flow.md
├── 05-android-listener.md
├── 06-payment-matching.md
├── 07-api-specification.md
├── 08-webhook-specification.md
├── 09-security-privacy.md
├── 10-deployment.md
└── 11-testing.md
```

------------------------------------------------------------------------

## 15. Development Roadmap

Estimasi berikut adalah perkiraan untuk satu developer yang telah
memahami stack terkait. Waktu pengujian parser pada aplikasi bank nyata
dapat mengubah jadwal.

  Milestone   Aktivitas                                       Estimasi
  ----------- ------------------------------------------- ------------
  M1          Backend foundation, config, DB, auth           4--5 hari
  M2          QRIS management dan invoice engine             4--5 hari
  M3          Flutter app, native listener, local queue     7--10 hari
  M4          Event ingestion dan matching engine            4--6 hari
  M5          Webhook outbox dan retry                       3--4 hari
  M6          SvelteKit dashboard                            5--7 hari
  M7          E2E test, security, deployment                 4--5 hari

### Milestone 1 --- Backend foundation

Deliverables: - Go module. - Gin router. - Config loader. - PostgreSQL
connection. - GORM models. - SQL migrations. - Logger. - Error
response. - Health/readiness endpoints. - Dashboard auth. - API key
management.

Acceptance: - Aplikasi dapat start melalui systemd. - Migration dapat
dijalankan dan rollback. - Database readiness teruji. - Auth dan API key
berjalan.

### Milestone 2 --- QRIS dan invoice

Deliverables: - Upload QRIS. - Validasi file dan payload dasar. - QRIS
profile CRUD. - Create invoice. - Unique amount reservation. - Invoice
expiry worker. - QR image delivery. - Invoice status endpoint.

Acceptance: - Dua invoice aktif tidak memperoleh total nominal yang
sama. - Idempotency key mencegah invoice ganda. - Invoice expiry
konsisten.

### Milestone 3 --- Android listener

Deliverables: - Flutter pairing screen. - Kotlin notification
listener. - Permission status. - Package whitelist. - Parser
interface. - Local encrypted queue. - Upload worker. - Heartbeat.

Acceptance: - Notifikasi dari package yang diizinkan dapat diuji. -
Package yang tidak diizinkan diabaikan. - Event tetap tersimpan saat
offline. - Event terkirim setelah koneksi pulih.

### Milestone 4 --- Payment reconciliation

Deliverables: - Payment event endpoint. - Device auth. -
Deduplication. - Matching worker. - Ambiguous/unmatched review. - Atomic
invoice confirmation. - Audit log.

Acceptance: - Event duplikat tidak memproses invoice dua kali. -
Multiple candidate tidak auto-confirm. - Late payment masuk review. -
Status invoice hanya berubah melalui service backend.

### Milestone 5 --- Webhook

Deliverables: - Outbox. - HMAC signature. - Retry. - Delivery history. -
Manual resend.

Acceptance: - Webhook terkirim setelah transaksi commit. - Retry tidak
membuat event bisnis baru. - Signature dapat diverifikasi.

### Milestone 6 --- Dashboard

Deliverables: - Overview. - QRIS CRUD. - Invoice list/detail. - Payment
event list. - Review queue. - Device status. - Webhook log. - API key
management.

Acceptance: - Semua data berasal dari API. - Aksi sensitif memiliki
konfirmasi dan audit. - Tidak ada status pembayaran yang dapat diubah
hanya dari client.

### Milestone 7 --- Production

Deliverables: - E2E test. - Backup/restore. - Security review. -
Monitoring. - Deployment runbook. - Dokumentasi operasional.

Acceptance: - Satu pembayaran nyata yang valid dapat ditangkap dan
diverifikasi. - Status invoice dan webhook konsisten. - Kegagalan
listener dapat diketahui. - Restore backup berhasil diuji.

------------------------------------------------------------------------

## 16. Testing Plan

### 16.1 Invoice tests

-   Nominal valid/tidak valid.
-   Kode unik tersedia/habis.
-   Dua request bersamaan.
-   Idempotency key sama.
-   Expiration.
-   Cancel.
-   QRIS profile inactive.
-   Batas nominal.

### 16.2 Matching tests

-   Exact amount, satu kandidat.
-   Nominal tidak cocok.
-   Beberapa kandidat.
-   Event duplikat.
-   Event tanpa nominal.
-   Event tanpa waktu.
-   Event terlambat.
-   Invoice expired.
-   Invoice telah paid.
-   Dua worker memproses event bersamaan.
-   Dua event membayar invoice sama.

### 16.3 Android tests

-   Notification Access aktif/nonaktif.
-   Aplikasi sumber ditutup.
-   Perangkat standby.
-   Reboot.
-   Offline/online.
-   Format nominal berbeda.
-   Notifikasi tanpa nominal.
-   Notifikasi bukan pembayaran.
-   Parser version upgrade.
-   Local queue recovery.

### 16.4 Webhook tests

-   HTTP 200.
-   HTTP 4xx/5xx.
-   Timeout.
-   DNS failure.
-   Redirect.
-   Invalid TLS.
-   Duplicate delivery.
-   Invalid signature.
-   SSRF attempts.

### 16.5 Definition of Done MVP

MVP dapat dinyatakan siap uji operasional apabila: 1. Invoice dapat
dibuat dengan nominal yang dialokasikan secara aman. 2. QRIS statis
dapat ditampilkan kepada customer. 3. Android menerima notifikasi yang
didukung. 4. Event tersimpan secara durable dan dapat dideduplikasi. 5.
Matching hanya auto-confirm jika aturan yang ditetapkan terpenuhi. 6.
Event ambigu/unmatched tersedia untuk pemeriksaan. 7. Invoice paid
memicu webhook yang ditandatangani. 8. Semua perubahan penting tercatat
di audit log. 9. Backup dan restore sudah diuji. 10. Pengujian transaksi
nyata dilakukan dengan nominal kecil dan QRIS yang sah.

------------------------------------------------------------------------

## 17. Risiko dan Mitigasi

  -----------------------------------------------------------------------
  Risiko                  Dampak                  Mitigasi
  ----------------------- ----------------------- -----------------------
  Notifikasi tidak muncul Pembayaran tidak        Device health, manual
                          terdeteksi              reconciliation

  Parser berubah          Nominal salah/tidak     Versioned parser,
                          terbaca                 fixture tests

  Android membatasi       Event terlambat         Persistent queue, user
  background                                      guidance

  Nominal bentrok         Salah invoice           Atomic reservation,
                                                  ambiguous review

  Notifikasi palsu        False paid              Auth device, source
                                                  validation, manual
                                                  verification

  Duplicate event         Double processing       Idempotency dan unique
                                                  constraints

  Webhook gagal           Aplikasi pemanggil      Outbox dan retry
                          tidak tahu              

  Perangkat hilang        Kredensial              Revoke device/token
                          disalahgunakan          

  Data sensitif bocor     Risiko privasi          Data minimization,
                                                  encryption, retention

  Perubahan regulasi/PJP  Penggunaan tidak sesuai Review ketentuan
                                                  sebelum operasional
  -----------------------------------------------------------------------

------------------------------------------------------------------------

## 18. Operasional Harian

Checklist pemilik: - Pastikan perangkat Android menyala dan Notification
Access aktif. - Periksa heartbeat terakhir. - Periksa jumlah event yang
belum terkirim. - Periksa event unmatched/ambiguous. - Periksa webhook
yang gagal. - Periksa kapasitas storage dan database. - Pastikan backup
harian berhasil. - Lakukan rekonsiliasi terhadap catatan/mutasi resmi
secara berkala.

Jangan menganggap dashboard hijau sebagai bukti bahwa semua pembayaran
telah settlement. Dashboard hanya menunjukkan status berdasarkan data
yang berhasil diterima sistem.

------------------------------------------------------------------------

## 19. Keputusan Teknis yang Dikunci

  Komponen                Keputusan
  ----------------------- -------------------------------------------------------------------------
  Product model           Personal payment automation
  Functional reference    Anuku-like QRIS static automation
  Backend Framework       Go + Gin + Huma v2
  Architecture            Layered architecture with idiomatic Go (Modular Monolith)
  Configuration           Unified .env (Single configuration file for API & Worker)
  Authorization           Casbin RBAC (`admin`, `api_client`, `device`, `anonymous`)
  API docs                OpenAPI 3.1 + Scalar (Interactive UI di `/docs`, auto-generated di `/docs`)
  ORM                     GORM
  Database                PostgreSQL
  Migration               Auto-migrate & seeding terintegrasi
  Android                 Flutter
  Native Android bridge   Kotlin
  Notification API        NotificationListenerService
  Local queue             SQLite, encrypted storage
  Dashboard               SvelteKit
  UI                      shadcn-svelte + Tailwind CSS
  Worker                  Go worker daemon + PostgreSQL outbox
  Webhook                 HMAC-SHA256 (Anti-SSRF HTTP Client)
  QRIS storage            Private local storage (`/storage/qris`)
  Reverse proxy           Caddy
  Deployment              Linux + systemd

------------------------------------------------------------------------

## 20. Referensi Resmi dan Validasi Sebelum Implementasi

Gunakan dokumentasi resmi terkini dan periksa ulang sebelum rilis:

-   Bank Indonesia --- QRIS: https://www.bi.go.id/QRIS/default.aspx
-   Bank Indonesia --- informasi sistem pembayaran dan regulasi:
    https://www.bi.go.id/
-   Android --- `NotificationListenerService`:
    https://developer.android.com/reference/android/service/notification/NotificationListenerService
-   Android --- Notification access: https://developer.android.com/
-   Flutter --- Platform channels:
    https://docs.flutter.dev/platform-integration/platform-channels
-   Go: https://go.dev/doc/
-   Gin: https://gin-gonic.com/docs/
-   GORM: https://gorm.io/docs/
-   PostgreSQL: https://www.postgresql.org/docs/
-   SvelteKit: https://svelte.dev/docs/kit

**Catatan validasi produk referensi:** Periksa dokumentasi publik Anuku
yang berlaku saat implementasi untuk memastikan detail fitur,
persyaratan perangkat, format integrasi, dan batasan operasional
terkini. Blueprint ini mendefinisikan implementasi independen
berdasarkan pola umum QRIS statis + Android notification listener +
invoice matching; bukan klaim bahwa seluruh detail internal Anuku telah
diverifikasi.

------------------------------------------------------------------------

## 21. Langkah Implementasi Pertama

Mulai dari backend, bukan Android:

1.  Buat repository `qris-automation-backend`.
2.  Inisialisasi Go, Gin, GORM, PostgreSQL, dan migration.
3.  Implementasikan auth, API key, dan QRIS profile.
4.  Implementasikan invoice dan unique amount reservation.
5.  Implementasikan simulator payment event.
6.  Implementasikan matching engine dan test concurrency.
7.  Implementasikan webhook outbox.
8.  Setelah backend stabil, mulai Flutter/Kotlin listener.
9.  Terakhir, bangun dashboard SvelteKit dan lakukan end-to-end testing.

**Target pertama:** API dapat membuat invoice QRIS statis,
mengalokasikan nominal pembayaran yang tidak bentrok, menerima event
simulasi, dan mengubah invoice ke status yang benar melalui matching
engine yang teruji.
