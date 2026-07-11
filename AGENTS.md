# AGENTS.md — Airline Voucher

> **Seniority Level:** Staff Engineer / 15+ YOE
> **Philosophy:** Scalable ≠ over-engineered. Maintainable ≠ more abstraction. Good code is code you can delete without fear.

---

## 1. Project Map

```
/ (root)
├── AGENTS.md              ← You are here. Read this first.
├── docs/
│   ├── projects/          ← BRD, PEP, ITA — the "why" and "how"
│   └── ui/
│       └── voucher_form.html  ← THE design spec. Every pixel matters.
│
└── apps/
    ├── backend/           ← Go (Go 1.25+, stdlib net/http, modernc/sqlite)
    │   ├── cmd/main.go    ← Entrypoint. Thin. Boot only.
    │   ├── internal/
    │   │   ├── config/    ← DB init, env parsing. Singleton-ish, but acceptable.
    │   │   ├── db/
    │   │   │   ├── script/ ← SQL migrations (up/down files, embedded)
    │   │   │   └── queries.go  ← Raw SQL. Parameterized. One function per query.
    │   │   ├── handler/   ← HTTP handlers. No business logic. Parse → validate → delegate.
    │   │   ├── service/   ← Business logic. Testable. No I/O awareness.
    │   │   ├── model/     ← Data structs. No methods. No ORM annotations.
    │   │   ├── interface/ ← Request/response DTOs. JSON tags. No logic.
    │   │   ├── router/    ← Route wiring. One file per domain.
    │   │   ├── lib/       ← Shared helpers (JSON response, etc.)
    │   │   ├── middleware/ ← HTTP middleware (auth, CORS, etc.)
    │   │   └── utils/     ← Pure functions. Seat generation, math, etc.
    │   └── .env
    │
    └── frontend/          ← React 19 + TypeScript + Vite + Tailwind v4
        ├── src/
        │   ├── api/       ← fetch wrappers. One file per domain.
        │   ├── components/← UI components. No API calls inside.
        │   ├── hooks/     ← Custom hooks. State + side effects.
        │   ├── types/     ← TypeScript interfaces. Match API contracts.
        │   ├── lib/       ← Pure helpers. Date formatting, validators.
        │   ├── config/    ← Constants, enums, API base URL.
        │   └── page/      ← Page-level components. Composition root.
        └── vite.config.ts ← Proxy `/api` → `localhost:8080`
```

---

## 2. Golden Rules (Read. Internalize. Follow.)

### 2.1 The Design Is the Contract

`docs/ui/voucher_form.html` is **not a suggestion**. It is the spec.

- The color palette, typography, spacing tokens, border radii, shadow styles — every value in the `<style>` block and `tailwind.config` **must** be used verbatim.
- The layout hierarchy: TopAppBar → Sidebar (desktop) / BottomNav (mobile) → Main content area is fixed.
- The voucher card design with perforated top edge (`voucher-perforation` class), QR placeholder, seat number in mono font — copy it exactly.
- The error banner has a specific DOM structure: icon + heading + message + close button. Match it.
- The result animation: `translate-y-10 opacity-0` → remove classes with a 50ms delay. Preserve this timing.

> **15-yoe wisdom:** A pixel-perfect mockup means the designer already solved the UX problems. If you "improve" the layout, you are now responsible for those UX decisions. Don't. Follow the mockup. If something is impossible, talk to the designer — don't guess.

### 2.2 Layers Have One Job. No More.

```
Handler  →  Parse request, validate input, call service, write response.
Service  →  Business logic. Orchestrate calls to DB/utils. Zero HTTP awareness.
DB       →  Raw SQL. Parameterized queries. No business logic. No HTTP.
Utils    →  Pure functions. No I/O. No side effects. Testable with `go test`.
```

**Never** break this chain:
- ❌ Handler calls `db.Query` directly. *(Now you can't test business logic without HTTP.)*
- ❌ Service imports `net/http`. *(Now you can't test without mocking HTTP. You just lost.)*
- ❌ DB layer contains seat generation logic. *(Now you can't reuse or test it independently.)*

### 2.3 DRY Applied Judiciously

DRY in this project means:
- Share **types** (one `VoucherRequest` struct used by handler and service).
- Share **query patterns** (all queries go through `db/queries.go`).
- Share **response helpers** (`lib.JsonSuccessResponse` / `JsonErrorResponse`).

DRY does **not** mean:
- Create a "generic repository" with `FindByID(table string, id any)` — Go has no generics for this that don't become spaghetti.
- Extract a "base handler" because two handlers both parse JSON — you'll couple them unnecessarily.
- Build an "abstract seat layout factory" when a simple `map[string]AircraftLayout` works.

> **15-yoe wisdom:** Three occurrences of similar code is a coincidence. Six is a pattern. Nine is a refactor. Premature DRY creates coupling that costs more than the duplication. WET (Write Everything Twice) is fine until you see the pattern clearly.

### 2.4 KISS — The Go Way

- **Prefer a slice and a for-loop over channels and goroutines.** Not every problem needs concurrency. This app handles one crew member at a time.
- **Prefer `database/sql` raw queries over an ORM.** The existing codebase already uses raw SQL. GORM is a dependency in `go.mod` from a previous experiment — don't use it. The project uses `modernc.org/sqlite` with `database/sql`.
- **Prefer `net/http` stdlib over a framework.** Go 1.22+ method routing (`"POST /api/check"`) is all we need. No Gin. No Echo. No Chi.
- **Prefer a flat `utils/seatgen.go` over a "SeatGenerator interface + ATRSeatGenerator struct + AirbusSeatGenerator struct".** Three aircraft types with static layouts is a config map and a shuffle. Don't overthink it.

> **15-yoe wisdom:** The best code is the code that doesn't exist. Every abstraction is a bet that you'll need flexibility later. Most of those bets lose. Write the simple version first. You'll know when you need the abstraction because the simple version will hurt.

### 2.5 Indexing — The Unsung Hero

Indexing here is about **two things**:

1. **Database indexes**: The `vouchers` table has a composite index on `(flight_number, flight_date)` because that's the lookup path for `/api/check`. Without it, a table scan on every click. With 1000 flights, that's milliseconds today and seconds next year. Add it now, not after the pager goes off.

2. **Code discoverability**: Every directory is named by role (`handler/`, `service/`, `db/`). Every file is named by entity (`voucher-check.go`, `voucher-generate.go`). Every function is named by action (`CheckAssignment`, `GenerateRandomSeats`). A new engineer (or you, 6 months from now) should find any code within 5 seconds.

---

## 3. Backend Conventions (Go)

### 3.1 Package Naming

Use the existing convention: `internal/<layer>/<entity>/`.

```
internal/handler/voucher/voucher-check.go    ← package voucher_handler
internal/handler/auth/auth-handler.go         ← package auth_handler
internal/service/auth/auth-service.go         ← package auth_service
internal/model/user/user-model.go             ← package user_model
internal/interface/auth/auth-interface.go     ← package auth_interface
```

Import aliases match this pattern:
```go
import (
    auth_handler "backend/internal/handler/auth"
    auth_service "backend/internal/service/auth"
)
```

### 3.2 Handler Pattern

Every handler follows the same structure:

```go
type VoucherHandler struct {
    Service *voucher_service.VoucherService
}

func (h *VoucherHandler) HandleCheck(w http.ResponseWriter, r *http.Request) {
    // 1. Decode
    var req voucher_interface.CheckRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        lib.JsonErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
        return
    }
    defer r.Body.Close()

    // 2. Validate
    if req.FlightNumber == "" || req.Date == "" {
        lib.JsonErrorResponse(w, http.StatusBadRequest, "flightNumber and date are required")
        return
    }

    // 3. Delegate
    exists, err := h.Service.CheckExists(r.Context(), req.FlightNumber, req.Date)
    if err != nil {
        lib.JsonErrorResponse(w, http.StatusInternalServerError, "Database error")
        return
    }

    // 4. Respond
    lib.JsonSuccessResponse(w, http.StatusOK, "OK", map[string]bool{"exists": exists})
}
```

**No business logic in handlers. Ever.** If you see an `if aircraft == "ATR"` in a handler, stop and move it to service or utils.

### 3.3 Service Pattern

```go
type VoucherService struct {
    DB *sql.DB
}

func (s *VoucherService) CheckExists(ctx context.Context, flightNumber, date string) (bool, error) {
    return db.CheckAssignment(s.DB, flightNumber, date)
}

func (s *VoucherService) AssignSeats(ctx context.Context, req *voucher_interface.GenerateRequest) ([]string, error) {
    // Safety check (double-check pattern — defense in depth)
    exists, err := db.CheckAssignment(s.DB, req.FlightNumber, req.Date)
    if err != nil {
        return nil, err
    }
    if exists {
        return nil, ErrVoucherAlreadyExists
    }

    seats, err := seatgen.GenerateRandomSeats(req.Aircraft)
    if err != nil {
        return nil, err
    }

    now := time.Now().UTC().Format(time.RFC3339)
    err = db.InsertAssignment(s.DB, &voucher_interface.VoucherInsert{
        CrewName:     req.Name,
        CrewID:       req.ID,
        FlightNumber: req.FlightNumber,
        FlightDate:   req.Date,
        AircraftType: req.Aircraft,
        Seat1:        seats[0],
        Seat2:        seats[1],
        Seat3:        seats[2],
        CreatedAt:    now,
    })
    if err != nil {
        return nil, err
    }

    return seats, nil
}
```

Benefits of the service layer:
- `AssignSeats` is testable with a mock DB (or a real SQLite in-memory DB).
- If the business rule changes from "3 seats" to "5 seats", you change one function.
- If we add a "notify crew" step, it goes here, not in the handler.

### 3.4 Sentry Pattern — Domain Errors

Define sentinel errors for domain-level failures:

```go
var (
    ErrVoucherAlreadyExists = errors.New("vouchers already exist for this flight and date")
    ErrUnknownAircraft      = errors.New("unknown aircraft type")
)
```

Handlers check with `errors.Is` and return appropriate HTTP status codes:
```go
if errors.Is(err, service.ErrVoucherAlreadyExists) {
    lib.JsonErrorResponse(w, http.StatusConflict, err.Error())
    return
}
```

This keeps error-to-HTTP mapping centralized and consistent.

### 3.5 SQL Queries

**Parametrized queries only.** No `fmt.Sprintf` for SQL.

```go
// ✅ Correct
db.QueryRow(`SELECT EXISTS(SELECT 1 FROM vouchers WHERE flight_number = ? AND flight_date = ?)`, flightNumber, date)

// ❌ Wrong — never do this
db.QueryRow(fmt.Sprintf("SELECT EXISTS(SELECT 1 FROM vouchers WHERE flight_number = '%s')", flightNumber))
```

**One function per query.** Not a single `Execute(query string, args ...any)` generic function that forces you to scatter SQL everywhere. Queries live in `internal/db/queries.go`. If the file gets too long (>200 lines), split by entity (`voucher-queries.go`, `user-queries.go`).

**Context propagation.** Every query that can receive a `context.Context` should:
```go
db.QueryRowContext(ctx, ...)
db.ExecContext(ctx, ...)
```

This enables request cancellation and tracing later without refactoring.

### 3.6 Error Handling

```
DB errors        → log server-side, return "Internal server error" to client (never expose SQL errors)
Domain errors    → return specific message with appropriate HTTP status (400, 409)
Validation errors → return 400 with field-level details if possible
```

The existing `lib.JsonErrorResponse` already handles the JSON envelope:
```go
func JsonErrorResponse(w http.ResponseWriter, status int, message string)
// Output: { "status": 400, "message": "flightNumber is required" }
```

### 3.7 Air Hot Reload

The project uses `air` for hot reload. Config at `.air.toml`. Run with:
```
cd apps/backend && air
```
Don't add this to the build pipeline. It's a dev tool, not a runtime dependency. The `tool` directive in `go.mod` pins it for reproducibility but doesn't ship in the binary.

---

## 4. Frontend Conventions (React + TypeScript)

### 4.1 File Organization

```
src/
├── api/voucher.ts           ← fetch calls. Returns parsed JSON.
├── types/voucher.ts         ← TypeScript interfaces. Mirror backend DTOs.
├── hooks/useVoucher.ts      ← useState + useEffect for the voucher flow.
├── components/
│   ├── VoucherForm.tsx      ← Form fields + validation. Calls onGenerate prop.
│   ├── VoucherResult.tsx    ← Displays 3 seat cards (perforated, mono font, QR placeholder).
│   ├── ErrorBanner.tsx      ← Red banner with icon, message, close button.
│   ├── Layout.tsx           ← TopAppBar + Sidebar + BottomNav wrapper.
│   └── VoucherCard.tsx      ← Single voucher card (reused 3 times).
├── lib/format.ts            ← Date formatting, string utils.
├── config/constants.ts      ← Aircraft types, API paths.
├── page/HomePage.tsx        ← Composition root. Uses all components.
├── App.tsx                  ← Router. Minimal.
└── main.tsx                 ← ReactDOM.createRoot. Minimal.
```

### 4.2 Component Contract

Every component should be testable by rendering it in isolation:

```tsx
// ✅ Good props interface
interface VoucherFormProps {
  onSubmit: (data: GenerateRequest) => void;
  isLoading: boolean;
  error: string | null;
}

// ❌ Bad — component fetches its own data
const VoucherForm: React.FC = () => {
  const [data, setData] = useState();
  useEffect(() => { fetch(...) }, []); // No. Pass it in.
```

**Data flows down, events flow up.** This is not React dogma — it's testability. A `VoucherForm` that calls `fetch` inside is untestable without mocking `fetch`. A `VoucherForm` that receives `onSubmit` prop is testable with a spy function.

### 4.3 State Management

Use `useState` + `useReducer` at the page level. No Redux. No Zustand. No Jotai.

```tsx
// HomePage.tsx — the ONE place where state lives
const [state, dispatch] = useReducer(voucherReducer, initialState);
```

The reducer handles 3 states:
```typescript
type VoucherState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "success"; seats: string[]; crewId: string }
  | { status: "error"; message: string };
```

This makes every UI state explicit. No boolean flags for `isLoading && !isError && !isSuccess`.

### 4.4 API Client Pattern

```typescript
// api/voucher.ts — thin wrappers, typed returns
export async function checkVoucher(req: CheckRequest): Promise<CheckResponse> {
  const res = await fetch("/api/check", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(req),
  });
  if (!res.ok) {
    const err = await res.json();
    throw new Error(err.message || "Failed to check voucher");
  }
  return res.json();
}
```

The hook catches errors and translates them to UI state:

```typescript
// hooks/useVoucher.ts
export function useVoucher() {
  const [state, dispatch] = useReducer(voucherReducer, { status: "idle" });

  const generate = async (req: GenerateRequest) => {
    dispatch({ type: "LOADING" });
    try {
      const check = await checkVoucher({
        flightNumber: req.flightNumber,
        date: req.date,
      });
      if (check.exists) {
        dispatch({ type: "ERROR", message: `Vouchers already exist for flight ${req.flightNumber} on ${req.date}` });
        return;
      }
      const result = await generateVoucher(req);
      dispatch({ type: "SUCCESS", seats: result.seats, crewId: req.id });
    } catch (err) {
      dispatch({ type: "ERROR", message: err instanceof Error ? err.message : "Unknown error" });
    }
  };

  return { state, generate };
}
```

### 4.5 Styling — Tailwind v4

The design at `docs/ui/voucher_form.html` uses a custom Tailwind config with Material Design 3 colors. These colors are **not** Tailwind defaults — they are custom tokens defined in the HTML config block.

**Critical rules:**
- Use the custom color tokens from the design: `bg-background`, `text-on-background`, `bg-surface-container-high`, `text-primary`, etc.
- Use the custom font sizes: `text-headline-lg`, `text-label-caps`, `text-body-sm`, `font-data-mono`.
- Use the custom spacing: `p-margin-mobile`, `p-margin-desktop`.
- Icon library: Material Symbols Outlined. Use `<span className="material-symbols-outlined">icon_name</span>`.
- The `voucher-perforation` class: radial gradient background for the perforated edge on voucher cards. Replicate it.

In Tailwind v4, the config is done via CSS `@theme` directive, not `tailwind.config.js`. Translate the HTML config block to:

```css
/* index.css */
@import "tailwindcss";

@theme {
  --color-background: #f8f9ff;
  --color-surface: #f8f9ff;
  --color-surface-container-high: #dfe9fa;
  --color-primary: #000d33;
  --color-on-primary: #ffffff;
  --color-on-background: #121c28;
  --color-on-surface-variant: #444650;
  --color-outline-variant: #c5c6d2;
  --color-error: #ba1a1a;
  --color-primary-container: #002060;
  --color-on-primary-container: #748acf;
  /* ... all colors from the HTML spec ... */
  --font-headline-lg: "Inter", sans-serif;
  --font-data-mono: "JetBrains Mono", monospace;
  /* ... spacing, font sizes, border radius ... */
}
```

### 4.6 Mobile Responsiveness

The design has:
- **Desktop (md+)**: TopAppBar + SideNav + main content. SideNav hidden below md.
- **Mobile (<md)**: TopAppBar + main content + BottomNavBar (fixed bottom).

Follow the responsive classes from the HTML:
```html
<!-- Sidebar: hidden on mobile -->
<aside class="...hidden md:flex...">

<!-- BottomNav: only on mobile -->
<nav class="...md:hidden...">

<!-- Spacing adapts -->
<div class="...p-margin-mobile md:p-margin-desktop...">
```

---

## 5. Database & Migrations

### 5.1 Schema Evolution

All schema changes go through the embedded migration system in `internal/db/script/`:
1. Create `005-vouchers_table.up.sql` with `CREATE TABLE`.
2. Optionally create `005-vouchers_table.down.sql` for rollback.
3. The `MigrateDB` function reads embedded `.up.sql` files, tracks applied versions in `schema_migrations`, and runs unapplied ones in order.

Run migrations with:
```
cd apps/backend && go run ./cmd/main.go -migrate
```

### 5.2 The Vouchers Table

```sql
CREATE TABLE vouchers (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    crew_name     TEXT    NOT NULL,
    crew_id       TEXT    NOT NULL,
    flight_number TEXT    NOT NULL,
    flight_date   TEXT    NOT NULL,
    aircraft_type TEXT    NOT NULL,
    seat1         TEXT    NOT NULL,
    seat2         TEXT    NOT NULL,
    seat3         TEXT    NOT NULL,
    created_at    TEXT    NOT NULL
);

CREATE INDEX idx_vouchers_flight_date ON vouchers(flight_number, flight_date);
```

**Why a composite index?** Every `/api/check` call does `SELECT EXISTS(... WHERE flight_number = ? AND flight_date = ?)`. Without the index, SQLite does a full table scan. With it, a B-tree lookup. For a table with 100K rows, that's the difference between 2ms and 200ms.

**Why TEXT for dates?** SQLite has no native date type. TEXT with ISO 8601 is the SQLite-recommended format. It sorts correctly, compares correctly, and is human-readable. No need for INTEGER timestamps.

### 5.3 Migration Checklist

| Before creating a migration | Ask yourself |
|---|---|
| Is there a `.down.sql`? | If not, rollback is manual. |
| Does the `.up.sql` use `CREATE TABLE IF NOT EXISTS`? | Idempotency matters for re-runs. |
| Can existing rows have NULL for the new column? | If no, provide a default. |
| Does the migration run inside a transaction? | The migration script wraps it in one. Good. |

---

## 6. Seat Generation Algorithm

### 6.1 Layout Map

```go
var SeatLayouts = map[string]AircraftLayout{
    "ATR":            {MinRow: 1, MaxRow: 18, Letters: []string{"A", "C", "D", "F"}},
    "Airbus 320":     {MinRow: 1, MaxRow: 32, Letters: []string{"A", "B", "C", "D", "E", "F"}},
    "Boeing 737 Max": {MinRow: 1, MaxRow: 32, Letters: []string{"A", "B", "C", "D", "E", "F"}},
}
```

This is the **only place** seat layouts are defined. If a new aircraft (e.g., "Embraer E190") is added later, one entry in this map is all that's needed. No new code, no new structs.

### 6.2 Generation — Fisher-Yates Shuffle

```go
func GenerateRandomSeats(aircraft string) ([]string, error) {
    layout, ok := SeatLayouts[aircraft]
    if !ok {
        return nil, ErrUnknownAircraft
    }

    // Build pool of all valid seats
    var pool []string
    for row := layout.MinRow; row <= layout.MaxRow; row++ {
        for _, letter := range layout.Letters {
            pool = append(pool, fmt.Sprintf("%d%s", row, letter))
        }
    }

    // Fisher-Yates shuffle (in-place, O(n))
    rng := rand.New(rand.NewSource(time.Now().UnixNano()))
    rng.Shuffle(len(pool), func(i, j int) {
        pool[i], pool[j] = pool[j], pool[i]
    })

    // Take first 3
    return pool[:3], nil
}
```

**Why Fisher-Yates and not "pick 3 random by index with dedup"?** With the "pick and retry" approach, as the pool shrinks (e.g., picking 3 from 72 ATR seats), collision probability is low but non-zero. With Fisher-Yates, you get exactly 3 unique seats in one pass, guaranteed. No loops, no retries, no edge cases.

### 6.3 Edge Cases

| Case | Handling |
|---|---|
| Unknown aircraft type | Return `ErrUnknownAircraft` → handler returns 400 |
| Pool has exactly 3 seats | Shuffle still works; returns all 3 (valid, e.g., a fictional 1-row aircraft) |
| Pool has fewer than 3 seats | Slice bounds panic. Guard with `if len(pool) < 3 { return error }` if ever supporting tiny aircraft. Not needed for current 3 types (min 72 seats). |

---

## 7. API Contract Compliance

The API **must** match the BRD spec exactly. No extra fields. No different casing. No "helpful" additions.

### POST /api/check

```json
// Request (exact)
{ "flightNumber": "GA102", "date": "2025-07-12" }

// Response (exact)
{ "exists": true }
```

### POST /api/generate

```json
// Request (exact)
{
  "name": "Sarah",
  "id": "98123",
  "flightNumber": "ID102",
  "date": "2025-07-12",
  "aircraft": "Airbus 320"
}

// Response (exact)
{ "success": true, "seats": ["3B", "7C", "14D"] }
```

**Why enforce exact field naming?** The frontend sends these exact field names. If you change `flightNumber` to `flight_number` in the Go struct tag, the frontend breaks silently. The contract is the contract.

Error responses follow the `lib.APIResponse` format:
```json
{ "status": 409, "message": "Vouchers already exist for flight GA102 on 2025-07-12" }
```

---

## 8. Testing Philosophy

### 8.1 What to Test

| Layer | What | Why |
|---|---|---|
| `utils/seatgen.go` | Every aircraft type returns correct row ranges and letters | Critical correctness — wrong seats = angry passengers |
| `utils/seatgen.go` | ATR never generates B or E | Business-critical constraint |
| `utils/seatgen.go` | Returns exactly 3 unique seats | Functional requirement |
| `service/voucher.go` | `AssignSeats` with in-memory SQLite | Validates DB interaction without mocking |
| `service/voucher.go` | `AssignSeats` when vouchers already exist | Error path validation |
| `handler/voucher/` | Integration test with `httptest.Server` | End-to-end HTTP contract validation |

### 8.2 What NOT to Test

- Handler JSON parsing. Go's `encoding/json` is tested by the Go team. Trust it.
- DB driver. `modernc.org/sqlite` is tested by its maintainers.
- The `math/rand` source. Trust the stdlib.

> **15-yoe wisdom:** Unit tests are not a checkbox. Every test is a liability (maintenance cost). Only write tests that protect against regressions you care about. A test for "handler returns 200 on success" is valuable. A test for "handler calls json.NewDecoder" is worthless — you're testing the compiler.

### 8.3 Test Pattern — In-Memory SQLite

```go
func TestVoucherService_AssignSeats(t *testing.T) {
    db, err := sql.Open("sqlite", ":memory:")
    require.NoError(t, err)
    defer db.Close()

    _, err = db.Exec(`CREATE TABLE vouchers (... same schema ...)`)
    require.NoError(t, err)

    svc := &VoucherService{DB: db}
    seats, err := svc.AssignSeats(context.Background(), &GenerateRequest{...})
    require.NoError(t, err)
    assert.Len(t, seats, 3)
}
```

An in-memory SQLite database is faster than any mock and catches real SQL errors. Use it.

---

## 9. Error Anti-Patterns (Don't)

| Anti-pattern | Why it hurts | Instead |
|---|---|---|
| `if err != nil { return }` in 50 places with no context | When it breaks, you don't know where | Wrap errors: `fmt.Errorf("check assignment: %w", err)` |
| Exposing SQL errors to the client | Information leak. "no such table: vouchers" tells an attacker our schema | Log server-side; return generic "Internal server error" |
| Using `http.StatusOK` for everything | Client can't distinguish success from cached error | Use `201 Created` for POST generate, `200 OK` for check, `409 Conflict` for duplicates |
| One massive handler file | 500-line file with 5 handlers nobody can follow | One file per handler (`voucher-check.go`, `voucher-generate.go`) |
| Catching errors with `if err != nil { panic(err) }` in library code | Panic in a HTTP handler crashes the whole server | Return the error. Let the handler decide. |
| `defer r.Body.Close()` after checking error | If `Decode` fails, body still needs closing | Always defer immediately after successful body read, or defer unconditionally |

---

## 10. The Vite Proxy

The `vite.config.ts` proxies `/api/*` requests to the Go backend:

```typescript
export default defineConfig({
  plugins: [tailwindcss()],
  server: {
    proxy: {
      "/api": "http://localhost:8080",
    },
  },
});
```

This means during development:
- Frontend runs on `:5173`
- Backend runs on `:8080`
- The frontend calls `fetch("/api/check")` — no CORS issues, no hardcoded ports

**Do not add CORS headers to the Go backend.** The proxy handles it. CORS headers are for when the frontend and backend are on different origins in production. If you ever deploy this with a reverse proxy (nginx, Traefik), the proxy handles it there too.

---

## 11. Dependency Discipline

### Backend

| Dependency | Purpose | Status |
|---|---|---|
| `modernc.org/sqlite` | SQLite driver (pure Go, no CGo) | ✅ Keep |
| `github.com/joho/godotenv` | .env file loading | ✅ Keep (dev convenience) |
| `gorm.io/gorm` / `gorm.io/driver/sqlite` | ORM | ❌ Not used. Do not import. |
| `github.com/golang-jwt/jwt/v5` | JWT for auth | ✅ Used in auth routes. Don't touch. |
| `github.com/air-verse/air` | Hot reload | ✅ Dev tool only. Keep. |

### Frontend

| Dependency | Purpose | Status |
|---|---|---|
| `react`, `react-dom` | UI framework | ✅ Keep. v19. |
| `react-router` | Client-side routing | ✅ Keep. v8. |
| `tailwindcss` | CSS utility framework | ✅ Keep. v4. |
| `@tailwindcss/vite` | Tailwind Vite plugin | ✅ Keep. |
| `@vitejs/plugin-react` | React compilation | ✅ Keep. |

**Do not add:**
- State management libraries (Redux, Zustand, Jotai) — not needed for this scope.
- UI component libraries (Ant Design, MUI) — the design has custom Material 3 tokens. A library would fight us.
- Axios — `fetch` is built-in and sufficient for 2 endpoints.
- Date libraries (date-fns, dayjs) — ISO 8601 string manipulation is trivial.

> **15-yoe wisdom:** Every dependency is a risk. A 1.0 → 2.0 migration, a security advisory, a maintainer burnout, a supply chain attack. The best dependency is the one you didn't add. `node_modules` is a crime scene. Keep it small.

---

## 12. Checklist Before You Ship

- [ ] `docs/ui/voucher_form.html` — open it side-by-side with your frontend. Are the colors right? The spacing? The typography? The perforation pattern?
- [ ] `POST /api/check` — returns `{ "exists": true/false }` with the **exact** field name casing?
- [ ] `POST /api/generate` — returns `{ "success": true, "seats": ["3B", "7C", "14D"] }` with **exact** field names?
- [ ] Duplicate flight+date — returns 409, not 200?
- [ ] ATR aircraft — ever generates "5B"? If yes, fix it. Run the seat generator 1000 times and check.
- [ ] Empty/required fields — returns 400, not 500?
- [ ] SQL injection — try `flightNumber = "GA102'; DROP TABLE vouchers;--"` via the form. Does it error harmlessly?
- [ ] Frontend error banner — shows the exact flight number and date from the user's input?
- [ ] Voucher cards — display `#CrewID` correctly on all 3 cards?
- [ ] Mobile layout — BottomNav visible, sidebar hidden, form full-width?
- [ ] `go build ./cmd/main.go` — compiles without errors?
- [ ] `air` — hot reload works on file change?
- [ ] Frontend `npm run build` — produces a production build without errors?

---

## 13. Final Words

This project is small. ~500 lines of Go backend, ~400 lines of React frontend. It fits in your head. That's the point.

Every architectural decision here — the layer separation, the raw SQL, the Fisher-Yates shuffle, the state reducer, the pixel-perfect design adherence — is not because this project "needs" it. It's because **good habits scale**. The code you write in a 5-hour assessment is the same code you'd write in a 5-month project. The same patterns. The same discipline.

Don't over-build. You don't need graceful degradation for a form with 5 fields. You don't need a service mesh for 2 HTTP endpoints. You don't need hexagonal architecture for 3 seat layouts.

But you **do** need:
- Clean separation of concerns (handler/service/db/utils)
- Parameterized queries (always)
- A state machine for your UI (idle/loading/success/error)
- Error messages that tell the user what they did wrong
- Tests for the things that would hurt if they broke (seat generation)

Build it simple. Build it right. Ship it.

---

*"The competent programmer is fully aware of the strictly limited size of his own skull." — Edsger Dijkstra*
