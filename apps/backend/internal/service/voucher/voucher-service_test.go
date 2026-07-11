package voucher_service

import (
	"context"
	"database/sql"
	"testing"

	"backend/internal/interface/airlinevoucher"

	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`CREATE TABLE vouchers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		crew_name TEXT NOT NULL,
		crew_id TEXT NOT NULL,
		flight_number TEXT NOT NULL,
		flight_date TEXT NOT NULL,
		aircraft_type TEXT NOT NULL,
		seat1 TEXT NOT NULL,
		seat2 TEXT NOT NULL,
		seat3 TEXT NOT NULL,
		created_at TEXT NOT NULL
	)`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}
	return db
}

func TestAssignSeats_Success(t *testing.T) {
	db := setupTestDB(t)
	svc := &VoucherService{DB: db}

	input := &airline_voucher.GenerateRequest{
		Name:         "Sarah",
		ID:           "98123",
		FlightNumber: "GA102",
		Date:         "2025-07-12",
		Aircraft:     "Airbus 320",
	}

	seats, err := svc.AssignSeats(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(seats) != 3 {
		t.Fatalf("expected 3 seats, got %d", len(seats))
	}
}

func TestAssignSeats_Duplicate(t *testing.T) {
	db := setupTestDB(t)
	svc := &VoucherService{DB: db}

	input := &airline_voucher.GenerateRequest{
		Name:         "Sarah",
		ID:           "98123",
		FlightNumber: "GA102",
		Date:         "2025-07-12",
		Aircraft:     "Airbus 320",
	}

	_, err := svc.AssignSeats(context.Background(), input)
	if err != nil {
		t.Fatalf("first call should succeed: %v", err)
	}

	_, err = svc.AssignSeats(context.Background(), input)
	if err != ErrVoucherAlreadyExists {
		t.Fatalf("expected ErrVoucherAlreadyExists, got %v", err)
	}
}

func TestAssignSeats_UnknownAircraft(t *testing.T) {
	db := setupTestDB(t)
	svc := &VoucherService{DB: db}

	input := &airline_voucher.GenerateRequest{
		Name:         "Sarah",
		ID:           "98123",
		FlightNumber: "GA102",
		Date:         "2025-07-12",
		Aircraft:     "Boeing 747",
	}

	_, err := svc.AssignSeats(context.Background(), input)
	if err != ErrUnknownAircraft {
		t.Fatalf("expected ErrUnknownAircraft, got %v", err)
	}
}

func TestCheckVoucherExist(t *testing.T) {
	db := setupTestDB(t)
	svc := &VoucherService{DB: db}

	// Insert a voucher directly
	_, err := db.Exec(`INSERT INTO vouchers (crew_name, crew_id, flight_number, flight_date, aircraft_type, seat1, seat2, seat3, created_at)
		VALUES ('Sarah', '98123', 'GA102', '2025-07-12', 'Airbus 320', '1A', '1B', '1C', '2025-07-11T12:00:00Z')`)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	exists, err := svc.CheckVoucherExist(context.Background(), &airline_voucher.CheckRequest{
		FlightNumber: "GA102",
		Date:         "2025-07-12",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !exists {
		t.Fatal("expected exists=true")
	}

	// Non-existent flight
	exists, err = svc.CheckVoucherExist(context.Background(), &airline_voucher.CheckRequest{
		FlightNumber: "GA999",
		Date:         "2025-07-12",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exists {
		t.Fatal("expected exists=false")
	}
}
