# Airline Voucher — Seat Assignment Application

A web application for airline crew members to randomly assign promotional voucher seats to winners. Supports multiple aircraft types with distinct seat layouts and prevents duplicate assignments.

---

## Architecture

```
┌──────────────┐     HTTP/JSON      ┌──────────────┐     SQL      ┌──────────┐
│  React SPA   │ ──────────────────> │  Go  Server  │ ──────────> │  SQLite  │
│  :5173       │ <────────────────── │  :8080       │ <────────── │ vouchers │
└──────────────┘      Proxy /api     └──────────────┘             └──────────┘
```

- **Frontend:** React 19 + TypeScript + Vite + Tailwind CSS v4
- **Backend:** Go 1.25+ (`net/http` stdlib, `modernc.org/sqlite`)
- **Database:** SQLite (embedded, zero config)

---

## Project Structure

```
├── docs/
│   ├── projects/          ← BRD, PEP, ITA documents
│   └── ui/
│       └── voucher_form.html  ← Design specification (pixel-perfect reference)
│
├── apps/
│   ├── backend/           ← Go backend
│   │   ├── cmd/main.go    ← Entry point
│   │   └── internal/      ← config/, db/, handler/, service/, model/, interface/, router/, lib/, utils/
│   │
│   └── frontend/          ← React frontend
│       └── src/           ← api/, components/, hooks/, types/, lib/, config/, page/
│
├── AGENTS.md              ← Development guidelines & conventions
└── README.md              ← This file
```

---

## Prerequisites

| Tool | Version | Notes |
|---|---|---|
| **Go** | >= 1.25 | `go version` |
| **Node.js** | >= 18 | `node --version` |
| **npm** | >= 9 | `npm --version` |

---

## Quick Start

### 1. Backend

```bash
cd apps/backend

# Install dependencies (go.mod already populated)
go mod tidy

# Run database migrations
go run ./cmd/main.go -migrate

# Start the server (with Air hot reload)
air

# Or without hot reload:
go run ./cmd/main.go
```

The server starts on `http://localhost:8080`.

### 2. Frontend

```bash
cd apps/frontend

# Install dependencies
npm install

# Start dev server
npm run dev
```

The frontend starts on `http://localhost:5173`. API calls to `/api/*` are proxied to the backend automatically.

### 3. Use the App

Open `http://localhost:5173` in a browser.

1. Enter Crew Name, Crew ID, Flight Number, Flight Date, and Aircraft Type.
2. Click **GENERATE VOUCHERS**.
3. If the flight+date has no existing assignment, 3 random seats are displayed.
4. If vouchers already exist, an error banner is shown.

---

## API Endpoints

### POST /api/check

Check whether vouchers already exist for a flight and date.

```json
// Request
{ "flightNumber": "GA102", "date": "2025-07-12" }

// Response (200)
{ "exists": true }
```

### POST /api/generate

Generate 3 random unique seats and persist the assignment.

```json
// Request
{
  "name": "Sarah",
  "id": "98123",
  "flightNumber": "ID102",
  "date": "2025-07-12",
  "aircraft": "Airbus 320"
}

// Response (201)
{ "success": true, "seats": ["3B", "7C", "14D"] }

// Response (409 — duplicate)
{ "status": 409, "message": "Vouchers already exist for flight ID102 on 2025-07-12" }
```

---

## Seat Layouts

| Aircraft | Rows | Letters | Example |
|---|---|---|---|
| ATR | 1–18 | A, C, D, F | `1A`, `18F` |
| Airbus 320 | 1–32 | A, B, C, D, E, F | `1A`, `32F` |
| Boeing 737 Max | 1–32 | A, B, C, D, E, F | `1A`, `32F` |

Seats are generated using a Fisher-Yates shuffle on all valid combinations for the selected aircraft type, guaranteeing 3 unique seats in one pass.

---

## Running Tests

```bash
cd apps/backend
go test ./...
```

---

## Configuration

Backend configuration is in `apps/backend/.env`:

```
DATABASE_PATH=internal/db/vouchers.db
AUTO_MIGRATE=true
```

---

## Docker (Optional)

```bash
# Build and run both services
docker-compose up --build
```

---

## Documents

| Document | File |
|---|---|
| Business Requirements | `docs/projects/BRD.md` |
| Project Execution Plan | `docs/projects/PEP.md` |
| Technical Architecture | `docs/projects/ITA.md` |
| Development Guidelines | `AGENTS.md` |
| Design Reference | `docs/ui/voucher_form.html` |

---

## Tech Stack

| Layer | Technology | Rationale |
|---|---|---|
| Frontend | React 19 + TypeScript | Modern, fast HMR with Vite |
| Styling | Tailwind CSS v4 | Matches Material 3 design tokens |
| Backend | Go 1.25+ stdlib `net/http` | Native binary, no framework overhead |
| Database | SQLite (`modernc.org/sqlite`) | Embedded, no CGo, zero config |
| Migrations | Embedded SQL files | Version-controlled, transactional |
| Hot Reload | Air | Dev-only productivity tool |

---

## License

Internal tool. Not for public distribution.
