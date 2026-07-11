## Why

The React frontend is a bare Vite scaffold showing only `<div>HomePage</div>`, while the Go backend API is fully implemented with `POST /api/check` and `POST /api/generate` endpoints. The UI design spec at `docs/ui/voucher_form.html` provides a pixel-perfect Material Design 3 mockup. This change connects all three — building the full React UI per the spec and wiring it to the backend API.

## What Changes

- Create TypeScript types matching the backend API request/response contracts
- Create API client wrappers for `/api/check` and `/api/generate`
- Create a `useVoucher` custom hook with a state machine (idle/loading/success/error)
- Build Layout component with TopAppBar, responsive Sidebar (desktop) / BottomNav (mobile), and main content area
- Build VoucherForm component with 5 fields and validation
- Build VoucherResult component displaying 3 voucher cards
- Build VoucherCard component with perforated top edge, mono-font seat number, QR placeholder
- Build ErrorBanner component with icon, heading, message, close button
- Wire the Vite proxy to forward `/api` to `localhost:8080`
- Update `index.css` with all custom Material Design 3 theme tokens from the spec
- Replace stub HomePage with the full composition root

## Capabilities

### New Capabilities
- `voucher-form`: Crew name, ID, flight number, flight date, and aircraft type form fields with validation
- `voucher-generation`: API client + hook for the check-and-generate flow with conflict detection
- `voucher-result-display`: Three voucher cards showing assigned seats with perforated design and QR placeholder
- `error-handling`: Error banner that surfaces API errors and duplicate voucher conflicts
- `app-layout`: Responsive layout shell — TopAppBar + Sidebar (md+) / BottomNav (mobile)

### Modified Capabilities

None — this is the first frontend implementation.

## Impact

- `apps/frontend/src/` — all new files in api/, types/, hooks/, components/, lib/, config/
- `apps/frontend/vite.config.ts` — add `/api` proxy to `localhost:8080`
- `apps/frontend/src/index.css` — replace single import with full `@theme` block
- `apps/frontend/src/page/HomePage.tsx` — rewrite from stub to composition root
- `docs/ui/voucher_form.html` — reference spec, not modified
