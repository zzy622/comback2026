package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"satchelcare-server/internal/pkg/response"
	"satchelcare-server/internal/service"
)

type SmartBoxHandler struct {
	svc *service.SmartBoxService
}

func NewSmartBoxHandler(svc *service.SmartBoxService) *SmartBoxHandler {
	return &SmartBoxHandler{svc: svc}
}

// ========== 智能药盒 ==========

type bindBoxReq struct {
	DeviceID   string `json:"device_id" binding:"required"`
	DeviceName string `json:"device_name"`
	Model      string `json:"model"`
	Slots      int    `json:"slots"`
}

// BindBox 绑定智能药盒
func (h *SmartBoxHandler) BindBox(c *gin.Context) {
	userID := c.GetString("userID")
	var req bindBoxReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if req.Slots <= 0 {
		req.Slots = 7
	}

	box, err := h.svc.BindBox(userID, req.DeviceID, req.DeviceName, req.Model, req.Slots)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, box)
}

// GetMyBoxes 获取我的药盒
func (h *SmartBoxHandler) GetMyBoxes(c *gin.Context) {
	userID := c.GetString("userID")
	boxes, err := h.svc.GetMyBoxes(userID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, boxes)
}

// GetFamilyBoxes 获取家庭药盒
func (h *SmartBoxHandler) GetFamilyBoxes(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")

	boxes, err := h.svc.GetFamilyBoxes(userID, familyID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, boxes)
}

// GetBoxDetail 获取药盒详情
func (h *SmartBoxHandler) GetBoxDetail(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	detail, err := h.svc.GetBoxDetail(userID, boxID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, detail)
}

// UnbindBox 解绑药盒
func (h *SmartBoxHandler) UnbindBox(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	if err := h.svc.UnbindBox(userID, boxID); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// ========== 药格配置 ==========

type configureSlotReq struct {
	SlotIndex      int    `json:"slot_index" binding:"required"`
	MedicineID     string `json:"medicine_id"`
	ScheduleID     string `json:"schedule_id"`
	Capacity       int    `json:"capacity"`        // 最大容量
	DosePerTime    int    `json:"dose_per_time"`   // 单次出药量
	AlertThreshold int    `json:"alert_threshold"` // 预警阈值
}

// ConfigureSlot 配置药格（设置药品和参数，不装药）
func (h *SmartBoxHandler) ConfigureSlot(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	var req configureSlotReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.ConfigureSlot(userID, boxID, req.SlotIndex, req.MedicineID, req.ScheduleID, req.Capacity, req.DosePerTime, req.AlertThreshold); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

type refillSlotReq struct {
	SlotIndex int `json:"slot_index" binding:"required"`
	Quantity  int `json:"quantity" binding:"required,min=1"` // 装入数量
}

// RefillSlot 装药（从库存扣除，放入药格）
func (h *SmartBoxHandler) RefillSlot(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	var req refillSlotReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误：请输入装药数量")
		return
	}

	if err := h.svc.RefillSlot(userID, boxID, req.SlotIndex, req.Quantity); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

type removeSlotReq struct {
	SlotIndex    int  `json:"slot_index" binding:"required"`
	Quantity     int  `json:"quantity"`      // 取出数量，0表示全部
	ReturnStock  bool `json:"return_stock"`  // 是否退回库存
}

// RemoveFromSlot 从药格取出药品
func (h *SmartBoxHandler) RemoveFromSlot(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	var req removeSlotReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.RemoveFromSlot(userID, boxID, req.SlotIndex, req.Quantity, req.ReturnStock); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// ClearSlot 清空药格配置
func (h *SmartBoxHandler) ClearSlot(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")
	slotIndexStr := c.Param("slotIndex")
	slotIndex, _ := strconv.Atoi(slotIndexStr)

	returnStock := c.DefaultQuery("return_stock", "false") == "true"

	if err := h.svc.ClearSlot(userID, boxID, slotIndex, returnStock); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// GetSlots 获取药格配置
func (h *SmartBoxHandler) GetSlots(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	slots, err := h.svc.GetSlots(userID, boxID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, slots)
}

// ========== 药盒事件（模拟传感器） ==========

type recordEventReq struct {
	DeviceID  string `json:"device_id" binding:"required"`
	SlotIndex int    `json:"slot_index" binding:"required"`
	Quantity  int    `json:"quantity"`
}

// RecordTakeEvent 记录取药事件
func (h *SmartBoxHandler) RecordTakeEvent(c *gin.Context) {
	var req recordEventReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if req.Quantity <= 0 {
		req.Quantity = 1
	}

	event, err := h.svc.RecordTakeEvent(req.DeviceID, req.SlotIndex, req.Quantity)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, event)
}

type updateStatusReq struct {
	DeviceID     string `json:"device_id" binding:"required"`
	IsOnline     bool   `json:"is_online"`
	BatteryLevel int    `json:"battery_level"`
}

// UpdateBoxStatus 更新药盒状态
func (h *SmartBoxHandler) UpdateBoxStatus(c *gin.Context) {
	var req updateStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.UpdateBoxStatus(req.DeviceID, req.IsOnline, req.BatteryLevel); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// GetBoxEvents 获取药盒事件
func (h *SmartBoxHandler) GetBoxEvents(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")
	daysStr := c.DefaultQuery("days", "7")
	days, _ := strconv.Atoi(daysStr)
	if days <= 0 {
		days = 7
	}

	events, err := h.svc.GetBoxEvents(userID, boxID, days)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, events)
}

// ========== 依从性报告 ==========

// GetComplianceReport 获取个人依从性报告
func (h *SmartBoxHandler) GetComplianceReport(c *gin.Context) {
	userID := c.GetString("userID")
	daysStr := c.DefaultQuery("days", "7")
	days, _ := strconv.Atoi(daysStr)
	if days <= 0 {
		days = 7
	}

	report, err := h.svc.GetComplianceReport(userID, days)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, report)
}

// GetFamilyComplianceReport 获取家庭依从性报告
func (h *SmartBoxHandler) GetFamilyComplianceReport(c *gin.Context) {
	userID := c.GetString("userID")
	familyID := c.Param("familyId")
	daysStr := c.DefaultQuery("days", "7")
	days, _ := strconv.Atoi(daysStr)
	if days <= 0 {
		days = 7
	}

	report, err := h.svc.GetFamilyComplianceReport(userID, familyID, days)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, report)
}

// GenerateReport 生成并保存依从性报告
func (h *SmartBoxHandler) GenerateReport(c *gin.Context) {
	userID := c.GetString("userID")
	daysStr := c.DefaultQuery("days", "7")
	days, _ := strconv.Atoi(daysStr)
	if days <= 0 {
		days = 7
	}

	report, err := h.svc.GenerateComplianceReport(userID, days)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, report)
}


// ========== 智能提醒增强 ==========

// TriggerReminder 触发药盒提醒（LED/蜂鸣）
func (h *SmartBoxHandler) TriggerReminder(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	var req struct {
		SlotIndex   int    `json:"slot_index"`
		ReminderType string `json:"reminder_type"` // LED, BUZZER, BOTH
		Duration    int    `json:"duration"`       // 持续秒数
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if req.ReminderType == "" {
		req.ReminderType = "BOTH"
	}
	if req.Duration <= 0 {
		req.Duration = 30
	}

	result, err := h.svc.TriggerReminder(userID, boxID, req.SlotIndex, req.ReminderType, req.Duration)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, result)
}

// GetAlerts 获取药盒预警列表
func (h *SmartBoxHandler) GetAlerts(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")
	unreadOnly := c.DefaultQuery("unread_only", "false") == "true"

	alerts, err := h.svc.GetAlerts(userID, boxID, unreadOnly)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, alerts)
}

// MarkAlertRead 标记预警已读
func (h *SmartBoxHandler) MarkAlertRead(c *gin.Context) {
	userID := c.GetString("userID")
	alertID := c.Param("alertId")

	if err := h.svc.MarkAlertRead(userID, alertID); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// NotifyFamily 通知家人（连续漏服等紧急情况）
func (h *SmartBoxHandler) NotifyFamily(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	var req struct {
		AlertType string `json:"alert_type" binding:"required"`
		Message   string `json:"message"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	result, err := h.svc.NotifyFamily(userID, boxID, req.AlertType, req.Message)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, result)
}

// ========== 多用户/家庭协作 ==========

// AssignSlotToUser 分配药格给用户
func (h *SmartBoxHandler) AssignSlotToUser(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	var req struct {
		SlotIndex      int    `json:"slot_index" binding:"required"`
		AssignedUserID string `json:"assigned_user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.AssignSlotToUser(userID, boxID, req.SlotIndex, req.AssignedUserID); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// GetFamilyMemberStatus 获取家庭成员服药状态
func (h *SmartBoxHandler) GetFamilyMemberStatus(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	status, err := h.svc.GetFamilyMemberStatus(userID, boxID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, status)
}

// ========== 硬件联动增强 ==========

// UpdateSensorData 更新传感器数据（模拟硬件上报）
func (h *SmartBoxHandler) UpdateSensorData(c *gin.Context) {
	var req struct {
		DeviceID    string  `json:"device_id" binding:"required"`
		Temperature float64 `json:"temperature"`
		Humidity    float64 `json:"humidity"`
		IsLidOpen   bool    `json:"is_lid_open"`
		SlotWeights []struct {
			SlotIndex int     `json:"slot_index"`
			Weight    float64 `json:"weight"`
		} `json:"slot_weights"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	result, err := h.svc.UpdateSensorData(req.DeviceID, req.Temperature, req.Humidity, req.IsLidOpen, req.SlotWeights)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, result)
}

// UpdateLocation 更新药盒位置
func (h *SmartBoxHandler) UpdateLocation(c *gin.Context) {
	var req struct {
		DeviceID     string  `json:"device_id" binding:"required"`
		Latitude     float64 `json:"latitude" binding:"required"`
		Longitude    float64 `json:"longitude" binding:"required"`
		LocationName string  `json:"location_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.UpdateLocation(req.DeviceID, req.Latitude, req.Longitude, req.LocationName); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// RecordLidEvent 记录开盖/关盖事件
func (h *SmartBoxHandler) RecordLidEvent(c *gin.Context) {
	var req struct {
		DeviceID string `json:"device_id" binding:"required"`
		IsOpen   bool   `json:"is_open"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	event, err := h.svc.RecordLidEvent(req.DeviceID, req.IsOpen)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, event)
}

// ========== 用药安全 ==========

// SetChildLock 设置儿童锁
func (h *SmartBoxHandler) SetChildLock(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	var req struct {
		Enabled bool   `json:"enabled"`
		Pin     string `json:"pin"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.SetChildLock(userID, boxID, req.Enabled, req.Pin); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// VerifyChildLock 验证儿童锁密码
func (h *SmartBoxHandler) VerifyChildLock(c *gin.Context) {
	boxID := c.Param("id")

	var req struct {
		Pin string `json:"pin" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	valid, err := h.svc.VerifyChildLock(boxID, req.Pin)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, map[string]bool{"valid": valid})
}

// CheckDuplicateTake 检查重复取药
func (h *SmartBoxHandler) CheckDuplicateTake(c *gin.Context) {
	boxID := c.Param("id")
	slotIndexStr := c.Query("slot_index")
	slotIndex, _ := strconv.Atoi(slotIndexStr)

	result, err := h.svc.CheckDuplicateTake(boxID, slotIndex)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, result)
}

// GetExpireWarnings 获取过期预警
func (h *SmartBoxHandler) GetExpireWarnings(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")
	daysStr := c.DefaultQuery("days", "30")
	days, _ := strconv.Atoi(daysStr)

	warnings, err := h.svc.GetExpireWarnings(userID, boxID, days)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, warnings)
}

// UpdateBoxSettings 更新药盒设置
func (h *SmartBoxHandler) UpdateBoxSettings(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	var req struct {
		DeviceName    string `json:"device_name"`
		LedEnabled    *bool  `json:"led_enabled"`
		BuzzerEnabled *bool  `json:"buzzer_enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.UpdateBoxSettings(userID, boxID, req.DeviceName, req.LedEnabled, req.BuzzerEnabled); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

// UpdateSlotSchedule 更新药格调度设置
func (h *SmartBoxHandler) UpdateSlotSchedule(c *gin.Context) {
	userID := c.GetString("userID")
	boxID := c.Param("id")

	var req struct {
		SlotIndex       int      `json:"slot_index" binding:"required"`
		ScheduleEnabled bool     `json:"schedule_enabled"`
		StartDate       string   `json:"start_date"`       // 格式: 2006-01-02
		EndDate         string   `json:"end_date"`         // 格式: 2006-01-02
		ReminderTimes   []string `json:"reminder_times"`   // ["08:00", "12:00", "18:00"]
		DispenseTimes   []string `json:"dispense_times"`   // ["08:00", "12:00", "18:00"]
		ReminderType    string   `json:"reminder_type"`    // LED/BUZZER/BOTH
		AutoDispense    bool     `json:"auto_dispense"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	if err := h.svc.UpdateSlotSchedule(userID, boxID, req.SlotIndex, req.ScheduleEnabled, req.StartDate, req.EndDate, req.ReminderTimes, req.DispenseTimes, req.ReminderType, req.AutoDispense); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}
