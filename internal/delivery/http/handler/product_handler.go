package handler

import (
	"backend/internal/domain"
	"backend/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productUsecase domain.ProductUsecase
}

func NewProductHandler(productUsecase domain.ProductUsecase) *ProductHandler {
	return &ProductHandler{productUsecase: productUsecase}
}

// Categories
func (h *ProductHandler) CreateCategory(c *gin.Context) {
	var category domain.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	err := h.productUsecase.CreateCategory(&category)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusCreated, "Kategori berhasil dibuat", category)
}

func (h *ProductHandler) GetCategoryByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	category, err := h.productUsecase.GetCategoryByID(uint(id))
	if err != nil {
		response.ErrorJSON(c, http.StatusNotFound, "Kategori tidak ditemukan")
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil kategori", category)
}

func (h *ProductHandler) GetAllCategories(c *gin.Context) {
	categories, err := h.productUsecase.GetAllCategories()
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil semua kategori", categories)
}

func (h *ProductHandler) UpdateCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	var category domain.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	category.ID = uint(id)
	err = h.productUsecase.UpdateCategory(&category)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Kategori berhasil diupdate", category)
}

func (h *ProductHandler) DeleteCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	err = h.productUsecase.DeleteCategory(uint(id))
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Kategori berhasil dihapus", nil)
}

// Products
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var product domain.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	err := h.productUsecase.CreateProduct(&product)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusCreated, "Produk berhasil dibuat", product)
}

func (h *ProductHandler) GetProductByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	product, err := h.productUsecase.GetProductByID(uint(id))
	if err != nil {
		response.ErrorJSON(c, http.StatusNotFound, "Produk tidak ditemukan")
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil produk", product)
}

func (h *ProductHandler) GetAllProducts(c *gin.Context) {
	products, err := h.productUsecase.GetAllProducts()
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil semua produk", products)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	var product domain.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	product.ID = uint(id)
	err = h.productUsecase.UpdateProduct(&product)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Produk berhasil diupdate", product)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	err = h.productUsecase.DeleteProduct(uint(id))
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Produk berhasil dihapus", nil)
}
