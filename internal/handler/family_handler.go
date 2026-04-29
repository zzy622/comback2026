package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"satchelcare-server/internal/pkg/response"
	"satchelcare-server/internal/service"
)

type FamilyHandler struct {
	familySvc *service.FamilyService
}

func NewFamilyHandler(familySvc *service.FamilyService) *FamilyHandler {
	return &FamilyHandler{familySvc: familySvc}
}

// ========== 家庭管理 ==========

type createFamilyReq struct {
	Name string `json:"name" binding:"required,min=1,max=32"`
}

func (h *FamilyHandler) CreateFamily(c *gin.Context) {
	userID := c.GetString("userID")
	var req createFamilyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	family, err := h.familySvc.CreateFamily(userID, req.Name)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, family)
}

func (h *FamilyHandler) GetMyFamilies(c *gin.Context) {
	userID := c.GetString("userID")
	families, err := h.familySvc.GetUserFamilies(userID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "获取家庭列表失败")
		return
	}
	response.OK(c, families)
}

type updateFamilyReq struct {
	Name string `json:"name" binding:"required,min=1,max=32"`
}

func (h *FamilyHandler) UpdateFamily(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("id")
	var req updateFamilyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.familySvc.UpdateFamilyName(userID, familyID, req.Name); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *FamilyHandler) DeleteFamily(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("id")

	if err := h.familySvc.DeleteFamily(userID, familyID); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// ========== 邀请码 ==========

type generateInviteReq struct {
	ExpireDays int `json:"expire_days"` // 有效期天数，1-7天，默认1天
}

func (h *FamilyHandler) GenerateInviteCode(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("id")

	var req generateInviteReq
	c.ShouldBindJSON(&req) // 可选参数，不校验

	invite, err := h.familySvc.GenerateInviteCode(userID, familyID, req.ExpireDays)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, gin.H{
		"code":        invite.Code,
		"expires_at":  invite.ExpiresAt,
		"expire_days": int(time.Until(invite.ExpiresAt).Hours() / 24),
	})
}

type joinReq struct {
	Code string `json:"code" binding:"required,len=8"`
}

func (h *FamilyHandler) JoinByCode(c *gin.Context) {
	userID := c.GetString("userID")
	var req joinReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请输入8位邀请码")
		return
	}

	family, err := h.familySvc.JoinByCode(userID, req.Code)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, family)
}

// ========== 成员管理 ==========

func (h *FamilyHandler) RemoveMember(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("id")
	targetUserID := c.Param("userId")

	if err := h.familySvc.RemoveMember(userID, familyID, targetUserID); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

type memberRoleReq struct {
	Role string `json:"role" binding:"required"`
}

func (h *FamilyHandler) SetMemberRole(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("id")
	targetUserID := c.Param("userId")

	var req memberRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.familySvc.SetMemberRole(userID, familyID, targetUserID, req.Role); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// ========== 成员备注 ==========

type memberRemarkReq struct {
	Remark string `json:"remark" binding:"max=32"`
}

func (h *FamilyHandler) SetMemberRemark(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("id")
	targetUserID := c.Param("userId")

	var req memberRemarkReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.familySvc.SetMemberRemark(userID, familyID, targetUserID, req.Remark); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// ========== 成员详情 ==========

func (h *FamilyHandler) GetMemberDetail(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("id")
	targetUserID := c.Param("userId")

	detail, err := h.familySvc.GetMemberDetail(userID, familyID, targetUserID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, detail)
}
