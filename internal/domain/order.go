package domain

import (
	"errors"
	"fmt"
	"time"
)

const (
	OrderStatusPending   = "PENDING"
	OrderStatusPaid      = "PAID"
	OrderStatusCancelled = "CANCELLED"
)

var (
	ErrOrderNotFound     = errors.New("pesanan tidak ditemukan")
	ErrInvalidOrderState = errors.New("status pesanan tidak valid untuk aksi ini")
	ErrPaymentMismatch   = errors.New("nominal pembayaran tidak sesuai total tagihan")
	ErrInvalidCustomerID = errors.New("customer_id wajib diisi")
)

type OrderLine struct {
	ProductID   string
	ProductName string
	UnitPrice   int64
	Quantity    int
	LineTotal   int64
}

type Order struct {
	ID          string
	CustomerID  string
	Status      string
	Lines       []OrderLine
	TotalAmount int64
	CreatedAt   time.Time
	PaidAt      *time.Time
	CancelledAt *time.Time
}

func NewPendingOrder(customerID string, lines []OrderLine, createdAt time.Time) (*Order, error) {
	if customerID == "" {
		return nil, ErrInvalidCustomerID
	}
	if len(lines) == 0 {
		return nil, ErrEmptyCart
	}

	var total int64
	for i := range lines {
		if lines[i].Quantity <= 0 || lines[i].UnitPrice < 0 {
			return nil, ErrInvalidQty
		}
		lines[i].LineTotal = lines[i].UnitPrice * int64(lines[i].Quantity)
		total += lines[i].LineTotal
	}

	return &Order{
		ID:          fmt.Sprintf("ord-%d", createdAt.UnixNano()),
		CustomerID:  customerID,
		Status:      OrderStatusPending,
		Lines:       lines,
		TotalAmount: total,
		CreatedAt:   createdAt,
	}, nil
}

// Aturan Entity: hanya order PENDING dengan nominal pas yang bisa dibayar
func (o *Order) CompletePayment(paidAmount int64, paidTime time.Time) error {
	if o.Status != OrderStatusPending {
		return ErrInvalidOrderState
	}
	if paidAmount != o.TotalAmount {
		return ErrPaymentMismatch
	}
	o.Status = OrderStatusPaid
	o.PaidAt = &paidTime
	return nil
}

// Aturan Entity: hanya order PENDING yang bisa dibatalkan
func (o *Order) CancelOrder(cancelTime time.Time) error {
	if o.Status != OrderStatusPending {
		return ErrInvalidOrderState
	}
	o.Status = OrderStatusCancelled
	o.CancelledAt = &cancelTime
	return nil
}
