package handler

import (
	"backend/internal/domain"
	"backend/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	paymentUsecase domain.PaymentUsecase
}

func NewPaymentHandler(paymentUsecase domain.PaymentUsecase) *PaymentHandler {
	return &PaymentHandler{paymentUsecase: paymentUsecase}
}

func (h *PaymentHandler) ProcessPayment(c *gin.Context) {
	var req domain.ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	payment, err := h.paymentUsecase.ProcessPayment(&req)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Pembayaran berhasil diproses", payment)
}

func (h *PaymentHandler) GetByOrderID(c *gin.Context) {
	orderIDStr := c.Param("order_id")
	orderID, err := strconv.ParseUint(orderIDStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "Order ID tidak valid")
		return
	}

	payment, err := h.paymentUsecase.GetByOrderID(uint(orderID))
	if err != nil {
		response.ErrorJSON(c, http.StatusNotFound, "Pembayaran tidak ditemukan untuk order tersebut")
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil data pembayaran", payment)
}
