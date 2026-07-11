package voucher_service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"backend/internal/db"
	"backend/internal/interface/airlinevoucher"
	"backend/internal/utils"
)

var (
	// ErrVoucherAlreadyExists is returned when vouchers already exist for the given flight and date.
	ErrVoucherAlreadyExists = errors.New("vouchers already exist for this flight and date")
	// ErrUnknownAircraft is returned when the requested aircraft type is not in the seat layout map.
	ErrUnknownAircraft = errors.New("unknown aircraft type")
)

// VoucherService handles business logic for voucher check and generation.
type VoucherService struct {
	DB *sql.DB
}

// CheckVoucherExist returns whether a voucher already exists for the given flight and date.
func (s *VoucherService) CheckVoucherExist(ctx context.Context, input *airline_voucher.CheckRequest) (bool, error) {
	return db.CheckAssignment(ctx, s.DB, input.FlightNumber, input.Date)
}

// AssignSeats checks for existing vouchers, generates 3 random seats, and persists them.
// Returns ErrVoucherAlreadyExists if vouchers exist, or ErrUnknownAircraft for invalid aircraft types.
func (s *VoucherService) AssignSeats(ctx context.Context, input *airline_voucher.GenerateRequest) ([]string, error) {
	exists, err := db.CheckAssignment(ctx, s.DB, input.FlightNumber, input.Date)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrVoucherAlreadyExists
	}

	seats, err := utils.GenerateRandomSeats(input.Aircraft)
	if err != nil {
		return nil, ErrUnknownAircraft
	}

	now := time.Now().UTC().Format(time.RFC3339)
	err = db.InsertAssignment(ctx, s.DB, input.FlightNumber, input.Date, input.Name, input.ID, input.Aircraft, seats[0], seats[1], seats[2], now)
	if err != nil {
		return nil, err
	}

	return seats, nil
}
