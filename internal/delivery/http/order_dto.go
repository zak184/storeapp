package httpdelivery

import "storeapp/internal/domain"

type CreateOrderRequest struct {
	CustomerID string `json:"customer_id"`
}

type OrderLineResponse struct {
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	UnitPrice   int64  `json:"unit_price"`
	Quantity    int    `json:"quantity"`
	LineTotal   int64  `json:"line_total"`
}

type OrderDetailResponse struct {
	ID          string              `json:"id"`
	CustomerID  string              `json:"customer_id"`
	Status      string              `json:"status"`
	Lines       []OrderLineResponse `json:"lines"`
	TotalAmount int64               `json:"total_amount"`
}

func ToOrderDetailResponse(o *domain.Order) OrderDetailResponse {
	lines := make([]OrderLineResponse, 0, len(o.Lines))
	for _, l := range o.Lines {
		lines = append(lines, OrderLineResponse{
			ProductID:   l.ProductID,
			ProductName: l.ProductName,
			UnitPrice:   l.UnitPrice,
			Quantity:    l.Quantity,
			LineTotal:   l.LineTotal,
		})
	}
	return OrderDetailResponse{
		ID:          o.ID,
		CustomerID:  o.CustomerID,
		Status:      o.Status,
		Lines:       lines,
		TotalAmount: o.TotalAmount,
	}
}
