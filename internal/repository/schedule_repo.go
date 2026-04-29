package repository

import (
	"time"

	"gorm.io/gorm"
	"satchelcare-server/internal/model"
)

type ScheduleRepo struct {
	db *gorm.DB
}

func NewScheduleRepo(db *gorm.DB) *ScheduleRepo {
	return &ScheduleRepo{db: db}
}

// ========== Schedule ==========

func (r *ScheduleRepo) Create(s *model.Schedule) error {
	return r.db.Create(s).Error
}

func (r *ScheduleRepo) GetByID(id string) (*model.Schedule, error) {
	var s model.Schedule
	err := r.db.Preload("Medicine").Preload("User").Where("id = ?", id).First(&s).Error
	return &s, err
}

func (r *ScheduleRepo) GetByFamilyID(familyID string) ([]model.Schedule, error) {
	var schedules []model.Schedule
	err := r.db.Preload("Medicine").Preload("User").
		Where("family_id = ?", familyID).
		Order("created_at DESC").Find(&schedules).Error
	return schedules, err
}

func (r *ScheduleRepo) GetByUserID(userID string) ([]model.Schedule, error) {
	var schedules []model.Schedule
	err := r.db.Preload("Medicine").Preload("User").
		Where("user_id = ? AND is_active = true", userID).
		Order("created_at DESC").Find(&schedules).Error
	return schedules, err
}

func (r *ScheduleRepo) GetByMedicineID(medicineID string) ([]model.Schedule, error) {
	var schedules []model.Schedule
	err := r.db.Preload("Medicine").Preload("User").
		Where("medicine_id = ? AND is_active = true", medicineID).Find(&schedules).Error
	return schedules, err
}

func (r *ScheduleRepo) Update(s *model.Schedule) error {
	return r.db.Save(s).Error
}

func (r *ScheduleRepo) Delete(id string) error {
	return r.db.Delete(&model.Schedule{}, "id = ?", id).Error
}

// DeleteWithCascade 级联删除计划及关联的服药记录
func (r *ScheduleRepo) DeleteWithCascade(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 删除关联的服药记录
		if err := tx.Where("schedule_id = ?", id).Delete(&model.MedicationLog{}).Error; err != nil {
			return err
		}
		// 删除计划
		if err := tx.Delete(&model.Schedule{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}

// CountByFamilyID 统计家庭计划数量
func (r *ScheduleRepo) CountByFamilyID(familyID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Schedule{}).Where("family_id = ?", familyID).Count(&count).Error
	return count, err
}

// CountByUserID 统计用户计划数量
func (r *ScheduleRepo) CountByUserID(userID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Schedule{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *ScheduleRepo) SetActive(id string, active bool) error {
	return r.db.Model(&model.Schedule{}).Where("id = ?", id).Update("is_active", active).Error
}

// ========== MedicationLog ==========

func (r *ScheduleRepo) CreateLog(log *model.MedicationLog) error {
	return r.db.Create(log).Error
}

func (r *ScheduleRepo) GetLogByID(id string) (*model.MedicationLog, error) {
	var log model.MedicationLog
	err := r.db.Preload("Medicine").Where("id = ?", id).First(&log).Error
	return &log, err
}

// GetTodayLogs 获取今日服药记录
func (r *ScheduleRepo) GetTodayLogs(userID string) ([]model.MedicationLog, error) {
	var logs []model.MedicationLog
	today := time.Now().Format("2006-01-02")
	err := r.db.Preload("Medicine").
		Where("user_id = ? AND DATE(scheduled_at) = ?", userID, today).
		Order("scheduled_at ASC").Find(&logs).Error
	return logs, err
}

// GetTodayLogsByUser 获取用户今日服药记录（用于智能药盒自动打卡）
func (r *ScheduleRepo) GetTodayLogsByUser(userID string) ([]model.MedicationLog, error) {
	var logs []model.MedicationLog
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	endOfDay := startOfDay.Add(24 * time.Hour)
	err := r.db.Preload("Medicine").
		Where("user_id = ? AND scheduled_at >= ? AND scheduled_at < ?", userID, startOfDay, endOfDay).
		Order("scheduled_at ASC").Find(&logs).Error
	return logs, err
}

// TakeMedication 服药打卡
func (r *ScheduleRepo) TakeMedication(logID, userID string) error {
	now := time.Now()
	return r.db.Model(&model.MedicationLog{}).
		Where("id = ? AND user_id = ?", logID, userID).
		Updates(map[string]interface{}{
			"status":   "TAKEN",
			"taken_at": &now,
		}).Error
}

// GetLogsByDateRange 获取日期范围内的服药记录
func (r *ScheduleRepo) GetLogsByDateRange(userID string, start, end time.Time) ([]model.MedicationLog, error) {
	var logs []model.MedicationLog
	err := r.db.Preload("Medicine").
		Where("user_id = ? AND scheduled_at >= ? AND scheduled_at < ?", userID, start, end).
		Order("scheduled_at ASC").Find(&logs).Error
	return logs, err
}

// GetFamilyTodayLogs 获取家庭今日服药记录
func (r *ScheduleRepo) GetFamilyTodayLogs(familyID string) ([]model.MedicationLog, error) {
	var logs []model.MedicationLog
	today := time.Now().Format("2006-01-02")
	err := r.db.Preload("Medicine").Preload("User").
		Where("family_id = ? AND DATE(scheduled_at) = ?", familyID, today).
		Order("scheduled_at ASC").Find(&logs).Error
	return logs, err
}

// GetFamilyLogsByDate 获取家庭指定日期的服药记录
func (r *ScheduleRepo) GetFamilyLogsByDate(familyID string, date time.Time) ([]model.MedicationLog, error) {
	var logs []model.MedicationLog
	// 使用时间范围查询，确保使用本地时区
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.Local)
	endOfDay := startOfDay.Add(24 * time.Hour)
	err := r.db.Preload("Medicine").Preload("User").
		Where("family_id = ? AND scheduled_at >= ? AND scheduled_at < ?", familyID, startOfDay, endOfDay).
		Order("scheduled_at ASC").Find(&logs).Error
	return logs, err
}

// GetScheduleLogsByDate 获取指定计划在指定日期的记录
func (r *ScheduleRepo) GetScheduleLogsByDate(scheduleID string, date time.Time) ([]model.MedicationLog, error) {
	var logs []model.MedicationLog
	// 使用日期字符串比较，避免时区问题
	dateStr := date.Format("2006-01-02")
	err := r.db.Where("schedule_id = ? AND DATE(scheduled_at) = ?", scheduleID, dateStr).Find(&logs).Error
	return logs, err
}

// GetFamilyLogsDateRange 获取家庭日期范围内的服药记录
func (r *ScheduleRepo) GetFamilyLogsDateRange(familyID string, start, end time.Time) ([]model.MedicationLog, error) {
	var logs []model.MedicationLog
	err := r.db.Preload("Medicine").Preload("User").
		Where("family_id = ? AND scheduled_at >= ? AND scheduled_at < ?", familyID, start, end).
		Order("scheduled_at ASC").Find(&logs).Error
	return logs, err
}

func (r *ScheduleRepo) UpdateLog(log *model.MedicationLog) error {
	return r.db.Save(log).Error
}

// UpdateLogStatus 更新服药状态
func (r *ScheduleRepo) UpdateLogStatus(id, status string, takenAt *time.Time) error {
	updates := map[string]interface{}{"status": status}
	if takenAt != nil {
		updates["taken_at"] = takenAt
	}
	return r.db.Model(&model.MedicationLog{}).Where("id = ?", id).Updates(updates).Error
}

// BatchCreateLogs 批量创建服药记录
func (r *ScheduleRepo) BatchCreateLogs(logs []model.MedicationLog) error {
	if len(logs) == 0 {
		return nil
	}
	return r.db.Create(&logs).Error
}

// GetPendingLogs 获取待服药记录（用于提醒）
func (r *ScheduleRepo) GetPendingLogs(userID string, before time.Time) ([]model.MedicationLog, error) {
	var logs []model.MedicationLog
	err := r.db.Preload("Medicine").
		Where("user_id = ? AND status = 'PENDING' AND scheduled_at <= ?", userID, before).
		Order("scheduled_at ASC").Find(&logs).Error
	return logs, err
}

// UpdateMissedLogs 将过期的 PENDING 状态更新为 MISSED
func (r *ScheduleRepo) UpdateMissedLogs() (int64, error) {
	// 将昨天及之前的 PENDING 状态更新为 MISSED
	yesterday := time.Now().AddDate(0, 0, -1)
	endOfYesterday := time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 23, 59, 59, 0, time.Local)

	result := r.db.Model(&model.MedicationLog{}).
		Where("status = 'PENDING' AND scheduled_at <= ?", endOfYesterday).
		Update("status", "MISSED")
	return result.RowsAffected, result.Error
}

// CountMissedLogs 统计漏服记录数量
func (r *ScheduleRepo) CountMissedLogs(userID string, start, end time.Time) (int64, error) {
	var count int64
	err := r.db.Model(&model.MedicationLog{}).
		Where("user_id = ? AND status = 'MISSED' AND scheduled_at >= ? AND scheduled_at < ?", userID, start, end).
		Count(&count).Error
	return count, err
}
