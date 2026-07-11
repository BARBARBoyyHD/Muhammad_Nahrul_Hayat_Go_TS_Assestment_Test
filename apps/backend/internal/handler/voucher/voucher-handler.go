package voucher_handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"backend/internal/interface/airlinevoucher"
	"backend/internal/lib"
	voucher_service "backend/internal/service/voucher"
)

type VoucherHandler struct {
	Service *voucher_service.VoucherService
}

func (h *VoucherHandler) HandleCheck(w http.ResponseWriter, r *http.Request) {
	var input airline_voucher.CheckRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		lib.JsonErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	if input.FlightNumber == "" || input.Date == "" {
		lib.JsonErrorResponse(w, http.StatusBadRequest, "flightNumber and date are required")
		return
	}

	exists, err := h.Service.CheckVoucherExist(r.Context(), &input)
	if err != nil {
		lib.JsonErrorResponse(w, http.StatusInternalServerError, "Database error")
		return
	}

	lib.JsonVoucherExistResponse(w, exists)
}

func (h *VoucherHandler) HandleGenerate(w http.ResponseWriter, r *http.Request) {
	var input airline_voucher.GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		lib.JsonErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	if input.Name == "" || input.ID == "" || input.FlightNumber == "" || input.Date == "" || input.Aircraft == "" {
		lib.JsonErrorResponse(w, http.StatusBadRequest, "name, id, flightNumber, date, and aircraft are required")
		return
	}

	seats, err := h.Service.AssignSeats(r.Context(), &input)
	if err != nil {
		if errors.Is(err, voucher_service.ErrVoucherAlreadyExists) {
			lib.JsonErrorResponse(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, voucher_service.ErrUnknownAircraft) {
			lib.JsonErrorResponse(w, http.StatusBadRequest, err.Error())
			return
		}
		lib.JsonErrorResponse(w, http.StatusInternalServerError, "Database error")
		return
	}

	lib.JsonVoucherCreatedResponse(w, seats)
}
