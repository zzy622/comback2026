package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"satchelcare-server/internal/model"
	"satchelcare-server/internal/pkg/response"
	"satchelcare-server/internal/service"
)

type MedicineHandler struct {
	svc *service.MedicineService
}

func NewMedicineHandler(svc *service.MedicineService) *MedicineHandler {
	return &MedicineHandler{svc: svc}
}

type createMedicineReq struct {
	FamilyID   string  `json:"family_id" binding:"required"`
	Name       string  `json:"name" binding:"required"`
	Dosage     string  `json:"dosage"`
	Unit       string  `json:"unit"`
	ImageURL   string  `json:"image_url"`
	TotalStock int     `json:"total_stock"`
	StockAlert int     `json:"stock_alert"`
	ExpireDate *string `json:"expire_date"` // "2025-12-31"
	Category   string  `json:"category"`
	Notes      string  `json:"notes"`
}

// Create 创建药品
func (h *MedicineHandler) Create(c *gin.Context) {
	userID := c.GetString("userID")
	var req createMedicineReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	m := &model.Medicine{
		FamilyID:   req.FamilyID,
		Name:       req.Name,
		Dosage:     req.Dosage,
		Unit:       req.Unit,
		ImageURL:   req.ImageURL,
		TotalStock: req.TotalStock,
		StockAlert: req.StockAlert,
		Category:   req.Category,
		Notes:      req.Notes,
	}

	if req.ExpireDate != nil && *req.ExpireDate != "" {
		t, err := time.Parse("2006-01-02", *req.ExpireDate)
		if err == nil {
			m.ExpireDate = &t
		}
	}

	if err := h.svc.Create(userID, m); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, m)
}

// GetByID 获取药品详情
func (h *MedicineHandler) GetByID(c *gin.Context) {
	userID := c.GetString("userID")
	medicineID := c.Param("id")

	m, err := h.svc.GetByID(userID, medicineID)
	if err != nil {
		response.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	response.OK(c, m)
}

// GetByFamily 获取家庭的所有药品
func (h *MedicineHandler) GetByFamily(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")

	medicines, err := h.svc.GetByFamilyID(userID, familyID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, medicines)
}

// Search 搜索药品
func (h *MedicineHandler) Search(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")
	keyword := c.Query("keyword")

	medicines, err := h.svc.Search(userID, familyID, keyword)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, medicines)
}

type updateMedicineReq struct {
	Name         string  `json:"name"`
	Dosage       string  `json:"dosage"`
	Unit         string  `json:"unit"`
	ImageURL     string  `json:"image_url"`
	TotalStock   int     `json:"total_stock"`
	CurrentStock int     `json:"current_stock"`
	StockAlert   int     `json:"stock_alert"`
	ExpireDate   *string `json:"expire_date"`
	Category     string  `json:"category"`
	Notes        string  `json:"notes"`
}

// Update 更新药品
func (h *MedicineHandler) Update(c *gin.Context) {
	userID := c.GetString("userID")
	medicineID := c.Param("id")

	var req updateMedicineReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	m := &model.Medicine{
		ID:           medicineID,
		Name:         req.Name,
		Dosage:       req.Dosage,
		Unit:         req.Unit,
		ImageURL:     req.ImageURL,
		TotalStock:   req.TotalStock,
		CurrentStock: req.CurrentStock,
		StockAlert:   req.StockAlert,
		Category:     req.Category,
		Notes:        req.Notes,
	}

	if req.ExpireDate != nil && *req.ExpireDate != "" {
		t, err := time.Parse("2006-01-02", *req.ExpireDate)
		if err == nil {
			m.ExpireDate = &t
		}
	}

	if err := h.svc.Update(userID, m); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, m)
}

// Delete 删除药品
func (h *MedicineHandler) Delete(c *gin.Context) {
	userID := c.GetString("userID")
	medicineID := c.Param("id")

	if err := h.svc.Delete(userID, medicineID); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

type batchDeleteReq struct {
	MedicineIDs []string `json:"medicine_ids" binding:"required"`
}

// BatchDelete 批量删除药品
func (h *MedicineHandler) BatchDelete(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")

	var req batchDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.BatchDelete(userID, familyID, req.MedicineIDs); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

type updateStockReq struct {
	Delta int `json:"delta" binding:"required"` // 正数增加，负数减少
}

// UpdateStock 更新库存
func (h *MedicineHandler) UpdateStock(c *gin.Context) {
	userID := c.GetString("userID")
	medicineID := c.Param("id")

	var req updateStockReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.UpdateStock(userID, medicineID, req.Delta); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

type batchUpdateStockReq struct {
	Updates map[string]int `json:"updates" binding:"required"` // medicine_id -> delta
}

// BatchUpdateStock 批量更新库存
func (h *MedicineHandler) BatchUpdateStock(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")

	var req batchUpdateStockReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.BatchUpdateStock(userID, familyID, req.Updates); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// GetAlerts 获取预警信息
func (h *MedicineHandler) GetAlerts(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")

	// 支持自定义过期预警天数
	expireDays := 30
	if days := c.Query("expire_days"); days != "" {
		if d, err := strconv.Atoi(days); err == nil && d > 0 {
			expireDays = d
		}
	}

	alerts, err := h.svc.GetAlerts(userID, familyID, expireDays)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, alerts)
}
