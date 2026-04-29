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

type ScheduleHandler struct {
	svc *service.ScheduleService
}

func NewScheduleHandler(svc *service.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{svc: svc}
}

type createScheduleReq struct {
	FamilyID     string  `json:"family_id" binding:"required"`
	MedicineID   string  `json:"medicine_id" binding:"required"`
	UserID       string  `json:"user_id" binding:"required"` // 服药人
	Dosage       int     `json:"dosage"`
	Times        string  `json:"times" binding:"required"` // JSON ["08:00","20:00"]
	Frequency    string  `json:"frequency"`                // DAILY/WEEKLY/INTERVAL
	WeekDays     string  `json:"week_days"`                // JSON [1,3,5]
	IntervalDays int     `json:"interval_days"`
	StartDate    *string `json:"start_date"`
	EndDate      *string `json:"end_date"`
	Notes        string  `json:"notes"`
}

// Create 创建用药计划
func (h *ScheduleHandler) Create(c *gin.Context) {
	operatorID := c.GetString("userID")
	var req createScheduleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	schedule := &model.Schedule{
		FamilyID:     req.FamilyID,
		MedicineID:   req.MedicineID,
		UserID:       req.UserID,
		Dosage:       req.Dosage,
		Times:        req.Times,
		Frequency:    req.Frequency,
		WeekDays:     req.WeekDays,
		IntervalDays: req.IntervalDays,
		Notes:        req.Notes,
		IsActive:     true,
	}

	if schedule.Dosage <= 0 {
		schedule.Dosage = 1
	}
	if schedule.Frequency == "" {
		schedule.Frequency = "DAILY"
	}

	if req.StartDate != nil && *req.StartDate != "" {
		if t, err := time.Parse("2006-01-02", *req.StartDate); err == nil {
			schedule.StartDate = t
		}
	}
	if req.EndDate != nil && *req.EndDate != "" {
		if t, err := time.Parse("2006-01-02", *req.EndDate); err == nil {
			schedule.EndDate = &t
		}
	}

	result, err := h.svc.Create(operatorID, schedule)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, result)
}

// GetByID 获取计划详情
func (h *ScheduleHandler) GetByID(c *gin.Context) {
	userID := c.GetString("userID")
	scheduleID := c.Param("id")

	schedule, err := h.svc.GetByID(userID, scheduleID)
	if err != nil {
		response.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	response.OK(c, schedule)
}

// GetByFamily 获取家庭的用药计划
func (h *ScheduleHandler) GetByFamily(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")

	schedules, err := h.svc.GetByFamilyID(userID, familyID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, schedules)
}

// GetMySchedules 获取我的用药计划
func (h *ScheduleHandler) GetMySchedules(c *gin.Context) {
	userID := c.GetString("userID")
	schedules, err := h.svc.GetByUserID(userID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, schedules)
}

type updateScheduleReq struct {
	Dosage       int     `json:"dosage"`
	Times        string  `json:"times"`
	Frequency    string  `json:"frequency"`
	WeekDays     string  `json:"week_days"`
	IntervalDays int     `json:"interval_days"`
	EndDate      *string `json:"end_date"`
	Notes        string  `json:"notes"`
	IsActive     bool    `json:"is_active"`
}

// Update 更新用药计划
func (h *ScheduleHandler) Update(c *gin.Context) {
	userID := c.GetString("userID")
	scheduleID := c.Param("id")

	var req updateScheduleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	schedule := &model.Schedule{
		ID:           scheduleID,
		Dosage:       req.Dosage,
		Times:        req.Times,
		Frequency:    req.Frequency,
		WeekDays:     req.WeekDays,
		IntervalDays: req.IntervalDays,
		Notes:        req.Notes,
		IsActive:     req.IsActive,
	}

	if req.EndDate != nil && *req.EndDate != "" {
		if t, err := time.Parse("2006-01-02", *req.EndDate); err == nil {
			schedule.EndDate = &t
		}
	}

	if err := h.svc.Update(userID, schedule); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, schedule)
}

// Delete 删除用药计划
func (h *ScheduleHandler) Delete(c *gin.Context) {
	userID := c.GetString("userID")
	scheduleID := c.Param("id")

	if err := h.svc.Delete(userID, scheduleID); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// SetActive 启用/停用计划
func (h *ScheduleHandler) SetActive(c *gin.Context) {
	userID := c.GetString("userID")
	scheduleID := c.Param("id")

	var req struct {
		Active bool `json:"active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.SetActive(userID, scheduleID, req.Active); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// ========== 服药记录 ==========

// GetTodayLogs 获取今日服药记录
func (h *ScheduleHandler) GetTodayLogs(c *gin.Context) {
	userID := c.GetString("userID")
	logs, err := h.svc.GetTodayLogs(userID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, logs)
}

// GetFamilyTodayLogs 获取家庭今日服药记录
func (h *ScheduleHandler) GetFamilyTodayLogs(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")

	logs, err := h.svc.GetFamilyTodayLogs(userID, familyID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, logs)
}

// GetFamilyLogsByDate 获取家庭指定日期的服药记录
func (h *ScheduleHandler) GetFamilyLogsByDate(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")
	dateStr := c.Query("date")

	date := time.Now()
	if dateStr != "" {
		if t, err := time.Parse("2006-01-02", dateStr); err == nil {
			date = t
		}
	}

	logs, err := h.svc.GetFamilyLogsByDate(userID, familyID, date)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, logs)
}

// GetFamilyLogsDateRange 获取家庭日期范围内的服药记录
func (h *ScheduleHandler) GetFamilyLogsDateRange(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")
	startStr := c.Query("start")
	endStr := c.Query("end")

	end := time.Now()
	start := end.AddDate(0, 0, -7) // 默认7天

	if startStr != "" {
		if t, err := time.Parse("2006-01-02", startStr); err == nil {
			start = t
		}
	}
	if endStr != "" {
		if t, err := time.Parse("2006-01-02", endStr); err == nil {
			end = t.Add(24 * time.Hour) // 包含结束日期
		}
	}

	logs, err := h.svc.GetFamilyLogsDateRange(userID, familyID, start, end)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, logs)
}

// GetFamilyMemberStats 获取家庭成员用药统计
func (h *ScheduleHandler) GetFamilyMemberStats(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")
	daysStr := c.DefaultQuery("days", "7")
	days, _ := strconv.Atoi(daysStr)
	if days <= 0 {
		days = 7
	}

	stats, err := h.svc.GetFamilyMemberStats(userID, familyID, days)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, stats)
}

// TakeMedication 服药打卡
func (h *ScheduleHandler) TakeMedication(c *gin.Context) {
	userID := c.GetString("userID")
	logID := c.Param("logId")

	if err := h.svc.TakeMedication(userID, logID); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// SkipMedication 跳过服药
func (h *ScheduleHandler) SkipMedication(c *gin.Context) {
	userID := c.GetString("userID")
	logID := c.Param("logId")

	var req struct {
		Reason string `json:"reason"`
	}
	c.ShouldBindJSON(&req)

	if err := h.svc.SkipMedication(userID, logID, req.Reason); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// GetStats 获取服药统计
func (h *ScheduleHandler) GetStats(c *gin.Context) {
	userID := c.GetString("userID")
	daysStr := c.DefaultQuery("days", "7")
	days, _ := strconv.Atoi(daysStr)
	if days <= 0 {
		days = 7
	}

	stats, err := h.svc.GetUserStats(userID, days)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, stats)
}

// UpdateMissedLogs 更新漏服状态（定时任务或手动触发）
func (h *ScheduleHandler) UpdateMissedLogs(c *gin.Context) {
	count, err := h.svc.UpdateMissedLogs()
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, map[string]int64{"updated": count})
}
