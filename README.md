# FinOps Portal

Fullstack portfolio app (`React + Go + PostgreSQL`) with fictional product domain and production-like architecture.

## Features

- JWT auth + roles (`admin`, `manager`, `analyst`, `developer`)
- Financial metrics dashboard (plan/fact, catalog, imports)
- Process tasks tracking with status updates
- Business tickets board + comments
- Alerts center and CSV export
- Seeded demo data and users

## Tech stack

- Frontend: React 18 + Vite + TypeScript + Zustand + Recharts
- Backend: Go 1.23 + Gin + pgx + JWT
- Data: PostgreSQL 16
- Infra: Docker Compose (+ Redis and MinIO included)

## Quick start (Docker)

1. Copy env file:
   ```bash
   cp .env.example .env
   ```
2. Build and run:
   ```bash
   docker compose up --build
   ```
3. Open UI:
   - `http://localhost:4173`
4. API health:
   - `http://localhost:8080/health`

## Demo credentials

- `admin@finops.local / admin123`
- `manager@finops.local / manager123`
- `analyst@finops.local / analyst123`

## Local development (without Docker)

### Backend

```bash
cd api
go mod tidy
go run ./cmd/server
```

### Frontend

```bash
cd web
npm install
npm run dev
```

## API endpoints

- `POST /auth/login`
- `GET /dashboard/my-day`
- `GET /metrics`
- `POST /metrics/import`
- `GET /metrics/catalog`
- `PATCH /metrics/:code/catalog`
- `GET /metrics/plan-fact`
- `GET /imports`
- `GET /alerts`
- `PATCH /alerts/:id/read`
- `GET /process-tasks`
- `PATCH /process-tasks/:id/status`
- `GET /tickets`
- `POST /tickets`
- `PATCH /tickets/:id/status`
- `GET /tickets/:id/comments`
- `POST /tickets/:id/comments`
- `GET /reports/metrics.csv`

## Notes

- DB schema and seed are auto-bootstrapped on API startup.
