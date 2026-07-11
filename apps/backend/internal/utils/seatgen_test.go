package utils

import (
	"testing"
)

func TestGenerateRandomSeats_ReturnsThreeSeats(t *testing.T) {
	for name := range SeatLayouts {
		t.Run(name, func(t *testing.T) {
			seats, err := GenerateRandomSeats(name)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(seats) != 3 {
				t.Fatalf("expected 3 seats, got %d: %v", len(seats), seats)
			}
		})
	}
}

func TestGenerateRandomSeats_ATR_NoBOrE(t *testing.T) {
	for range 100 {
		seats, err := GenerateRandomSeats("ATR")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, s := range seats {
			last := s[len(s)-1]
			if last == 'B' || last == 'E' {
				t.Fatalf("ATR generated invalid seat letter %c in seat %s", last, s)
			}
		}
	}
}

func TestGenerateRandomSeats_Unique(t *testing.T) {
	for name := range SeatLayouts {
		t.Run(name, func(t *testing.T) {
			for range 50 {
				seats, err := GenerateRandomSeats(name)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if seats[0] == seats[1] || seats[0] == seats[2] || seats[1] == seats[2] {
					t.Fatalf("duplicate seats generated: %v", seats)
				}
			}
		})
	}
}

func TestGenerateRandomSeats_UnknownAircraft(t *testing.T) {
	_, err := GenerateRandomSeats("Boeing 747")
	if err == nil {
		t.Fatal("expected error for unknown aircraft, got nil")
	}
}
