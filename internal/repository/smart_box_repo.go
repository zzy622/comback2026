package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"satchelcare-server/internal/model"
)

type SmartBoxRepo struct {
	db *gorm.DB
}

func NewSmartBoxRepo(db *gorm.DB) *SmartBoxRepo {
	return &SmartBoxRepo{db: db}
}

// ========== 智能药盒 ==========

func (r *SmartBoxRepo) CreateBox(box *model.SmartBox) error {
	return r.db.Create(box).Error
}

func (r *SmartBoxRepo) GetBoxByID(id string) (*model.SmartBox, error) {
	var box model.SmartBox
	err := r.db.Preload("User").First(&box, "id = ?", id).Error
	return &box, err
}

func (r *SmartBoxRepo) GetBoxByDeviceID(deviceID string) (*model.SmartBox, error) {
	var box model.SmartBox
	err := r.db.Preload("User").First(&box, "device_id = ?", deviceID).Error
	return &box, err
}

func (r *SmartBoxRepo) GetBoxesByFamily(familyID string) ([]model.SmartBox, error) {
	var boxes []model.SmartBox
	err := r.db.Preload("User").Where("family_id = ?", familyID).Find(&boxes).Error
	return boxes, err
}

func (r *SmartBoxRepo) GetBoxesByUser(userID string) ([]model.SmartBox, error) {
	var boxes []model.SmartBox
	err := r.db.Preload("User").Where("user_id = ?", userID).Find(&boxes).Error
	return boxes, err
}

func (r *SmartBoxRepo) UpdateBox(box *model.SmartBox) error {
	return r.db.Save(box).Error
}

func (r *SmartBoxRepo) DeleteBox(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 删除关联的格子配置
		if err := tx.Where("box_id = ?", id).Delete(&model.BoxSlot{}).Error; err != nil {
			return err
		}
		// 删除关联的事件记录
		if err := tx.Where("box_id = ?", id).Delete(&model.BoxEvent{}).Error; err != nil {
			return err
		}
		// 删除药盒
		return tx.Delete(&model.SmartBox{}, "id = ?", id).Error
	})
}

func (r *SmartBoxRepo) UpdateBoxStatus(id string, isOnline bool, batteryLevel int) error {
	now := time.Now()
	return r.db.Model(&model.SmartBox{}).Where("id = ?", id).Updates(map[string]interface{}{
		"is_online":    isOnline,
		"battery_level": batteryLevel,
		"last_sync_at": &now,
	}).Error
}

// ========== 药盒格子 ==========

func (r *SmartBoxRepo) CreateSlot(slot *model.BoxSlot) error {
	return r.db.Create(slot).Error
}

func (r *SmartBoxRepo) GetSlotsByBox(boxID string) ([]model.BoxSlot, error) {
	var slots []model.BoxSlot
	err := r.db.Preload("Medicine").Where("box_id = ?", boxID).Order("slot_index").Find(&slots).Error
	return slots, err
}

func (r *SmartBoxRepo) UpdateSlot(slot *model.BoxSlot) error {
	return r.db.Save(slot).Error
}

func (r *SmartBoxRepo) DeleteSlot(id string) error {
	return r.db.Delete(&model.BoxSlot{}, "id = ?", id).Error
}

func (r *SmartBoxRepo) ConfigureSlot(boxID string, slotIndex int, medicineID, scheduleID string, capacity, dosePerTime, alertThreshold int) error {
	var slot model.BoxSlot
	err := r.db.Where("box_id = ? AND slot_index = ?", boxID, slotIndex).First(&slot).Error
	
	// 处理空字符串 - 转为 nil
	var medIDPtr, schedIDPtr *string
	if medicineID != "" {
		medIDPtr = &medicineID
	}
	if scheduleID != "" {
		schedIDPtr = &scheduleID
	}
	
	// 默认值
	if capacity <= 0 {
		capacity = 14
	}
	if dosePerTime <= 0 {
		dosePerTime = 1
	}
	if alertThreshold <= 0 {
		alertThreshold = 3
	}
	
	if err == gorm.ErrRecordNotFound {
		slot = model.BoxSlot{
			BoxID:          boxID,
			SlotIndex:      slotIndex,
			MedicineID:     medIDPtr,
			ScheduleID:     schedIDPtr,
			Quantity:       0, // 配置时不装药
			Capacity:       capacity,
			DosePerTime:    dosePerTime,
			AlertThreshold: alertThreshold,
		}
		return r.db.Create(&slot).Error
	}
	if err != nil {
		return err
	}
	
	// 如果更换了药品，需要先清空数量
	if slot.MedicineID != nil && medIDPtr != nil && *slot.MedicineID != *medIDPtr {
		slot.Quantity = 0
	}
	
	slot.MedicineID = medIDPtr
	slot.ScheduleID = schedIDPtr
	slot.Capacity = capacity
	slot.DosePerTime = dosePerTime
	slot.AlertThreshold = alertThreshold
	return r.db.Save(&slot).Error
}

// GetSlotByIndex 根据索引获取药格
func (r *SmartBoxRepo) GetSlotByIndex(boxID string, slotIndex int) (*model.BoxSlot, error) {
	var slot model.BoxSlot
	err := r.db.Preload("Medicine").Where("box_id = ? AND slot_index = ?", boxID, slotIndex).First(&slot).Error
	return &slot, err
}

// ClearSlot 清空药格配置
func (r *SmartBoxRepo) ClearSlot(boxID string, slotIndex int) error {
	return r.db.Model(&model.BoxSlot{}).
		Where("box_id = ? AND slot_index = ?", boxID, slotIndex).
		Updates(map[string]interface{}{
			"medicine_id": nil,
			"schedule_id": nil,
			"quantity":    0,
		}).Error
}

// DeductMedicineStock 从药品库存扣除
func (r *SmartBoxRepo) DeductMedicineStock(medicineID string, quantity int) error {
	result := r.db.Model(&model.Medicine{}).
		Where("id = ? AND current_stock >= ?", medicineID, quantity).
		Update("current_stock", gorm.Expr("current_stock - ?", quantity))
	if result.RowsAffected == 0 {
		return errors.New("库存不足")
	}
	return result.Error
}

// AddMedicineStock 增加药品库存
func (r *SmartBoxRepo) AddMedicineStock(medicineID string, quantity int) error {
	return r.db.Model(&model.Medicine{}).
		Where("id = ?", medicineID).
		Update("current_stock", gorm.Expr("current_stock + ?", quantity)).Error
}

// ========== 药盒事件 ==========

func (r *SmartBoxRepo) CreateEvent(event *model.BoxEvent) error {
	return r.db.Create(event).Error
}

func (r *SmartBoxRepo) GetEventsByBox(boxID string, start, end time.Time) ([]model.BoxEvent, error) {
	var events []model.BoxEvent
	err := r.db.Preload("Medicine").
		Where("box_id = ? AND timestamp BETWEEN ? AND ?", boxID, start, end).
		Order("timestamp DESC").
		Find(&events).Error
	return events, err
}

func (r *SmartBoxRepo) GetRecentEvents(boxID string, limit int) ([]model.BoxEvent, error) {
	var events []model.BoxEvent
	err := r.db.Preload("Medicine").
		Where("box_id = ?", boxID).
		Order("timestamp DESC").
		Limit(limit).
		Find(&events).Error
	return events, err
}

func (r *SmartBoxRepo) GetTodayTakeEvents(boxID string) ([]model.BoxEvent, error) {
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)
	var events []model.BoxEvent
	err := r.db.Preload("Medicine").
		Where("box_id = ? AND event_type = ? AND timestamp BETWEEN ? AND ?", boxID, "TAKE", today, tomorrow).
		Order("timestamp DESC").
		Find(&events).Error
	return events, err
}

// ========== 依从性报告 ==========

func (r *SmartBoxRepo) CreateReport(report *model.ComplianceReport) error {
	return r.db.Create(report).Error
}

func (r *SmartBoxRepo) GetLatestReport(userID string) (*model.ComplianceReport, error) {
	var report model.ComplianceReport
	err := r.db.Where("user_id = ?", userID).Order("report_date DESC").First(&report).Error
	return &report, err
}

func (r *SmartBoxRepo) GetReportsByUser(userID string, limit int) ([]model.ComplianceReport, error) {
	var reports []model.ComplianceReport
	err := r.db.Where("user_id = ?", userID).Order("report_date DESC").Limit(limit).Find(&reports).Error
	return reports, err
}

func (r *SmartBoxRepo) GetReportsByFamily(familyID string, start, end time.Time) ([]model.ComplianceReport, error) {
	var reports []model.ComplianceReport
	err := r.db.Preload("User").
		Where("family_id = ? AND report_date BETWEEN ? AND ?", familyID, start, end).
		Order("report_date DESC").
		Find(&reports).Error
	return reports, err
}

// ========== 依从性统计计算 ==========

// CalcUserCompliance 计算用户依从性数据
func (r *SmartBoxRepo) CalcUserCompliance(userID string, days int) (*model.ComplianceReport, error) {
	end := time.Now()
	start := end.AddDate(0, 0, -days)

	var stats struct {
		Total   int
		Taken   int
		Missed  int
		Skipped int
	}

	err := r.db.Model(&model.MedicationLog{}).
		Select("COUNT(*) as total, "+
			"SUM(CASE WHEN status = 'TAKEN' THEN 1 ELSE 0 END) as taken, "+
			"SUM(CASE WHEN status = 'MISSED' THEN 1 ELSE 0 END) as missed, "+
			"SUM(CASE WHEN status = 'SKIPPED' THEN 1 ELSE 0 END) as skipped").
		Where("user_id = ? AND scheduled_at BETWEEN ? AND ?", userID, start, end).
		Scan(&stats).Error
	if err != nil {
		return nil, err
	}

	compliance := float64(0)
	if stats.Total > 0 {
		compliance = float64(stats.Taken) / float64(stats.Total) * 100
	}

	riskLevel := "LOW"
	if compliance < 60 {
		riskLevel = "HIGH"
	} else if compliance < 80 {
		riskLevel = "MEDIUM"
	}

	// 计算连续服药天数
	streak := r.calcStreak(userID)

	report := &model.ComplianceReport{
		UserID:       userID,
		ReportDate:   time.Now(),
		PeriodDays:   days,
		TotalDoses:   stats.Total,
		TakenDoses:   stats.Taken,
		MissedDoses:  stats.Missed,
		SkippedDoses: stats.Skipped,
		Compliance:   compliance,
		Streak:       streak,
		RiskLevel:    riskLevel,
	}

	return report, nil
}

// calcStreak 计算连续服药天数
func (r *SmartBoxRepo) calcStreak(userID string) int {
	streak := 0
	date := time.Now().Truncate(24 * time.Hour)

	for i := 0; i < 365; i++ {
		dayStart := date.AddDate(0, 0, -i)
		dayEnd := dayStart.Add(24 * time.Hour)

		var count int64
		r.db.Model(&model.MedicationLog{}).
			Where("user_id = ? AND scheduled_at BETWEEN ? AND ? AND status IN ('PENDING', 'MISSED')", userID, dayStart, dayEnd).
			Count(&count)

		if count > 0 {
			break
		}

		var total int64
		r.db.Model(&model.MedicationLog{}).
			Where("user_id = ? AND scheduled_at BETWEEN ? AND ?", userID, dayStart, dayEnd).
			Count(&total)

		if total > 0 {
			streak++
		}
	}

	return streak
}

// GetDailyComplianceStats 获取每日依从性统计（用于图表）
func (r *SmartBoxRepo) GetDailyComplianceStats(userID string, days int) ([]map[string]interface{}, error) {
	end := time.Now().Truncate(24 * time.Hour).Add(24 * time.Hour)
	start := end.AddDate(0, 0, -days)

	var results []struct {
		Date    time.Time
		Total   int
		Taken   int
		Missed  int
		Skipped int
	}

	err := r.db.Model(&model.MedicationLog{}).
		Select("DATE(scheduled_at) as date, "+
			"COUNT(*) as total, "+
			"SUM(CASE WHEN status = 'TAKEN' THEN 1 ELSE 0 END) as taken, "+
			"SUM(CASE WHEN status = 'MISSED' THEN 1 ELSE 0 END) as missed, "+
			"SUM(CASE WHEN status = 'SKIPPED' THEN 1 ELSE 0 END) as skipped").
		Where("user_id = ? AND scheduled_at BETWEEN ? AND ?", userID, start, end).
		Group("DATE(scheduled_at)").
		Order("date").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	stats := make([]map[string]interface{}, 0, len(results))
	for _, r := range results {
		compliance := float64(0)
		if r.Total > 0 {
			compliance = float64(r.Taken) / float64(r.Total) * 100
		}
		stats = append(stats, map[string]interface{}{
			"date":       r.Date.Format("2006-01-02"),
			"total":      r.Total,
			"taken":      r.Taken,
			"missed":     r.Missed,
			"skipped":    r.Skipped,
			"compliance": compliance,
		})
	}

	return stats, nil
}

// GetMedicineComplianceStats 获取各药品依从性统计
func (r *SmartBoxRepo) GetMedicineComplianceStats(userID string, days int) ([]map[string]interface{}, error) {
	end := time.Now()
	start := end.AddDate(0, 0, -days)

	var results []struct {
		MedicineID   string
		MedicineName string
		Total        int
		Taken        int
	}

	err := r.db.Model(&model.MedicationLog{}).
		Select("medication_logs.medicine_id, medicines.name as medicine_name, "+
			"COUNT(*) as total, "+
			"SUM(CASE WHEN medication_logs.status = 'TAKEN' THEN 1 ELSE 0 END) as taken").
		Joins("LEFT JOIN medicines ON medicines.id = medication_logs.medicine_id").
		Where("medication_logs.user_id = ? AND medication_logs.scheduled_at BETWEEN ? AND ?", userID, start, end).
		Group("medication_logs.medicine_id, medicines.name").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	stats := make([]map[string]interface{}, 0, len(results))
	for _, r := range results {
		compliance := float64(0)
		if r.Total > 0 {
			compliance = float64(r.Taken) / float64(r.Total) * 100
		}
		stats = append(stats, map[string]interface{}{
			"medicine_id":   r.MedicineID,
			"medicine_name": r.MedicineName,
			"total":         r.Total,
			"taken":         r.Taken,
			"compliance":    compliance,
		})
	}

	return stats, nil
}


// ========== 预警管理 ==========

func (r *SmartBoxRepo) CreateAlert(alert *model.BoxAlert) error {
	return r.db.Create(alert).Error
}

func (r *SmartBoxRepo) GetAlerts(boxID string, unreadOnly bool) ([]model.BoxAlert, error) {
	var alerts []model.BoxAlert
	query := r.db.Where("box_id = ?", boxID)
	if unreadOnly {
		query = query.Where("is_read = ?", false)
	}
	err := query.Order("created_at DESC").Limit(50).Find(&alerts).Error
	return alerts, err
}

func (r *SmartBoxRepo) MarkAlertRead(alertID string) error {
	return r.db.Model(&model.BoxAlert{}).Where("id = ?", alertID).Update("is_read", true).Error
}

// ========== 多用户支持 ==========

func (r *SmartBoxRepo) AssignSlotToUser(boxID string, slotIndex int, userID string) error {
	return r.db.Model(&model.BoxSlot{}).
		Where("box_id = ? AND slot_index = ?", boxID, slotIndex).
		Update("assigned_user_id", userID).Error
}

// ========== 传感器数据 ==========

func (r *SmartBoxRepo) UpdateSensorData(boxID string, temperature, humidity float64, isLidOpen bool) error {
	updates := map[string]interface{}{
		"temperature": temperature,
		"humidity":    humidity,
		"is_lid_open": isLidOpen,
	}
	if isLidOpen {
		now := time.Now()
		updates["last_lid_open_at"] = &now
	}
	return r.db.Model(&model.SmartBox{}).Where("id = ?", boxID).Updates(updates).Error
}

func (r *SmartBoxRepo) UpdateSlotWeight(boxID string, slotIndex int, weight float64) error {
	return r.db.Model(&model.BoxSlot{}).
		Where("box_id = ? AND slot_index = ?", boxID, slotIndex).
		Update("weight", weight).Error
}

func (r *SmartBoxRepo) UpdateSlotQuantityByWeight(boxID string, slotIndex int, quantity int) error {
	return r.db.Model(&model.BoxSlot{}).
		Where("box_id = ? AND slot_index = ?", boxID, slotIndex).
		Update("quantity", quantity).Error
}

func (r *SmartBoxRepo) UpdateLocation(boxID string, latitude, longitude float64, locationName string) error {
	now := time.Now()
	return r.db.Model(&model.SmartBox{}).Where("id = ?", boxID).Updates(map[string]interface{}{
		"latitude":       latitude,
		"longitude":      longitude,
		"location_name":  locationName,
		"last_locate_at": &now,
	}).Error
}

func (r *SmartBoxRepo) UpdateLidStatus(boxID string, isOpen bool) error {
	updates := map[string]interface{}{"is_lid_open": isOpen}
	if isOpen {
		now := time.Now()
		updates["last_lid_open_at"] = &now
	}
	return r.db.Model(&model.SmartBox{}).Where("id = ?", boxID).Updates(updates).Error
}

func (r *SmartBoxRepo) GetEventsSince(boxID string, since time.Time) ([]model.BoxEvent, error) {
	var events []model.BoxEvent
	err := r.db.Where("box_id = ? AND timestamp >= ?", boxID, since).
		Order("timestamp DESC").Find(&events).Error
	return events, err
}

func (r *SmartBoxRepo) GetTakeEventsSince(boxID string, slotIndex int, since time.Time) ([]model.BoxEvent, error) {
	var events []model.BoxEvent
	err := r.db.Where("box_id = ? AND slot_index = ? AND event_type = ? AND timestamp >= ?", boxID, slotIndex, "TAKE", since).
		Order("timestamp DESC").Find(&events).Error
	return events, err
}

// ========== 安全功能 ==========

func (r *SmartBoxRepo) SetChildLock(boxID string, enabled bool, pin string) error {
	return r.db.Model(&model.SmartBox{}).Where("id = ?", boxID).Updates(map[string]interface{}{
		"child_lock_enabled": enabled,
		"child_lock_pin":     pin,
	}).Error
}

func (r *SmartBoxRepo) UpdateBoxSettings(boxID, deviceName string, ledEnabled, buzzerEnabled *bool) error {
	updates := map[string]interface{}{}
	if deviceName != "" {
		updates["device_name"] = deviceName
	}
	if ledEnabled != nil {
		updates["led_enabled"] = *ledEnabled
	}
	if buzzerEnabled != nil {
		updates["buzzer_enabled"] = *buzzerEnabled
	}
	if len(updates) == 0 {
		return nil
	}
	return r.db.Model(&model.SmartBox{}).Where("id = ?", boxID).Updates(updates).Error
}
