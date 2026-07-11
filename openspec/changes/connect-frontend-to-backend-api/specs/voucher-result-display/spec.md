## ADDED Requirements

### Requirement: Result section displays three voucher cards
The system SHALL display exactly three voucher cards after successful generation. Each card SHALL show the seat number in `font-data-mono`, the text "Issued To" with the crew ID, and a QR code placeholder icon.

#### Scenario: Three cards render with seat numbers
- **WHEN** the API returns `["3B", "7C", "14D"]`
- **THEN** the system SHALL display three cards labeled "Seat 1: 3B", "Seat 2: 7C", "Seat 3: 14D"

### Requirement: Voucher card has perforated top edge
Each voucher card SHALL have a perforated top edge matching the `.voucher-perforation` CSS class from the design spec.

#### Scenario: Perforation pattern is visible
- **WHEN** a voucher card is rendered
- **THEN** the card SHALL have a perforated top edge with the radial gradient pattern

### Requirement: Voucher card shows crew ID
Each voucher card SHALL display the crew ID below the seat number, prefixed with `#`.

#### Scenario: Crew ID displayed on each card
- **WHEN** the crew ID is "98123"
- **THEN** each card SHALL display "#98123" below the seat number

### Requirement: Result section animates in
The result section SHALL start invisible (`opacity-0 translate-y-10`) and animate to visible after a 50ms delay.

#### Scenario: Result fades in with slide-up
- **WHEN** the API returns successfully
- **THEN** the result section SHALL be rendered with `opacity-0 translate-y-10`
- **THEN** after 50ms, the opacity and translate classes SHALL be removed
