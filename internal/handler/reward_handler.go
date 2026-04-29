package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"satchelcare-server/internal/model"
	"satchelcare-server/internal/pkg/response"
	"satchelcare-server/internal/service"
)

type RewardHandler struct {
	rewardSvc *service.RewardService
}

func NewRewardHandler(rewardSvc *service.RewardService) *RewardHandler {
	return &RewardHandler{rewardSvc: rewardSvc}
}

// ========== 奖励管理 ==========

type createRewardReq struct {
	FamilyID    string `json:"family_id" binding:"required"`
	Name        string `json:"name" binding:"required,min=1,max=64"`
	Description string `json:"description"`
	Points      int    `json:"points" binding:"required,min=1,max=10000"`
	Icon        string `json:"icon"`
}

func (h *RewardHandler) CreateReward(c *gin.Context) {
	userID := c.GetString("userID")
	var req createRewardReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	reward := &model.Reward{
		FamilyID:    req.FamilyID,
		Name:        req.Name,
		Description: req.Description,
		Points:      req.Points,
		Icon:        req.Icon,
	}

	result, err := h.rewardSvc.CreateReward(userID, reward)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *RewardHandler) GetFamilyRewards(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")
	activeOnly := c.Query("active") == "true"

	rewards, err := h.rewardSvc.GetFamilyRewards(userID, familyID, activeOnly)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, rewards)
}

type updateRewardReq struct {
	Name        string `json:"name" binding:"required,min=1,max=64"`
	Description string `json:"description"`
	Points      int    `json:"points" binding:"required,min=1,max=10000"`
	Icon        string `json:"icon"`
	IsActive    bool   `json:"is_active"`
}

func (h *RewardHandler) UpdateReward(c *gin.Context) {
	userID := c.GetString("userID")
	rewardID := c.Param("id")
	var req updateRewardReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	reward := &model.Reward{
		ID:          rewardID,
		Name:        req.Name,
		Description: req.Description,
		Points:      req.Points,
		Icon:        req.Icon,
		IsActive:    req.IsActive,
	}

	if err := h.rewardSvc.UpdateReward(userID, reward); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *RewardHandler) DeleteReward(c *gin.Context) {
	userID := c.GetString("userID")
	rewardID := c.Param("id")

	if err := h.rewardSvc.DeleteReward(userID, rewardID); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// GetValidIcons 获取有效图标列表
func (h *RewardHandler) GetValidIcons(c *gin.Context) {
	icons := h.rewardSvc.GetValidIcons()
	response.OK(c, icons)
}

// ========== 积分 ==========

func (h *RewardHandler) GetMyPoints(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Query("family_id")
	if familyID == "" {
		response.Fail(c, http.StatusBadRequest, "缺少 family_id")
		return
	}

	points, err := h.rewardSvc.GetUserPoints(userID, familyID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, points)
}

func (h *RewardHandler) GetFamilyRanking(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")

	ranking, err := h.rewardSvc.GetFamilyPointsRanking(userID, familyID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, ranking)
}

// GetPointsHistory 获取积分历史
func (h *RewardHandler) GetPointsHistory(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Query("family_id")
	if familyID == "" {
		response.Fail(c, http.StatusBadRequest, "缺少 family_id")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	history, total, err := h.rewardSvc.GetPointsHistory(userID, familyID, page, pageSize)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, gin.H{
		"list":      history,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// ========== 兑换 ==========

type redeemReq struct {
	RewardID string `json:"reward_id" binding:"required"`
}

func (h *RewardHandler) RedeemReward(c *gin.Context) {
	userID := c.GetString("userID")
	var req redeemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	redemption, err := h.rewardSvc.RedeemReward(userID, req.RewardID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, redemption)
}

func (h *RewardHandler) GetMyRedemptions(c *gin.Context) {
	userID := c.GetString("userID")
	pageStr := c.Query("page")
	pageSizeStr := c.Query("page_size")

	// 支持分页
	if pageStr != "" || pageSizeStr != "" {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
		redemptions, total, err := h.rewardSvc.GetUserRedemptionsPaged(userID, page, pageSize)
		if err != nil {
			response.Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		response.OK(c, gin.H{
			"list":      redemptions,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		})
		return
	}

	redemptions, err := h.rewardSvc.GetUserRedemptions(userID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, redemptions)
}

func (h *RewardHandler) GetFamilyRedemptions(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")
	pageStr := c.Query("page")
	pageSizeStr := c.Query("page_size")

	// 支持分页
	if pageStr != "" || pageSizeStr != "" {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
		redemptions, total, err := h.rewardSvc.GetFamilyRedemptionsPaged(userID, familyID, page, pageSize)
		if err != nil {
			response.Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		response.OK(c, gin.H{
			"list":      redemptions,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		})
		return
	}

	redemptions, err := h.rewardSvc.GetFamilyRedemptions(userID, familyID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, redemptions)
}

func (h *RewardHandler) GetPendingRedemptions(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")

	redemptions, err := h.rewardSvc.GetPendingRedemptions(userID, familyID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, redemptions)
}

type approveReq struct {
	Action string `json:"action" binding:"required"` // approve / reject / use
	Reason string `json:"reason"`
}

func (h *RewardHandler) HandleRedemption(c *gin.Context) {
	userID := c.GetString("userID")
	redemptionID := c.Param("id")
	var req approveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	var err error
	switch req.Action {
	case "approve":
		err = h.rewardSvc.ApproveRedemption(userID, redemptionID)
	case "reject":
		err = h.rewardSvc.RejectRedemption(userID, redemptionID, req.Reason)
	case "use":
		err = h.rewardSvc.MarkRedemptionUsed(userID, redemptionID)
	default:
		response.Fail(c, http.StatusBadRequest, "无效的操作")
		return
	}

	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// GetUserAchievements 获取用户成就
func (h *RewardHandler) GetUserAchievements(c *gin.Context) {
	userID := c.GetString("userID")

	achievements, err := h.rewardSvc.GetUserAchievements(userID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, achievements)
}

// GetUserGameStats 获取用户游戏化统计
func (h *RewardHandler) GetUserGameStats(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")

	stats, err := h.rewardSvc.GetUserGameStats(userID, familyID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, stats)
}
