package voucher_handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	voucher_service "backend/internal/service/voucher"

	_ "modernc.org/sqlite"
)

func setupHandler(t *testing.T) *VoucherHandler {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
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

	svc := &voucher_service.VoucherService{DB: db}
	return &VoucherHandler{Service: svc}
}

func TestHandleCheck_ReturnsFalse(t *testing.T) {
	h := setupHandler(t)
	body := `{"flightNumber":"GA102","date":"2025-07-12"}`
	req := httptest.NewRequest(http.MethodPost, "/api/check", strings.NewReader(body))
	w := httptest.NewRecorder()

	h.HandleCheck(w, req)

	res := w.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}

	var data map[string]bool
	json.NewDecoder(res.Body).Decode(&data)
	if data["exists"] != false {
		t.Fatal("expected exists=false")
	}
}

func TestHandleCheck_ReturnsTrue(t *testing.T) {
	h := setupHandler(t)

	// Pre-insert a voucher
	_, err := h.Service.DB.ExecContext(context.Background(),
		`INSERT INTO vouchers (crew_name, crew_id, flight_number, flight_date, aircraft_type, seat1, seat2, seat3, created_at)
		VALUES ('Sarah', '98123', 'GA102', '2025-07-12', 'Airbus 320', '1A', '1B', '1C', '2025-07-11T12:00:00Z')`)
	if err != nil {
		t.Fatalf("failed to insert: %v", err)
	}

	body := `{"flightNumber":"GA102","date":"2025-07-12"}`
	req := httptest.NewRequest(http.MethodPost, "/api/check", strings.NewReader(body))
	w := httptest.NewRecorder()

	h.HandleCheck(w, req)

	res := w.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}

	var data map[string]bool
	json.NewDecoder(res.Body).Decode(&data)
	if data["exists"] != true {
		t.Fatal("expected exists=true")
	}
}

func TestHandleGenerate_Success(t *testing.T) {
	h := setupHandler(t)
	body := `{"name":"Sarah","id":"98123","flightNumber":"GA102","date":"2025-07-12","aircraft":"Airbus 320"}`
	req := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(body))
	w := httptest.NewRecorder()

	h.HandleGenerate(w, req)

	res := w.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", res.StatusCode)
	}

	var data struct {
		Success bool     `json:"success"`
		Seats   []string `json:"seats"`
	}
	json.NewDecoder(res.Body).Decode(&data)
	if !data.Success {
		t.Fatal("expected success=true")
	}
	if len(data.Seats) != 3 {
		t.Fatalf("expected 3 seats, got %d", len(data.Seats))
	}
}

func TestHandleGenerate_Conflict(t *testing.T) {
	h := setupHandler(t)

	// First call succeeds
	body1 := `{"name":"Sarah","id":"98123","flightNumber":"GA102","date":"2025-07-12","aircraft":"Airbus 320"}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(body1))
	w1 := httptest.NewRecorder()
	h.HandleGenerate(w1, req1)
	if w1.Result().StatusCode != http.StatusCreated {
		t.Fatal("first generate should succeed")
	}

	// Second call on same flight+date should 409
	body2 := `{"name":"John","id":"55432","flightNumber":"GA102","date":"2025-07-12","aircraft":"ATR"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(body2))
	w2 := httptest.NewRecorder()
	h.HandleGenerate(w2, req2)

	res := w2.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409, got %d", res.StatusCode)
	}

	var data map[string]interface{}
	json.NewDecoder(res.Body).Decode(&data)
	msg, ok := data["message"].(string)
	if !ok || msg == "" {
		t.Fatal("expected error message in response")
	}
}

func TestHandleGenerate_EmptyFields(t *testing.T) {
	h := setupHandler(t)
	body := `{"name":"","id":"","flightNumber":"","date":"","aircraft":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(body))
	w := httptest.NewRecorder()

	h.HandleGenerate(w, req)

	res := w.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.StatusCode)
	}
}

func TestHandleCheck_EmptyFields(t *testing.T) {
	h := setupHandler(t)
	body := `{"flightNumber":"","date":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/check", strings.NewReader(body))
	w := httptest.NewRecorder()

	h.HandleCheck(w, req)

	res := w.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.StatusCode)
	}
}
