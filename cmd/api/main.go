package main

import (
	"log"
	"net/http"
	"strings"

	httpdelivery "storeapp/internal/delivery/http"
	"storeapp/internal/domain"
	"storeapp/internal/repository/memory"
	"storeapp/internal/usecase"
	"storeapp/pkg/clock"
	"storeapp/pkg/httputil"
)

func main() {
	// initialProducts := []*domain.Product{
	// 	{ID: "prd-1", SKU: "KB-01", Name: "Mechanical Keyboard", Price: 450000, Stock: 10},
	// 	{ID: "prd-2", SKU: "MS-02", Name: "Wireless Mouse", Price: 150000, Stock: 20},
	// }

	initialCarts := []*domain.Cart{
		{
			CustomerID: "cust-101",
			Items: []domain.CartItem{
				{ProductID: "prd-1", Quantity: 1},
				{ProductID: "prd-2", Quantity: 2},
			},
		},
		{
			CustomerID: "cust-102",
			Items: []domain.CartItem{
				{ProductID: "prd-1", Quantity: 3},
				{ProductID: "prd-2", Quantity: 4},
			},
		},
		{
			CustomerID: "cust-103",
			Items: []domain.CartItem{
				{ProductID: "prd-3", Quantity: 3},
				{ProductID: "prd-4", Quantity: 4},
			},
		},
	}

	clk := clock.NewSystemClock()

	productRepo := memory.NewProductRepository()
	cartRepo := memory.NewCartRepository(initialCarts)
	orderRepo := memory.NewOrderRepository()

	placeOrderUC := usecase.NewPlaceOrderUseCase(productRepo, cartRepo, orderRepo, clk)
	payOrderUC := usecase.NewPayOrderUseCase(orderRepo, clk)
	cancelOrderUC := usecase.NewCancelOrderUseCase(orderRepo, productRepo, clk)
	addProduk := usecase.NewAddProduct(productRepo, productRepo, clk)

	orderHandler := httpdelivery.NewOrderHandler(placeOrderUC, cancelOrderUC)
	paymentHandler := httpdelivery.NewPaymentHandler(payOrderUC)
	addprodukHandler := httpdelivery.NewAddProduct(*addProduk)

	mux := http.NewServeMux()
	mux.HandleFunc("/orders", orderHandler.HandleCreateOrder)
	mux.HandleFunc("/add", addprodukHandler.HandleCreateAdd)

	// mux.HandleFunc("/produk/" func (w http.ResponseWriter, r *http.Request) {

	// })

	mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/pay"):
			paymentHandler.HandlePayOrder(w, r)
		case strings.HasSuffix(r.URL.Path, "/cancel"):
			orderHandler.HandleCancelOrder(w, r)
		default:
			httputil.WriteError(w, http.StatusNotFound, "endpoint tidak ditemukan")
		}
	})

	log.Println("Server storeapp jalan di :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
