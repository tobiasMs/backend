package handler

import (
	"backend/internal/domain"
	"backend/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MemberHandler struct {
	memberUsecase domain.MemberUsecase
}

func NewMemberHandler(memberUsecase domain.MemberUsecase) *MemberHandler {
	return &MemberHandler{memberUsecase: memberUsecase}
}

func (h *MemberHandler) Create(c *gin.Context) {
	var member domain.Member
	if err := c.ShouldBindJSON(&member); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	err := h.memberUsecase.Create(&member)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusCreated, "Member berhasil ditambahkan", member)
}

func (h *MemberHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	member, err := h.memberUsecase.GetByID(uint(id))
	if err != nil {
		response.ErrorJSON(c, http.StatusNotFound, "Member tidak ditemukan")
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil member", member)
}

func (h *MemberHandler) GetByPhone(c *gin.Context) {
	phone := c.Query("phone")
	if phone == "" {
		response.ErrorJSON(c, http.StatusBadRequest, "Parameter phone diperlukan")
		return
	}

	member, err := h.memberUsecase.GetByPhone(phone)
	if err != nil {
		response.ErrorJSON(c, http.StatusNotFound, "Member dengan nomor telepon tersebut tidak ditemukan")
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil member", member)
}

func (h *MemberHandler) GetAll(c *gin.Context) {
	members, err := h.memberUsecase.GetAll()
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Sukses mengambil semua member", members)
}

func (h *MemberHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	var member domain.Member
	if err := c.ShouldBindJSON(&member); err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, err.Error())
		return
	}

	member.ID = uint(id)
	err = h.memberUsecase.Update(&member)
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Member berhasil diupdate", member)
}

func (h *MemberHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorJSON(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	err = h.memberUsecase.Delete(uint(id))
	if err != nil {
		response.ErrorJSON(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessJSON(c, http.StatusOK, "Member berhasil dihapus", nil)
}
