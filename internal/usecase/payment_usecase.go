package usecase

import (
	"backend/internal/domain"
	"errors"
	"time"
)

type paymentUsecase struct {
	paymentRepo domain.PaymentRepository
	orderRepo   domain.OrderRepository
}

func NewPaymentUsecase(paymentRepo domain.PaymentRepository, orderRepo domain.OrderRepository) domain.PaymentUsecase {
	return &paymentUsecase{
		paymentRepo: paymentRepo,
		orderRepo:   orderRepo,
	}
}

func (u *paymentUsecase) ProcessPayment(req *domain.ProcessPaymentRequest) (*domain.Payment, error) {
	order, err := u.orderRepo.GetByID(req.OrderID)
	if err != nil {
		return nil, errors.New("order tidak ditemukan")
	}

	if order.Status == "completed" || order.Status == "cancelled" {
		return nil, errors.New("order sudah selesai atau dibatalkan")
	}

	now := time.Now()
	txID := req.TransactionID
	var txPtr *string
	if txID != "" {
		txPtr = &txID
	}

	payment := &domain.Payment{
		OrderID:       req.OrderID,
		PaymentMethod: req.PaymentMethod,
		PaymentStatus: "completed", // auto-completed for now
		TransactionID: txPtr,
		PaidAt:        &now,
	}

	// Check if payment already exists
	existingPayment, err := u.paymentRepo.GetByOrderID(req.OrderID)
	if err == nil && existingPayment != nil {
		existingPayment.PaymentMethod = req.PaymentMethod
		existingPayment.PaymentStatus = "completed"
		existingPayment.TransactionID = txPtr
		existingPayment.PaidAt = &now
		err = u.paymentRepo.Update(existingPayment)
		payment = existingPayment
	} else {
		err = u.paymentRepo.Create(payment)
	}

	if err != nil {
		return nil, err
	}

	// Update order status to completed
	order.Status = "completed"
	_ = u.orderRepo.Update(order)

	return payment, nil
}

func (u *paymentUsecase) GetByOrderID(orderID uint) (*domain.Payment, error) {
	return u.paymentRepo.GetByOrderID(orderID)
}
