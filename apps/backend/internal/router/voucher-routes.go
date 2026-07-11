package router

import (
	"database/sql"
	"net/http"

	"backend/internal/handler/voucher"
	"backend/internal/service/voucher"
)

func VoucherRoutes(DB *sql.DB, mux *http.ServeMux) {
	voucherService := &voucher_service.VoucherService{DB: DB}
	voucherHandler := &voucher_handler.VoucherHandler{Service: voucherService}

	mux.HandleFunc("POST /api/check", voucherHandler.HandleCheck)
	mux.HandleFunc("POST /api/generate", voucherHandler.HandleGenerate)
}
