package httpdelivery

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"storeapp/internal/domain"
	"storeapp/internal/usecase"
	"storeapp/pkg/httputil"
)

type OrderHandler struct {
	placeUC  *usecase.PlaceOrderUseCase
	cancelUC *usecase.CancelOrderUseCase
}

func NewOrderHandler(placeUC *usecase.PlaceOrderUseCase, cancelUC *usecase.CancelOrderUseCase) *OrderHandler {
	return &OrderHandler{
		placeUC:  placeUC,
		cancelUC: cancelUC,
	}
}

// POST /orders
func (h *OrderHandler) HandleCreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "json tidak valid")
		return
	}

	fmt.Println(req)
	order, err := h.placeUC.CreateOrderFromCart(req.CustomerID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrProductNotFound):
			httputil.WriteError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrEmptyCart),
			errors.Is(err, domain.ErrInvalidQty),
			errors.Is(err, domain.ErrInsufficientStock),
			errors.Is(err, domain.ErrInvalidCustomerID):
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "kesalahan internal server")
		}
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, ToOrderDetailResponse(order))
}

// POST /orders/{id}/cancel
func (h *OrderHandler) HandleCancelOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	trimmed := strings.TrimPrefix(r.URL.Path, "/orders/")
	parts := strings.Split(strings.Trim(trimmed, "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] != "cancel" {
		httputil.WriteError(w, http.StatusNotFound, "endpoint tidak ditemukan")
		return
	}
	orderID := parts[0]

	order, err := h.cancelUC.AbortOrderAndRestoreStock(orderID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrOrderNotFound):
			httputil.WriteError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrInvalidOrderState):
			httputil.WriteError(w, http.StatusConflict, err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "kesalahan internal server")
		}
		return
	}

	httputil.WriteJSON(w, http.StatusOK, OrderActionResponse{
		OrderID: order.ID,
		Status:  order.Status,
		Message: "pesanan dibatalkan dan stok dikembalikan",
	})
}
