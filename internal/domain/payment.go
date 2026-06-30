package domain

import "time"

type Payment struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	OrderID       uint       `gorm:"uniqueIndex;not null" json:"order_id"`
	PaymentMethod string     `gorm:"type:varchar(50);not null" json:"payment_method"` // cash, qris, bank_transfer
	PaymentStatus string     `gorm:"type:varchar(50);default:'pending'" json:"payment_status"` // pending, completed, failed
	TransactionID *string    `gorm:"type:varchar(255)" json:"transaction_id"` // nullable
	PaidAt        *time.Time `json:"paid_at"` // nullable
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type ProcessPaymentRequest struct {
	OrderID       uint   `json:"order_id" binding:"required"`
	PaymentMethod string `json:"payment_method" binding:"required,oneof=cash qris bank_transfer"`
	TransactionID string `json:"transaction_id"`
}

type PaymentRepository interface {
	Create(payment *Payment) error
	GetByID(id uint) (*Payment, error)
	GetByOrderID(orderID uint) (*Payment, error)
	Update(payment *Payment) error
}

type PaymentUsecase interface {
	ProcessPayment(req *ProcessPaymentRequest) (*Payment, error)
	GetByOrderID(orderID uint) (*Payment, error)
}
