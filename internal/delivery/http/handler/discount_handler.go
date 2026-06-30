package handler

import (
	"backend/internal/domain"
	"backend/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type DiscountHandler struct {
	discountUsecase domain.DiscountUsecase
}

func NewDiscountHandler(discountUsecase domain.DiscountUsecase) *DiscountHandler {
	return &DiscountHandler{discountUsecase: discountUsecase}
}

func (h *DiscountHandler) Create(c *gin.Context) {
	var discount domain.Discount
	if err := c.ShouldBindJSON(&discount); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	err := h.discountUsecase.Create(&discount)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusCreated, "Diskon berhasil dibuat", discount)
}

func (h *DiscountHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	discount, err := h.discountUsecase.GetByID(uint(id))
	if err != nil {
		response.ErrorJSON(c, http.StatusNotFound, "Diskon tidak ditemukan")
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil diskon", discount)
}

func (h *DiscountHandler) GetByCode(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		response.ErrorJSON(c, http.StatusBadRequest, "Parameter code diperlukan")
		return
	}

	discount, err := h.discountUsecase.GetByCode(code)
	if err != nil {
		response.ErrorJSON(c, http.StatusNotFound, "Diskon dengan kode tersebut tidak ditemukan")
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil diskon", discount)
}

func (h *DiscountHandler) GetAll(c *gin.Context) {
	discounts, err := h.discountUsecase.GetAll()
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil semua diskon", discounts)
}

func (h *DiscountHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	var discount domain.Discount
	if err := c.ShouldBindJSON(&discount); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	discount.ID = uint(id)
	err = h.discountUsecase.Update(&discount)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Diskon berhasil diupdate", discount)
}

func (h *DiscountHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	err = h.discountUsecase.Delete(uint(id))
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Diskon berhasil dihapus", nil)
}
