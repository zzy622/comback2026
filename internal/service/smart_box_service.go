package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"satchelcare-server/internal/model"
	"satchelcare-server/internal/repository"
)

type SmartBoxService struct {
	boxRepo      *repository.SmartBoxRepo
	familyRepo   *repository.FamilyRepo
	scheduleRepo *repository.ScheduleRepo
}

func NewSmartBoxService(boxRepo *repository.SmartBoxRepo, familyRepo *repository.FamilyRepo, scheduleRepo *repository.ScheduleRepo) *SmartBoxService {
	return &SmartBoxService{
		boxRepo:      boxRepo,
		familyRepo:   familyRepo,
		scheduleRepo: scheduleRepo,
	}
}

// ========== 智能药盒管理 ==========

// BindBox 绑定智能药盒
func (s *SmartBoxService) BindBox(userID string, deviceID, deviceName, boxModel string, slots int) (*model.SmartBox, error) {
	// 检查设备是否已绑定
	existing, _ := s.boxRepo.GetBoxByDeviceID(deviceID)
	if existing != nil && existing.ID != "" {
		return nil, errors.New("该设备已被绑定")
	}

	// 获取用户的家庭
	families, err := s.familyRepo.GetByUserID(userID)
	if err != nil || len(families) == 0 {
		return nil, errors.New("请先创建或加入家庭")
	}

	box := &model.SmartBox{
		FamilyID:     families[0].ID,
		UserID:       userID,
		DeviceID:     deviceID,
		DeviceName:   deviceName,
		Model:        boxModel,
		Slots:        slots,
		BatteryLevel: 100,
		IsOnline:     true,
	}

	if err := s.boxRepo.CreateBox(box); err != nil {
		return nil, err
	}

	// 初始化药格
	for i := 1; i <= slots; i++ {
		slot := &model.BoxSlot{
			BoxID:     box.ID,
			SlotIndex: i,
			Capacity:  14,
		}
		s.boxRepo.CreateSlot(slot)
	}

	return box, nil
}

// GetMyBoxes 获取我的药盒
func (s *SmartBoxService) GetMyBoxes(userID string) ([]model.SmartBox, error) {
	return s.boxRepo.GetBoxesByUser(userID)
}

// GetFamilyBoxes 获取家庭药盒
func (s *SmartBoxService) GetFamilyBoxes(userID, familyID string) ([]model.SmartBox, error) {
	// 验证权限
	if !s.familyRepo.IsMember(familyID, userID) {
		return nil, errors.New("无权访问该家庭")
	}
	return s.boxRepo.GetBoxesByFamily(familyID)
}

// GetBoxDetail 获取药盒详情（含格子配置）
func (s *SmartBoxService) GetBoxDetail(userID, boxID string) (map[string]interface{}, error) {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}

	// 验证权限
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return nil, errors.New("无权访问该药盒")
	}

	slots, _ := s.boxRepo.GetSlotsByBox(boxID)
	events, _ := s.boxRepo.GetRecentEvents(boxID, 20)
	
	// 计算预警信息
	alerts := s.calcSlotAlerts(slots)

	return map[string]interface{}{
		"box":    box,
		"slots":  slots,
		"events": events,
		"alerts": alerts,
	}, nil
}

// calcSlotAlerts 计算药格预警
func (s *SmartBoxService) calcSlotAlerts(slots []model.BoxSlot) []map[string]interface{} {
	alerts := []map[string]interface{}{}
	
	for _, slot := range slots {
		if slot.MedicineID != nil && *slot.MedicineID != "" {
			// 检查库存是否低于预警阈值
			if slot.Quantity <= slot.AlertThreshold {
				medicineName := ""
				if slot.Medicine != nil {
					medicineName = slot.Medicine.Name
				}
				alerts = append(alerts, map[string]interface{}{
					"slot_index":    slot.SlotIndex,
					"medicine_name": medicineName,
					"quantity":      slot.Quantity,
					"threshold":     slot.AlertThreshold,
					"type":          "LOW_STOCK",
					"message":       fmt.Sprintf("药格%d「%s」库存不足，仅剩%d份", slot.SlotIndex, medicineName, slot.Quantity),
				})
			}
			
			// 检查是否为空
			if slot.Quantity == 0 {
				medicineName := ""
				if slot.Medicine != nil {
					medicineName = slot.Medicine.Name
				}
				alerts = append(alerts, map[string]interface{}{
					"slot_index":    slot.SlotIndex,
					"medicine_name": medicineName,
					"type":          "EMPTY",
					"message":       fmt.Sprintf("药格%d「%s」已空，请及时补充", slot.SlotIndex, medicineName),
				})
			}
		}
	}
	
	return alerts
}

// UpdateBoxStatus 更新药盒状态（模拟蓝牙同步）
func (s *SmartBoxService) UpdateBoxStatus(deviceID string, isOnline bool, batteryLevel int) error {
	box, err := s.boxRepo.GetBoxByDeviceID(deviceID)
	if err != nil {
		return errors.New("药盒不存在")
	}
	return s.boxRepo.UpdateBoxStatus(box.ID, isOnline, batteryLevel)
}

// UnbindBox 解绑药盒
func (s *SmartBoxService) UnbindBox(userID, boxID string) error {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return errors.New("药盒不存在")
	}
	if box.UserID != userID {
		return errors.New("只能解绑自己的药盒")
	}
	return s.boxRepo.DeleteBox(boxID)
}

// ========== 药格配置 ==========

// ConfigureSlot 配置药格（设置药品和参数，不装药）
func (s *SmartBoxService) ConfigureSlot(userID, boxID string, slotIndex int, medicineID, scheduleID string, capacity, dosePerTime, alertThreshold int) error {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return errors.New("无权配置该药盒")
	}
	if slotIndex < 1 || slotIndex > box.Slots {
		return errors.New("无效的格子编号")
	}
	return s.boxRepo.ConfigureSlot(boxID, slotIndex, medicineID, scheduleID, capacity, dosePerTime, alertThreshold)
}

// RefillSlot 装药（从库存扣除，放入药格）
func (s *SmartBoxService) RefillSlot(userID, boxID string, slotIndex, quantity int) error {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return errors.New("无权操作该药盒")
	}

	// 获取药格
	slot, err := s.boxRepo.GetSlotByIndex(boxID, slotIndex)
	if err != nil {
		return errors.New("药格不存在")
	}
	if slot.MedicineID == nil || *slot.MedicineID == "" {
		return errors.New("请先配置药格的药品")
	}

	// 检查容量
	if slot.Quantity+quantity > slot.Capacity {
		return fmt.Errorf("超出药格容量，最多还能装入 %d 份", slot.Capacity-slot.Quantity)
	}

	// 从药品库存扣除
	if err := s.boxRepo.DeductMedicineStock(*slot.MedicineID, quantity); err != nil {
		return fmt.Errorf("库存不足：%v", err)
	}

	// 更新药格数量
	slot.Quantity += quantity
	if err := s.boxRepo.UpdateSlot(slot); err != nil {
		// 回滚库存
		s.boxRepo.AddMedicineStock(*slot.MedicineID, quantity)
		return errors.New("更新药格失败")
	}

	// 记录装药事件
	s.boxRepo.CreateEvent(&model.BoxEvent{
		BoxID:      boxID,
		SlotIndex:  slotIndex,
		EventType:  "REFILL",
		MedicineID: slot.MedicineID,
		Quantity:   quantity,
		Timestamp:  time.Now(),
	})

	return nil
}

// RemoveFromSlot 从药格取出药品
func (s *SmartBoxService) RemoveFromSlot(userID, boxID string, slotIndex, quantity int, returnStock bool) error {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return errors.New("无权操作该药盒")
	}

	slot, err := s.boxRepo.GetSlotByIndex(boxID, slotIndex)
	if err != nil {
		return errors.New("药格不存在")
	}

	// 如果数量为0，表示取出全部
	if quantity <= 0 {
		quantity = slot.Quantity
	}

	if quantity > slot.Quantity {
		return fmt.Errorf("药格中只有 %d 份", slot.Quantity)
	}

	// 更新药格数量
	slot.Quantity -= quantity
	if err := s.boxRepo.UpdateSlot(slot); err != nil {
		return errors.New("更新药格失败")
	}

	// 如果需要退回库存
	if returnStock && slot.MedicineID != nil && *slot.MedicineID != "" {
		s.boxRepo.AddMedicineStock(*slot.MedicineID, quantity)
	}

	return nil
}

// ClearSlot 清空药格配置
func (s *SmartBoxService) ClearSlot(userID, boxID string, slotIndex int, returnStock bool) error {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return errors.New("无权操作该药盒")
	}

	slot, err := s.boxRepo.GetSlotByIndex(boxID, slotIndex)
	if err != nil {
		return errors.New("药格不存在")
	}

	// 如果有剩余药品且需要退回库存
	if returnStock && slot.Quantity > 0 && slot.MedicineID != nil && *slot.MedicineID != "" {
		s.boxRepo.AddMedicineStock(*slot.MedicineID, slot.Quantity)
	}

	// 清空药格
	return s.boxRepo.ClearSlot(boxID, slotIndex)
}

// GetSlots 获取药格配置
func (s *SmartBoxService) GetSlots(userID, boxID string) ([]model.BoxSlot, error) {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return nil, errors.New("无权访问该药盒")
	}
	return s.boxRepo.GetSlotsByBox(boxID)
}

// ========== 药盒事件 ==========

// RecordTakeEvent 记录取药事件（模拟传感器触发）
func (s *SmartBoxService) RecordTakeEvent(deviceID string, slotIndex, quantity int) (*model.BoxEvent, error) {
	box, err := s.boxRepo.GetBoxByDeviceID(deviceID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}

	slot, err := s.boxRepo.GetSlotByIndex(box.ID, slotIndex)
	if err != nil {
		return nil, errors.New("药格不存在")
	}

	// 如果没有指定数量，使用单次出药量
	if quantity <= 0 {
		quantity = slot.DosePerTime
	}

	event := &model.BoxEvent{
		BoxID:     box.ID,
		SlotIndex: slotIndex,
		EventType: "TAKE",
		Quantity:  quantity,
		Timestamp: time.Now(),
	}

	if slot.MedicineID != nil && *slot.MedicineID != "" {
		event.MedicineID = slot.MedicineID

		// 检查药格数量是否足够
		if slot.Quantity < quantity {
			return nil, fmt.Errorf("药格中只剩 %d 份，不足 %d 份", slot.Quantity, quantity)
		}

		// 尝试自动关联服药打卡
		logID, linked := s.tryAutoCheckIn(box.UserID, *slot.MedicineID)
		if linked {
			event.AutoLinked = true
			event.LogID = &logID
		}

		// 更新格子数量
		slot.Quantity -= quantity
		s.boxRepo.UpdateSlot(slot)
	}

	if err := s.boxRepo.CreateEvent(event); err != nil {
		return nil, err
	}

	return event, nil
}

// tryAutoCheckIn 尝试自动打卡
func (s *SmartBoxService) tryAutoCheckIn(userID, medicineID string) (string, bool) {
	// 查找今日该药品的待服用记录
	logs, err := s.scheduleRepo.GetTodayLogsByUser(userID)
	if err != nil {
		return "", false
	}

	now := time.Now()
	for _, log := range logs {
		if log.MedicineID == medicineID && log.Status == "PENDING" {
			// 检查是否在计划时间前后 30 分钟内
			diff := now.Sub(log.ScheduledAt).Minutes()
			if diff >= -30 && diff <= 60 {
				// 自动打卡
				s.scheduleRepo.TakeMedication(log.ID, userID)
				return log.ID, true
			}
		}
	}

	return "", false
}

// GetBoxEvents 获取药盒事件
func (s *SmartBoxService) GetBoxEvents(userID, boxID string, days int) ([]model.BoxEvent, error) {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return nil, errors.New("无权访问该药盒")
	}

	end := time.Now()
	start := end.AddDate(0, 0, -days)
	return s.boxRepo.GetEventsByBox(boxID, start, end)
}

// ========== 依从性报告 ==========

// GenerateComplianceReport 生成依从性报告
func (s *SmartBoxService) GenerateComplianceReport(userID string, days int) (*model.ComplianceReport, error) {
	report, err := s.boxRepo.CalcUserCompliance(userID, days)
	if err != nil {
		return nil, err
	}

	// 获取用户家庭
	families, _ := s.familyRepo.GetByUserID(userID)
	if len(families) > 0 {
		report.FamilyID = families[0].ID
	}

	// 生成 AI 建议
	suggestions := s.generateSuggestions(report)
	suggestionsJSON, _ := json.Marshal(suggestions)
	report.Suggestions = string(suggestionsJSON)

	// 保存报告
	if err := s.boxRepo.CreateReport(report); err != nil {
		return nil, err
	}

	return report, nil
}

// generateSuggestions 生成改进建议
func (s *SmartBoxService) generateSuggestions(report *model.ComplianceReport) []string {
	suggestions := []string{}

	if report.Compliance < 60 {
		suggestions = append(suggestions, "您的用药依从性较低，建议设置多个提醒时间")
		suggestions = append(suggestions, "可以将药品放在显眼位置，如餐桌或床头")
	} else if report.Compliance < 80 {
		suggestions = append(suggestions, "您的用药依从性还有提升空间")
		suggestions = append(suggestions, "建议将服药时间与日常习惯绑定，如饭后服药")
	} else {
		suggestions = append(suggestions, "您的用药依从性很好，请继续保持")
	}

	if report.MissedDoses > 0 {
		suggestions = append(suggestions, fmt.Sprintf("过去 %d 天有 %d 次漏服，建议开启智能药盒提醒", report.PeriodDays, report.MissedDoses))
	}

	if report.Streak >= 7 {
		suggestions = append(suggestions, fmt.Sprintf("太棒了！您已连续 %d 天按时服药", report.Streak))
	}

	return suggestions
}

// GetComplianceReport 获取依从性报告
func (s *SmartBoxService) GetComplianceReport(userID string, days int) (map[string]interface{}, error) {
	report, err := s.boxRepo.CalcUserCompliance(userID, days)
	if err != nil {
		return nil, err
	}

	// 获取每日统计
	dailyStats, _ := s.boxRepo.GetDailyComplianceStats(userID, days)

	// 获取各药品统计
	medicineStats, _ := s.boxRepo.GetMedicineComplianceStats(userID, days)

	// 生成建议
	suggestions := s.generateSuggestions(report)

	return map[string]interface{}{
		"summary": map[string]interface{}{
			"total_doses":   report.TotalDoses,
			"taken_doses":   report.TakenDoses,
			"missed_doses":  report.MissedDoses,
			"skipped_doses": report.SkippedDoses,
			"compliance":    report.Compliance,
			"streak":        report.Streak,
			"risk_level":    report.RiskLevel,
			"period_days":   days,
		},
		"daily_stats":    dailyStats,
		"medicine_stats": medicineStats,
		"suggestions":    suggestions,
	}, nil
}

// GetFamilyComplianceReport 获取家庭依从性报告
func (s *SmartBoxService) GetFamilyComplianceReport(userID, familyID string, days int) (map[string]interface{}, error) {
	if !s.familyRepo.IsMember(familyID, userID) {
		return nil, errors.New("无权访问该家庭")
	}

	// 获取家庭成员
	members, _ := s.familyRepo.GetMembers(familyID)

	memberReports := []map[string]interface{}{}
	for _, member := range members {
		report, _ := s.boxRepo.CalcUserCompliance(member.UserID, days)
		if report != nil {
			memberReports = append(memberReports, map[string]interface{}{
				"user_id":    member.UserID,
				"nickname":   member.User.Nickname,
				"avatar_url": member.User.AvatarURL,
				"compliance": report.Compliance,
				"streak":     report.Streak,
				"risk_level": report.RiskLevel,
				"total":      report.TotalDoses,
				"taken":      report.TakenDoses,
				"missed":     report.MissedDoses,
			})
		}
	}

	return map[string]interface{}{
		"family_id": familyID,
		"members":   memberReports,
		"period":    days,
	}, nil
}


// ========== 智能提醒增强 ==========

// TriggerReminder 触发药盒提醒（模拟LED/蜂鸣）
func (s *SmartBoxService) TriggerReminder(userID, boxID string, slotIndex int, reminderType string, duration int) (map[string]interface{}, error) {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return nil, errors.New("无权操作该药盒")
	}

	// 检查药盒设置
	ledActive := box.LedEnabled && (reminderType == "LED" || reminderType == "BOTH")
	buzzerActive := box.BuzzerEnabled && (reminderType == "BUZZER" || reminderType == "BOTH")

	// 记录提醒事件
	eventType := "LED_REMIND"
	if reminderType == "BUZZER" {
		eventType = "BUZZER_REMIND"
	}
	s.boxRepo.CreateEvent(&model.BoxEvent{
		BoxID:     boxID,
		SlotIndex: slotIndex,
		EventType: eventType,
		Timestamp: time.Now(),
		Details:   fmt.Sprintf(`{"duration":%d,"led":%v,"buzzer":%v}`, duration, ledActive, buzzerActive),
	})

	return map[string]interface{}{
		"triggered":     true,
		"led_active":    ledActive,
		"buzzer_active": buzzerActive,
		"duration":      duration,
		"slot_index":    slotIndex,
		"message":       "提醒已触发，药盒将闪烁/蜂鸣提示",
	}, nil
}

// GetAlerts 获取药盒预警列表
func (s *SmartBoxService) GetAlerts(userID, boxID string, unreadOnly bool) ([]model.BoxAlert, error) {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return nil, errors.New("无权访问该药盒")
	}
	return s.boxRepo.GetAlerts(boxID, unreadOnly)
}

// MarkAlertRead 标记预警已读
func (s *SmartBoxService) MarkAlertRead(userID, alertID string) error {
	return s.boxRepo.MarkAlertRead(alertID)
}

// NotifyFamily 通知家人
func (s *SmartBoxService) NotifyFamily(userID, boxID, alertType, message string) (map[string]interface{}, error) {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}

	// 获取家庭成员
	members, _ := s.familyRepo.GetMembers(box.FamilyID)
	notifiedUsers := []string{}
	for _, m := range members {
		if m.UserID != userID {
			notifiedUsers = append(notifiedUsers, m.UserID)
		}
	}

	// 创建预警记录
	alert := &model.BoxAlert{
		BoxID:       boxID,
		AlertType:   alertType,
		Level:       "WARNING",
		Title:       s.getAlertTitle(alertType),
		Message:     message,
		NotifyUsers: fmt.Sprintf(`["%s"]`, strings.Join(notifiedUsers, `","`)),
	}
	s.boxRepo.CreateAlert(alert)

	// 记录事件
	s.boxRepo.CreateEvent(&model.BoxEvent{
		BoxID:     boxID,
		EventType: "FAMILY_NOTIFY",
		Timestamp: time.Now(),
		UserID:    &userID,
		Details:   fmt.Sprintf(`{"alert_type":"%s","notified_count":%d}`, alertType, len(notifiedUsers)),
	})

	return map[string]interface{}{
		"notified":       true,
		"notified_count": len(notifiedUsers),
		"alert_type":     alertType,
		"message":        "已通知家庭成员",
	}, nil
}

func (s *SmartBoxService) getAlertTitle(alertType string) string {
	titles := map[string]string{
		"LOW_STOCK":        "药品库存不足",
		"EMPTY":            "药格已空",
		"EXPIRE_SOON":      "药品即将过期",
		"EXPIRED":          "药品已过期",
		"MISSED_DOSE":      "漏服提醒",
		"CONSECUTIVE_MISS": "连续漏服警告",
		"DUPLICATE_TAKE":   "重复取药警告",
		"TEMP_HIGH":        "温度过高警告",
		"TEMP_LOW":         "温度过低警告",
		"HUMIDITY_HIGH":    "湿度过高警告",
		"BATTERY_LOW":      "电量不足",
		"OFFLINE":          "设备离线",
		"LID_OPEN_LONG":    "盖子长时间打开",
	}
	if title, ok := titles[alertType]; ok {
		return title
	}
	return "药盒提醒"
}

// ========== 多用户/家庭协作 ==========

// AssignSlotToUser 分配药格给用户
func (s *SmartBoxService) AssignSlotToUser(userID, boxID string, slotIndex int, assignedUserID string) error {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return errors.New("无权操作该药盒")
	}
	// 验证被分配用户是家庭成员
	if !s.familyRepo.IsMember(box.FamilyID, assignedUserID) {
		return errors.New("该用户不是家庭成员")
	}
	return s.boxRepo.AssignSlotToUser(boxID, slotIndex, assignedUserID)
}

// GetFamilyMemberStatus 获取家庭成员服药状态
func (s *SmartBoxService) GetFamilyMemberStatus(userID, boxID string) ([]map[string]interface{}, error) {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return nil, errors.New("无权访问该药盒")
	}

	members, _ := s.familyRepo.GetMembers(box.FamilyID)
	slots, _ := s.boxRepo.GetSlotsByBox(boxID)

	result := []map[string]interface{}{}
	for _, member := range members {
		memberSlots := []map[string]interface{}{}
		for _, slot := range slots {
			if slot.AssignedUserID != nil && *slot.AssignedUserID == member.UserID {
				medicineName := ""
				if slot.Medicine != nil {
					medicineName = slot.Medicine.Name
				}
				memberSlots = append(memberSlots, map[string]interface{}{
					"slot_index":    slot.SlotIndex,
					"medicine_name": medicineName,
					"quantity":      slot.Quantity,
					"capacity":      slot.Capacity,
				})
			}
		}

		// 获取今日服药状态
		todayLogs, _ := s.scheduleRepo.GetTodayLogsByUser(member.UserID)
		taken := 0
		pending := 0
		missed := 0
		for _, log := range todayLogs {
			switch log.Status {
			case "TAKEN":
				taken++
			case "PENDING":
				pending++
			case "MISSED":
				missed++
			}
		}

		result = append(result, map[string]interface{}{
			"user_id":    member.UserID,
			"nickname":   member.User.Nickname,
			"avatar_url": member.User.AvatarURL,
			"role":       member.Role,
			"slots":      memberSlots,
			"today_status": map[string]int{
				"taken":   taken,
				"pending": pending,
				"missed":  missed,
				"total":   len(todayLogs),
			},
		})
	}

	return result, nil
}

// ========== 硬件联动增强 ==========

// UpdateSensorData 更新传感器数据
func (s *SmartBoxService) UpdateSensorData(deviceID string, temperature, humidity float64, isLidOpen bool, slotWeights []struct {
	SlotIndex int     `json:"slot_index"`
	Weight    float64 `json:"weight"`
}) (map[string]interface{}, error) {
	box, err := s.boxRepo.GetBoxByDeviceID(deviceID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}

	alerts := []map[string]interface{}{}

	// 更新温湿度
	if err := s.boxRepo.UpdateSensorData(box.ID, temperature, humidity, isLidOpen); err != nil {
		return nil, err
	}

	// 检查温度异常（药品一般存储在15-25度）
	if temperature > 30 {
		alerts = append(alerts, map[string]interface{}{"type": "TEMP_HIGH", "value": temperature, "message": "温度过高，可能影响药品质量"})
		s.createAlert(box.ID, 0, "TEMP_HIGH", "WARNING", "温度过高警告", fmt.Sprintf("当前温度 %.1f°C，建议将药盒移至阴凉处", temperature))
	} else if temperature < 10 {
		alerts = append(alerts, map[string]interface{}{"type": "TEMP_LOW", "value": temperature, "message": "温度过低"})
		s.createAlert(box.ID, 0, "TEMP_LOW", "INFO", "温度过低提醒", fmt.Sprintf("当前温度 %.1f°C", temperature))
	}

	// 检查湿度异常（一般保持在40-60%）
	if humidity > 70 {
		alerts = append(alerts, map[string]interface{}{"type": "HUMIDITY_HIGH", "value": humidity, "message": "湿度过高，可能导致药品受潮"})
		s.createAlert(box.ID, 0, "HUMIDITY_HIGH", "WARNING", "湿度过高警告", fmt.Sprintf("当前湿度 %.1f%%，建议保持干燥", humidity))
	}

	// 更新药格重量并估算数量
	for _, sw := range slotWeights {
		slot, err := s.boxRepo.GetSlotByIndex(box.ID, sw.SlotIndex)
		if err != nil {
			continue
		}
		s.boxRepo.UpdateSlotWeight(box.ID, sw.SlotIndex, sw.Weight)

		// 如果设置了单颗重量，估算数量
		if slot.UnitWeight > 0 {
			estimatedQty := int(sw.Weight / slot.UnitWeight)
			if estimatedQty != slot.Quantity {
				// 数量变化，可能是取药或补药
				s.boxRepo.UpdateSlotQuantityByWeight(box.ID, sw.SlotIndex, estimatedQty)
			}
		}
	}

	return map[string]interface{}{
		"updated":     true,
		"temperature": temperature,
		"humidity":    humidity,
		"is_lid_open": isLidOpen,
		"alerts":      alerts,
	}, nil
}

// UpdateLocation 更新药盒位置
func (s *SmartBoxService) UpdateLocation(deviceID string, latitude, longitude float64, locationName string) error {
	box, err := s.boxRepo.GetBoxByDeviceID(deviceID)
	if err != nil {
		return errors.New("药盒不存在")
	}

	// 记录位置更新事件
	s.boxRepo.CreateEvent(&model.BoxEvent{
		BoxID:     box.ID,
		EventType: "LOCATION",
		Timestamp: time.Now(),
		Details:   fmt.Sprintf(`{"lat":%.6f,"lng":%.6f,"name":"%s"}`, latitude, longitude, locationName),
	})

	return s.boxRepo.UpdateLocation(box.ID, latitude, longitude, locationName)
}

// RecordLidEvent 记录开盖/关盖事件
func (s *SmartBoxService) RecordLidEvent(deviceID string, isOpen bool) (*model.BoxEvent, error) {
	box, err := s.boxRepo.GetBoxByDeviceID(deviceID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}

	eventType := "CLOSE"
	if isOpen {
		eventType = "OPEN"
	}

	event := &model.BoxEvent{
		BoxID:     box.ID,
		EventType: eventType,
		Timestamp: time.Now(),
	}

	// 更新药盒开盖状态
	s.boxRepo.UpdateLidStatus(box.ID, isOpen)

	// 如果是开盖，检查是否长时间未关
	if isOpen {
		// 这里可以设置定时检查，如果5分钟后还是开着就发警告
		event.Details = `{"action":"opened"}`
	} else {
		// 关盖时检查是否有取药
		lastOpen := box.LastLidOpenAt
		if lastOpen != nil {
			duration := time.Since(*lastOpen).Seconds()
			event.Details = fmt.Sprintf(`{"action":"closed","open_duration":%.0f}`, duration)

			// 如果开盖超过5分钟但没有取药记录，可能是忘记取药
			if duration > 300 {
				// 检查期间是否有取药事件
				events, _ := s.boxRepo.GetEventsSince(box.ID, *lastOpen)
				hasTake := false
				for _, e := range events {
					if e.EventType == "TAKE" {
						hasTake = true
						break
					}
				}
				if !hasTake {
					s.createAlert(box.ID, 0, "LID_OPEN_LONG", "INFO", "开盖未取药", "药盒开盖较长时间但未检测到取药，请确认是否已服药")
				}
			}
		}
	}

	if err := s.boxRepo.CreateEvent(event); err != nil {
		return nil, err
	}

	return event, nil
}

// ========== 用药安全 ==========

// SetChildLock 设置儿童锁
func (s *SmartBoxService) SetChildLock(userID, boxID string, enabled bool, pin string) error {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return errors.New("药盒不存在")
	}
	if box.UserID != userID {
		return errors.New("只有药盒主人可以设置儿童锁")
	}

	if enabled && len(pin) < 4 {
		return errors.New("密码至少4位")
	}

	// 记录事件
	s.boxRepo.CreateEvent(&model.BoxEvent{
		BoxID:     boxID,
		EventType: "CHILD_LOCK",
		Timestamp: time.Now(),
		UserID:    &userID,
		Details:   fmt.Sprintf(`{"enabled":%v}`, enabled),
	})

	return s.boxRepo.SetChildLock(boxID, enabled, pin)
}

// VerifyChildLock 验证儿童锁密码
func (s *SmartBoxService) VerifyChildLock(boxID, pin string) (bool, error) {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return false, errors.New("药盒不存在")
	}

	if !box.ChildLockEnabled {
		return true, nil // 未启用儿童锁
	}

	return box.ChildLockPin == pin, nil
}

// CheckDuplicateTake 检查重复取药
func (s *SmartBoxService) CheckDuplicateTake(boxID string, slotIndex int) (map[string]interface{}, error) {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}

	// 获取最近2小时的取药记录
	since := time.Now().Add(-2 * time.Hour)
	events, _ := s.boxRepo.GetTakeEventsSince(box.ID, slotIndex, since)

	isDuplicate := len(events) > 0
	var lastTakeTime *time.Time
	if len(events) > 0 {
		lastTakeTime = &events[0].Timestamp
	}

	result := map[string]interface{}{
		"is_duplicate":   isDuplicate,
		"recent_takes":   len(events),
		"last_take_time": lastTakeTime,
		"warning":        "",
	}

	if isDuplicate {
		minutesAgo := int(time.Since(*lastTakeTime).Minutes())
		result["warning"] = fmt.Sprintf("警告：%d分钟前已取过该药品，请确认是否需要再次服用", minutesAgo)

		// 创建重复取药警告
		s.createAlert(box.ID, slotIndex, "DUPLICATE_TAKE", "WARNING", "重复取药警告",
			fmt.Sprintf("药格%d在%d分钟前已取药，请确认是否重复服用", slotIndex, minutesAgo))
	}

	return result, nil
}

// GetExpireWarnings 获取过期预警
func (s *SmartBoxService) GetExpireWarnings(userID, boxID string, days int) ([]map[string]interface{}, error) {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return nil, errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return nil, errors.New("无权访问该药盒")
	}

	slots, _ := s.boxRepo.GetSlotsByBox(boxID)
	warnings := []map[string]interface{}{}

	for _, slot := range slots {
		if slot.Medicine == nil || slot.MedicineID == nil {
			continue
		}

		// 检查药品有效期
		if slot.Medicine.ExpireDate != nil {
			daysUntilExpiry := int(time.Until(*slot.Medicine.ExpireDate).Hours() / 24)

			if daysUntilExpiry <= 0 {
				warnings = append(warnings, map[string]interface{}{
					"slot_index":    slot.SlotIndex,
					"medicine_name": slot.Medicine.Name,
					"expiry_date":   slot.Medicine.ExpireDate.Format("2006-01-02"),
					"status":        "EXPIRED",
					"message":       "药品已过期，请勿服用",
				})
			} else if daysUntilExpiry <= days {
				warnings = append(warnings, map[string]interface{}{
					"slot_index":    slot.SlotIndex,
					"medicine_name": slot.Medicine.Name,
					"expiry_date":   slot.Medicine.ExpireDate.Format("2006-01-02"),
					"days_left":     daysUntilExpiry,
					"status":        "EXPIRE_SOON",
					"message":       fmt.Sprintf("药品将在%d天后过期", daysUntilExpiry),
				})
			}
		}
	}

	return warnings, nil
}

// UpdateBoxSettings 更新药盒设置
func (s *SmartBoxService) UpdateBoxSettings(userID, boxID, deviceName string, ledEnabled, buzzerEnabled *bool) error {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return errors.New("无权操作该药盒")
	}

	return s.boxRepo.UpdateBoxSettings(boxID, deviceName, ledEnabled, buzzerEnabled)
}

// createAlert 创建预警记录
func (s *SmartBoxService) createAlert(boxID string, slotIndex int, alertType, level, title, message string) {
	alert := &model.BoxAlert{
		BoxID:     boxID,
		SlotIndex: slotIndex,
		AlertType: alertType,
		Level:     level,
		Title:     title,
		Message:   message,
	}
	s.boxRepo.CreateAlert(alert)
}

// UpdateSlotSchedule 更新药格调度设置
func (s *SmartBoxService) UpdateSlotSchedule(userID, boxID string, slotIndex int, scheduleEnabled bool, startDateStr, endDateStr string, reminderTimes, dispenseTimes []string, reminderType string, autoDispense bool) error {
	box, err := s.boxRepo.GetBoxByID(boxID)
	if err != nil {
		return errors.New("药盒不存在")
	}
	if !s.familyRepo.IsMember(box.FamilyID, userID) {
		return errors.New("无权操作该药盒")
	}

	slot, err := s.boxRepo.GetSlotByIndex(boxID, slotIndex)
	if err != nil {
		return errors.New("药格不存在")
	}

	// 解析日期
	var startDate, endDate *time.Time
	if startDateStr != "" {
		t, err := time.Parse("2006-01-02", startDateStr)
		if err == nil {
			startDate = &t
		}
	}
	if endDateStr != "" {
		t, err := time.Parse("2006-01-02", endDateStr)
		if err == nil {
			endDate = &t
		}
	}

	// 序列化时间列表
	reminderTimesJSON, _ := json.Marshal(reminderTimes)
	dispenseTimesJSON, _ := json.Marshal(dispenseTimes)

	// 更新药格调度设置
	slot.ScheduleEnabled = scheduleEnabled
	slot.StartDate = startDate
	slot.EndDate = endDate
	slot.ReminderTimes = string(reminderTimesJSON)
	slot.DispenseTimes = string(dispenseTimesJSON)
	slot.ReminderType = reminderType
	slot.AutoDispense = autoDispense

	return s.boxRepo.UpdateSlot(slot)
}
