## ADDED Requirements

### Requirement: Error banner displays with icon, heading, message, and close button
The system SHALL render an error banner containing a warning icon, a heading "Voucher Generation Conflict" (for conflict errors) or "Generation Failed" (for other errors), the error message text, and a close button.

#### Scenario: Error banner renders with correct structure
- **WHEN** an error occurs
- **THEN** the error banner SHALL be visible at the top of the main content area
- **THEN** the banner SHALL contain a Material Symbols `warning` icon
- **THEN** the banner SHALL contain a heading element
- **THEN** the banner SHALL contain the error message text
- **THEN** the banner SHALL contain a close button with a `close` icon

### Requirement: Error banner is dismissible
The system SHALL hide the error banner when the user clicks the close button.

#### Scenario: Close button hides banner
- **WHEN** the user clicks the close button on the error banner
- **THEN** the error banner SHALL be hidden
- **THEN** the form SHALL remain visible and usable

### Requirement: Error banner clears on new form submission
The system SHALL hide the error banner when the user submits a new form request.

#### Scenario: New submission clears previous error
- **WHEN** the user submits the form after a previous error
- **THEN** the error banner SHALL be hidden before the new API call begins
