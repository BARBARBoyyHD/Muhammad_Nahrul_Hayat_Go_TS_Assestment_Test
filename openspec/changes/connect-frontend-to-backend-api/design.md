## Context

The project is at the "connect frontend to backend" stage:
- **Backend** (Go): Fully implemented — `POST /api/check`, `POST /api/generate`, SQLite with migrations, seat generation via Fisher-Yates shuffle, domain errors for duplicates/unknown aircraft
- **Frontend** (React + TypeScript + Vite + Tailwind v4): Bare scaffold — single stub component rendering `<div>HomePage</div>`
- **Design spec**: Complete HTML mockup at `docs/ui/voucher_form.html` with Material Design 3 tokens, responsive layout, perforated voucher cards, error banner, and result animation

**Constraints from AGENTS.md:**
- No state management libraries (use `useReducer` at page level)
- No UI component libraries (use custom Tailwind v4 `@theme` tokens)
- No Axios (use native `fetch`)
- Data flows down, events flow up
- API proxy via Vite (no CORS headers on backend)

## Goals / Non-Goals

**Goals:**
- Build the full React UI matching the pixel-perfect design spec
- Wire all form fields to the backend API endpoints
- Handle all states: idle, loading, success (3 voucher cards), error (conflict, validation, server)
- Responsive layout: TopAppBar + Sidebar (md+) / BottomNav (mobile)
- Animate result appearance per spec (50ms delay, translate-y + opacity transition)

**Non-Goals:**
- Not adding auth or user management (backend has no auth yet)
- Not modifying the Go backend API contracts
- Not adding routing beyond the single home page
- Not adding tests (deferred to separate change)

## Decisions

**1. Component tree: single-page composition root**
- `HomePage` owns all state via `useReducer` with `VoucherState` discriminated union
- Children receive data and callbacks as props only — no data fetching inside components
- Rationale: Keeps all state logic testable and visible in one place; components are pure renders

**2. State machine over boolean flags**
- State type: `{status:"idle"|"loading"|"success";seats:string[];crewId:string} | {status:"error";message:string}`
- Rationale: Eliminates impossible states (`isLoading && isError && data !== null`); each state renders exactly one UI configuration

**3. Fisher-Yates is backend-only, frontend is display-only**
- The backend generates seats; the frontend only displays them
- Rationale: Seat generation authority is the server; frontend trust but displays

**4. Perforated edge via CSS radial-gradient (not SVG/image)**
- Replicate `.voucher-perforation` class exactly as defined in the HTML spec
- Rationale: CSS-only approach, no external assets, matches spec verbatim

**5. Vite proxy for `/api` → `localhost:8080`**
- No CORS headers in Go backend
- Rationale: AGENTS.md explicitly forbids adding CORS middleware; proxy handles cross-origin during dev

## Risks / Trade-offs

| Risk | Mitigation |
|---|---|
| Design token mismatch between CSS and HTML spec | Define all tokens in `index.css` `@theme` block, reference HTML spec values directly |
| API contract drift (backend changes field names) | TypeScript types mirror Go DTOs exactly; run `go test` and `npm run build` before deploy |
| Result animation timing differs from spec | Use exact 50ms `setTimeout` to remove `opacity-0 translate-y-10` classes, matching JS mock |
| Mobile responsive breakpoints misaligned | Use `md:` breakpoint (768px) consistently per HTML spec, test at 375px and 1440px |
