package utils

import (
	"fmt"
	"math/rand"
	"time"
)

// AircraftLayout defines the seat geometry for an aircraft type.
type AircraftLayout struct {
	MinRow  int
	MaxRow  int
	Letters []string
}

// SeatLayouts maps aircraft type names to their seat layouts.
// ATR uses a 2-2 configuration (A, C, D, F). Airbus 320 and Boeing 737 Max use 3-3 (A-F).
var SeatLayouts = map[string]AircraftLayout{
	"ATR":            {MinRow: 1, MaxRow: 18, Letters: []string{"A", "C", "D", "F"}},
	"Airbus 320":     {MinRow: 1, MaxRow: 32, Letters: []string{"A", "B", "C", "D", "E", "F"}},
	"Boeing 737 Max": {MinRow: 1, MaxRow: 32, Letters: []string{"A", "B", "C", "D", "E", "F"}},
}

// GenerateRandomSeats returns 3 unique random seat identifiers for the given aircraft type.
// Uses a Fisher-Yates shuffle of the full seat pool for O(n) guaranteed-unique selection.
// Returns an error if the aircraft type is unknown.
func GenerateRandomSeats(aircraft string) ([]string, error) {
	layout, ok := SeatLayouts[aircraft]
	if !ok {
		return nil, fmt.Errorf("unknown aircraft type: %s", aircraft)
	}

	var pool []string
	for row := layout.MinRow; row <= layout.MaxRow; row++ {
		for _, letter := range layout.Letters {
			pool = append(pool, fmt.Sprintf("%d%s", row, letter))
		}
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rng.Shuffle(len(pool), func(i, j int) {
		pool[i], pool[j] = pool[j], pool[i]
	})

	return pool[:3], nil
}
