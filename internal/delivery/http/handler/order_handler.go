package handler

import (
	"backend/internal/domain"
	"backend/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderUsecase domain.OrderUsecase
}

func NewOrderHandler(orderUsecase domain.OrderUsecase) *OrderHandler {
	return &OrderHandler{orderUsecase: orderUsecase}
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req domain.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	var userIDPtr *uint
	userIDVal, exists := c.Get("userID")
	if exists {
		uid := userIDVal.(uint)
		userIDPtr = &uid
	}

	order, err := h.orderUsecase.Create(userIDPtr, &req)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusCreated, "Order berhasil dibuat", order)
}

func (h *OrderHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	order, err := h.orderUsecase.GetByID(uint(id))
	if err != nil {
		response.ErrorJSON(c, http.StatusNotFound, "Order tidak ditemukan")
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil order", order)
}

func (h *OrderHandler) GetAll(c *gin.Context) {
	status := c.Query("status")
	orders, err := h.orderUsecase.GetAll(status)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil semua order", orders)
}

func (h *OrderHandler) GetMyOrders(c *gin.Context) {
	userIDVal, exists := c.Get("userID")
	if !exists {
		response.ErrorJSON(c, http.StatusUnauthorized, "User tidak terotentikasi")
		return
	}

	userID := userIDVal.(uint)
	orders, err := h.orderUsecase.GetByUserID(userID)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil order saya", orders)
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending processing completed cancelled"`
}

func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	order, err := h.orderUsecase.UpdateStatus(uint(id), req.Status)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Status order berhasil diupdate", order)
}
