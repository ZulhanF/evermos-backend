package handler

import (
	"encoding/json"
	"evermos-backend/internal/middleware"
	"evermos-backend/internal/service"
	"evermos-backend/pkg/utils"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type TrxHandler struct {
	trxService service.TrxService
}

func NewTrxHandler(trxService service.TrxService) *TrxHandler {
	return &TrxHandler{trxService: trxService}
}

func (h *TrxHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	var body struct {
		MethodBayar string                   `json:"method_bayar"`
		AlamatKirim uint                     `json:"alamat_kirim"`
		DetailTrx   []map[string]interface{} `json:"detail_trx"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid request body"})
		return
	}

	trxID, err := h.trxService.CreateTransaction(userID, body.AlamatKirim, body.MethodBayar, body.DetailTrx)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, trxID)
}

func (h *TrxHandler) GetTransactionByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	vars := mux.Vars(r)
	trxID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid transaction ID"})
		return
	}

	trx, err := h.trxService.GetTransactionByID(uint(trxID), userID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, trx)
}

func (h *TrxHandler) GetMyTransactions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	// Get pagination params
	pagination := utils.GetPaginationParams(
		r.URL.Query().Get("page"),
		r.URL.Query().Get("limit"),
	)

	trxs, err := h.trxService.GetMyTransactions(userID, pagination.Limit, pagination.GetOffset())
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	response := map[string]interface{}{
		"data":  trxs,
		"page":  pagination.Page,
		"limit": pagination.Limit,
	}

	utils.SuccessResponse(w, response)
}
