## ADDED Requirements

### Requirement: Voucher form renders five input fields
The system SHALL render a form with exactly five fields: Crew Name (text), Crew ID (text), Flight Number (text), Flight Date (date picker), and Aircraft Type (select with options "ATR", "Airbus 320", "Boeing 737 Max").

#### Scenario: All fields render on page load
- **WHEN** the user navigates to the home page
- **THEN** the form SHALL display five input fields with the correct labels and placeholder values

#### Scenario: Aircraft type select has three options
- **WHEN** the user opens the Aircraft Type dropdown
- **THEN** the dropdown SHALL contain exactly "ATR", "Airbus 320", and "Boeing 737 Max"

### Requirement: Form validates required fields before submission
The system SHALL validate that all five fields are non-empty before calling the API. If any field is empty, the form SHALL not submit and SHALL show validation messages.

#### Scenario: Empty fields prevent submission
- **WHEN** the user clicks "GENERATE VOUCHERS" with one or more empty fields
- **THEN** the form SHALL not call the API
- **THEN** the form SHALL visually indicate which fields are required

### Requirement: Form shows loading state during API call
The system SHALL disable the submit button and show a loading indicator while the API request is in flight.

#### Scenario: Button disabled during loading
- **WHEN** the user submits the form
- **THEN** the submit button SHALL be disabled
- **THEN** the submit button text SHALL indicate loading state

### Requirement: Form resets after successful generation
The system SHALL reset all form fields to empty after a successful voucher generation.

#### Scenario: Fields clear on success
- **WHEN** the API returns a successful response with seats
- **THEN** all form fields SHALL be cleared to empty values
