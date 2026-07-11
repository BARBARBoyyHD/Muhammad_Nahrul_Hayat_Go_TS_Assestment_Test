package db

import (
	"context"
	"database/sql"
)

func CheckAssignment(ctx context.Context, DB *sql.DB, flightNumber string, flightDate string) (bool, error) {
	var exists bool
	err := DB.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM vouchers WHERE flight_number = ? AND flight_date = ?)`,
		flightNumber, flightDate,
	).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func InsertAssignment(ctx context.Context, DB *sql.DB, flightNumber string, flightDate string, crewName string, crewId string, aircraftType string, seat1 string, seat2 string, seat3 string, createdAt string) error {
	_, err := DB.ExecContext(ctx,
		`INSERT INTO vouchers (flight_number, flight_date, crew_name, crew_id, aircraft_type, seat1, seat2, seat3, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		flightNumber, flightDate, crewName, crewId, aircraftType, seat1, seat2, seat3, createdAt,
	)
	return err
}
