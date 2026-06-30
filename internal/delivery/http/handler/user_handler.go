package handler

import (
	"backend/internal/domain"
	"backend/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userUsecase domain.UserUsecase
}

func NewUserHandler(userUsecase domain.UserUsecase) *UserHandler {
	return &UserHandler{userUsecase: userUsecase}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userUsecase.Register(&req)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusCreated, "Registrasi berhasil", user)
}

func (h *UserHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.userUsecase.Login(&req)
	if err != nil {
		response.ErrorJSON(c, http.StatusUnauthorized, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Login berhasil", res)
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userIDVal, exists := c.Get("userID")
	if !exists {
		response.ErrorJSON(c, http.StatusUnauthorized, "User tidak terotentikasi")
		return
	}

	userID := userIDVal.(uint)
	user, err := h.userUsecase.GetProfile(userID)
	if err != nil {
		response.ErrorJSON(c, http.StatusNotFound, "Profil user tidak ditemukan")
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil data profil", user)
}

func (h *UserHandler) GetAll(c *gin.Context) {
	users, err := h.userUsecase.GetAll()
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil semua user", users)
}
