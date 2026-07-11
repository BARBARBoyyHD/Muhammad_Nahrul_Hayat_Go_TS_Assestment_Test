## ADDED Requirements

### Requirement: System checks for existing voucher before generation
The system SHALL call `POST /api/check` with `flightNumber` and `date` before generating. If `exists` is `true`, the system SHALL NOT call `POST /api/generate` and SHALL display an error.

#### Scenario: Duplicate flight and date shows conflict error
- **WHEN** the backend returns `{"exists": true}` from `/api/check`
- **THEN** the system SHALL display an error banner with message "Vouchers already exist for flight {flightNumber} on {date}"
- **THEN** the system SHALL NOT call `/api/generate`

#### Scenario: No existing voucher proceeds to generate
- **WHEN** the backend returns `{"exists": false}` from `/api/check`
- **THEN** the system SHALL proceed to call `POST /api/generate` with the full form data

### Requirement: System generates voucher via POST /api/generate
The system SHALL call `POST /api/generate` with `name`, `id`, `flightNumber`, `date`, and `aircraft`. On success, it SHALL display the returned seats.

#### Scenario: Successful generation shows seats
- **WHEN** `/api/generate` returns `{"success": true, "seats": ["3B", "7C", "14D"]}`
- **THEN** the system SHALL display three voucher cards with the seat numbers

### Requirement: System displays error for unknown aircraft type
The system SHALL display an error banner when the backend returns a 400 error for unknown aircraft type.

#### Scenario: Unknown aircraft shows error
- **WHEN** `/api/generate` returns a 400 status with message "unknown aircraft type"
- **THEN** the system SHALL display an error banner with the error message

### Requirement: System handles server errors gracefully
The system SHALL display a generic error message when the backend returns a 500 error or the network request fails.

#### Scenario: Server error shows generic message
- **WHEN** the API returns a 500 status or the network request fails
- **THEN** the system SHALL display an error banner with the error message from the response or "Unknown error" if unavailable
