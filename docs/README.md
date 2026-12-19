# QRIS Payment Automation Backend Documentation

## Overview

A functional architecture for static QRIS payment automation (Anuku).

- **Stack**: Go (Idiomatic Layered Architecture), Gin, PostgreSQL, GORM, Casbin, Huma v2, Scalar
- **Specification**: OpenAPI 3.1 auto-generated directly from Huma v2 handlers
- **Interactive UI**: Scalar API Reference served at `/docs` (and `/docs/scalar`)
- **Raw Specifications**:
  - JSON: [`/docs/openapi.json`](file:///home/nuxx/Projects/QRIS-automation/qris-automation-backend/docs/openapi.json)
  - YAML: [`/docs/openapi.yaml`](file:///home/nuxx/Projects/QRIS-automation/qris-automation-backend/docs/openapi.yaml)

---

## Architecture Summary

```
                      +-----------------------------+
                      |   External Billing / App    |
                      +--------------+--------------+
                                     | REST API (Public: /api/v1/*)
                                     v
+------------------+  HTTP /auth/   +---------------------------------------------+
| SvelteKit Admin  | -------------> | Go API Server (Gin + Huma v2 + Casbin)      |
| Dashboard        |                +----------------------+----------------------+
+------------------+                                       |
                                                           | GORM Transactions
+------------------+  HTTPS /internal/                     v
| Android Listener | ------------->                 PostgreSQL DB
| (Flutter+Kotlin) |                                       ^
+------------------+                                       | Polling & Updates
                                                           v
                                            +-------------------------------------+
                                            | Go Background Workers Daemon        |
                                            | - Expiry Worker                     |
                                            | - Matching Worker                   |
                                            | - Webhook Outbox Worker             |
                                            +------------------+------------------+
                                                               | HMAC Webhook
                                                               v
                                                    +---------------------+
                                                    | External Merchant   |
                                                    | Callback URL        |
                                                    +---------------------+
```

---

## Directory Structure

- `cmd/api/main.go`: API HTTP server entrypoint
- `cmd/worker/main.go`: Background worker daemon entrypoint
- `internal/config/`: Unified configuration loader for API & Workers (`.env`)
- `internal/database/`: PostgreSQL connection, GORM models & auto-migrations, initial seed
- `internal/middleware/`: CORS, Auth (JWT, API Key, Device Token), Casbin RBAC
- `internal/platform/`:
  - `casbin`: Role-based access control engine
  - `crypto`: Argon2id password hasher, SHA256 hex, HMAC-SHA256
  - `jwt`: JWT Token manager
  - `storage`: Local private QRIS file storage
  - `webhook`: SSRF-safe HTTP client with HMAC signing
  - `docserver`: Scalar UI & OpenAPI generator
- `internal/modules/`:
  - `auth`: Admin authentication, sessions, API keys
  - `qris`: Static QRIS profiles & QR payload
  - `device`: Android device pairing, heartbeat & config
  - `invoice`: Unique payment nominal allocation & invoice lifecycle
  - `payment`: Notification event ingestion, atomic reconciliation & review queue
  - `webhook`: Webhook endpoints & outbox delivery engine
  - `dashboard`: Statistics & metrics overview for SvelteKit
- `internal/workers/`: Expiry, Matching, and Webhook retry workers
- `docs/`: OpenAPI specifications (`openapi.json`, `openapi.yaml`) and documentation
