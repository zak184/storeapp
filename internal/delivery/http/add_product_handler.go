package httpdelivery

import (
	"encoding/json"
	"net/http"
	"storeapp/internal/usecase"
	"storeapp/pkg/httputil"
)

type CreateAddProduct struct {
	AddProdukUc usecase.AddOrderUseCase
}

func NewAddProduct(Add usecase.AddOrderUseCase) *CreateAddProduct {
	return &CreateAddProduct{AddProdukUc: Add}
}

func (h *CreateAddProduct) HandleCreateAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteError(w, http.StatusBadRequest, "method tidak valid")
		return
	}

	var req []CreateAddProductReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "json tidak valid")
		return
	}

	dataReq := ToAddProductDto(req)

	err := h.AddProdukUc.AddNewProduk(dataReq)

	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "salah")
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, "produk berhasil di tambahkan")

}
