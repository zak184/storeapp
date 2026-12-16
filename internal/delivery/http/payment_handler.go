package httpdelivery

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"storeapp/internal/domain"
	"storeapp/internal/usecase"
	"storeapp/pkg/httputil"
)

type PaymentHandler struct {
	payUC *usecase.PayOrderUseCase
}

func NewPaymentHandler(payUC *usecase.PayOrderUseCase) *PaymentHandler {
	return &PaymentHandler{payUC: payUC}
}

// POST /orders/{id}/pay
func (h *PaymentHandler) HandlePayOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	trimmed := strings.TrimPrefix(r.URL.Path, "/orders/")
	parts := strings.Split(strings.Trim(trimmed, "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] != "pay" {
		httputil.WriteError(w, http.StatusNotFound, "endpoint tidak ditemukan")
		return
	}
	orderID := parts[0]

	var req PayOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "json tidak valid")
		return
	}

	order, err := h.payUC.SettleOrderPayment(orderID, req.PaidAmount)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrOrderNotFound):
			httputil.WriteError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrInvalidOrderState):
			httputil.WriteError(w, http.StatusConflict, err.Error())
		case errors.Is(err, domain.ErrPaymentMismatch):
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "kesalahan internal server")
		}
		return
	}

	httputil.WriteJSON(w, http.StatusOK, OrderActionResponse{
		OrderID: order.ID,
		Status:  order.Status,
		Message: "pembayaran pesanan berhasil",
	})
}
