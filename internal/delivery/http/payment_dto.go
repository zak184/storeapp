package httpdelivery

type PayOrderRequest struct {
	PaidAmount int64 `json:"paid_amount"`
}

type OrderActionResponse struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}
