## 1. Foundation & Setup

- [x] 1.1 Configure Vite proxy in `vite.config.ts` to forward `/api` → `http://localhost:8080`
- [x] 1.2 Add Material Symbols Outlined font link to `index.html`
- [x] 1.3 Define all custom `@theme` tokens in `index.css` (colors, fonts, spacing, border radii from design spec)
- [x] 1.4 Add `voucher-perforation` and `hide-scrollbar` custom CSS utility classes in `index.css`

## 2. Types & API Layer

- [x] 2.1 Create `src/types/voucher.ts` with `CheckRequest`, `CheckResponse`, `GenerateRequest`, `GenerateResponse` interfaces matching Go DTOs
- [x] 2.2 Create `src/api/voucher.ts` with `checkVoucher()` and `generateVoucher()` fetch wrappers returning typed responses

## 3. State Management Hook

- [x] 3.1 Create `src/hooks/useVoucher.ts` with `VoucherState` discriminated union type and `useReducer`-based hook
- [x] 3.2 Implement reducer actions: LOADING, SUCCESS, ERROR, RESET

## 4. Layout Components

- [x] 4.1 Create `src/components/TopAppBar.tsx` with "AeroVoucher" branding and action icons
- [x] 4.2 Create `src/components/Sidebar.tsx` with Crew Ops nav items and user profile card (desktop only)
- [x] 4.3 Create `src/components/BottomNav.tsx` with three nav items (mobile only)
- [x] 4.4 Create `src/components/Layout.tsx` composing TopAppBar + Sidebar + BottomNav + main content slot

## 5. Feature Components

- [x] 5.1 Create `src/components/ErrorBanner.tsx` with warning icon, heading, message, and close button
- [x] 5.2 Create `src/components/VoucherCard.tsx` with perforated top edge, seat number (mono font), crew ID, and QR placeholder icon
- [x] 5.3 Create `src/components/VoucherResult.tsx` with success banner and three VoucherCard instances, animated entrance
- [x] 5.4 Create `src/components/VoucherForm.tsx` with five form fields, validation, loading state, and GENERATE VOUCHERS button

## 6. Constants & Helpers

- [x] 6.1 Create `src/config/constants.ts` with AIRCRAFT_TYPES array and API error messages
- [x] 6.2 Create `src/lib/format.ts` with date formatting helper if needed

## 7. Page Integration

- [x] 7.1 Rewrite `src/page/HomePage.tsx` as composition root: instantiates useVoucher hook, renders Layout with form, result, and error banner
- [x] 7.2 Wire form submit to hook's generate function, wire hook's state to ErrorBanner and VoucherResult

## 8. Verification

- [x] 8.1 Run `npm run build` and confirm no TypeScript or build errors
- [ ] 8.2 Start backend with `air` and frontend with `npm run dev`, verify form submits and displays seats
