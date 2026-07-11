## ADDED Requirements

### Requirement: TopAppBar is fixed at the top
The system SHALL render a fixed TopAppBar at the top of every page containing "AeroVoucher" branding, an account circle icon, and a settings icon.

#### Scenario: TopAppBar renders correctly
- **WHEN** the page loads
- **THEN** a fixed header SHALL be visible at the top
- **THEN** the header SHALL display "AeroVoucher"
- **THEN** the header SHALL contain `account_circle` and `settings` Material Symbols icons

### Requirement: Sidebar renders on desktop (md+)
The system SHALL render a sidebar navigation on screens 768px and wider. The sidebar SHALL contain "Crew Ops" heading, four nav items (Generator, History, Fleet List, Support), and a user profile card at the bottom.

#### Scenario: Sidebar visible on desktop
- **WHEN** the viewport width is 768px or greater
- **THEN** a sidebar SHALL be visible on the left side
- **THEN** the sidebar SHALL contain navigation items

#### Scenario: Sidebar hidden on mobile
- **WHEN** the viewport width is less than 768px
- **THEN** the sidebar SHALL NOT be visible

### Requirement: BottomNav renders on mobile (<md)
The system SHALL render a fixed bottom navigation bar on screens smaller than 768px with three items: Voucher, History, Profile.

#### Scenario: BottomNav visible on mobile
- **WHEN** the viewport width is less than 768px
- **THEN** a bottom navigation bar SHALL be visible at the bottom of the viewport
- **THEN** the bar SHALL contain three navigation items
