package service

import (
	"encoding/json"
	"errors"
	"regexp"
	"time"

	"satchelcare-server/internal/model"
	"satchelcare-server/internal/repository"
)

// 计划模块常量
const (
	MaxSchedulesPerFamily = 100 // 每个家庭最多计划数
	MaxSchedulesPerUser   = 50  // 每个用户最多计划数
	MaxTimesPerSchedule   = 10  // 每个计划最多服药时间数
)

// 时间格式正则 HH:MM
var timeFormatRegex = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):[0-5][0-9]$`)

type ScheduleService struct {
	scheduleRepo *repository.ScheduleRepo
	familyRepo   *repository.FamilyRepo
	medicineRepo *repository.MedicineRepo
	rewardRepo   *repository.RewardRepo
}

func NewScheduleService(scheduleRepo *repository.ScheduleRepo, familyRepo *repository.FamilyRepo, medicineRepo *repository.MedicineRepo, rewardRepo *repository.RewardRepo) *ScheduleService {
	return &ScheduleService{
		scheduleRepo: scheduleRepo,
		familyRepo:   familyRepo,
		medicineRepo: medicineRepo,
		rewardRepo:   rewardRepo,
	}
}

func (s *ScheduleService) checkFamilyAccess(userID, familyID string) error {
	member, err := s.familyRepo.GetMemberByFamilyAndUser(familyID, userID)
	if err != nil || member == nil {
		return errors.New("无权访问该家庭")
	}
	return nil
}

// validateTimes 校验服药时间格式
func (s *ScheduleService) validateTimes(timesJSON string) ([]string, error) {
	var times []string
	if err := json.Unmarshal([]byte(timesJSON), &times); err != nil {
		return nil, errors.New("服药时间格式错误")
	}
	if len(times) == 0 {
		return nil, errors.New("至少需要一个服药时间")
	}
	if len(times) > MaxTimesPerSchedule {
		return nil, errors.New("服药时间数量超过限制")
	}
	for _, t := range times {
		if !timeFormatRegex.MatchString(t) {
			return nil, errors.New("服药时间格式错误，应为 HH:MM")
		}
	}
	return times, nil
}

// Create 创建用药计划
func (s *ScheduleService) Create(operatorID string, schedule *model.Schedule) (*model.Schedule, error) {
	if err := s.checkFamilyAccess(operatorID, schedule.FamilyID); err != nil {
		return nil, err
	}

	// 校验服药时间格式
	if _, err := s.validateTimes(schedule.Times); err != nil {
		return nil, err
	}

	// 检查家庭计划数量上限
	familyCount, _ := s.scheduleRepo.CountByFamilyID(schedule.FamilyID)
	if familyCount >= MaxSchedulesPerFamily {
		return nil, errors.New("该家庭计划数量已达上限")
	}

	// 检查用户计划数量上限
	userCount, _ := s.scheduleRepo.CountByUserID(schedule.UserID)
	if userCount >= MaxSchedulesPerUser {
		return nil, errors.New("该用户计划数量已达上限")
	}

	// 验证药品存在
	medicine, err := s.medicineRepo.GetByID(schedule.MedicineID)
	if err != nil || medicine.FamilyID != schedule.FamilyID {
		return nil, errors.New("药品不存在")
	}
	// 验证服药人是家庭成员
	if err := s.checkFamilyAccess(schedule.UserID, schedule.FamilyID); err != nil {
		return nil, errors.New("服药人不是家庭成员")
	}

	schedule.CreatedBy = operatorID
	if schedule.StartDate.IsZero() {
		schedule.StartDate = time.Now()
	}

	if err := s.scheduleRepo.Create(schedule); err != nil {
		return nil, err
	}

	// 生成今日的服药记录（使用防重复版本）
	s.generateLogsForScheduleDate(schedule, time.Now())

	// 重新查询以获取关联数据
	return s.scheduleRepo.GetByID(schedule.ID)
}

// GetByID 获取计划详情
func (s *ScheduleService) GetByID(userID, scheduleID string) (*model.Schedule, error) {
	schedule, err := s.scheduleRepo.GetByID(scheduleID)
	if err != nil {
		return nil, errors.New("计划不存在")
	}
	if err := s.checkFamilyAccess(userID, schedule.FamilyID); err != nil {
		return nil, err
	}
	return schedule, nil
}

// GetByFamilyID 获取家庭的所有用药计划
func (s *ScheduleService) GetByFamilyID(userID, familyID string) ([]model.Schedule, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, err
	}
	return s.scheduleRepo.GetByFamilyID(familyID)
}

// GetByUserID 获取用户的用药计划
func (s *ScheduleService) GetByUserID(userID string) ([]model.Schedule, error) {
	return s.scheduleRepo.GetByUserID(userID)
}

// Update 更新用药计划
func (s *ScheduleService) Update(operatorID string, schedule *model.Schedule) error {
	existing, err := s.scheduleRepo.GetByID(schedule.ID)
	if err != nil {
		return errors.New("计划不存在")
	}
	if err := s.checkFamilyAccess(operatorID, existing.FamilyID); err != nil {
		return err
	}

	// 校验服药时间格式
	if schedule.Times != "" {
		if _, err := s.validateTimes(schedule.Times); err != nil {
			return err
		}
	}

	// 保留不可修改字段
	schedule.FamilyID = existing.FamilyID
	schedule.MedicineID = existing.MedicineID
	schedule.UserID = existing.UserID
	schedule.CreatedBy = existing.CreatedBy
	schedule.CreatedAt = existing.CreatedAt
	schedule.StartDate = existing.StartDate
	return s.scheduleRepo.Update(schedule)
}

// Delete 删除用药计划（级联删除服药记录）
func (s *ScheduleService) Delete(userID, scheduleID string) error {
	schedule, err := s.scheduleRepo.GetByID(scheduleID)
	if err != nil {
		return errors.New("计划不存在")
	}
	if err := s.checkFamilyAccess(userID, schedule.FamilyID); err != nil {
		return err
	}
	return s.scheduleRepo.DeleteWithCascade(scheduleID)
}

// SetActive 启用/停用计划
func (s *ScheduleService) SetActive(userID, scheduleID string, active bool) error {
	schedule, err := s.scheduleRepo.GetByID(scheduleID)
	if err != nil {
		return errors.New("计划不存在")
	}
	if err := s.checkFamilyAccess(userID, schedule.FamilyID); err != nil {
		return err
	}
	return s.scheduleRepo.SetActive(scheduleID, active)
}

// ========== 服药记录 ==========

// GetTodayLogs 获取今日服药记录
func (s *ScheduleService) GetTodayLogs(userID string) ([]model.MedicationLog, error) {
	return s.scheduleRepo.GetTodayLogs(userID)
}

// GetFamilyTodayLogs 获取家庭今日服药记录
func (s *ScheduleService) GetFamilyTodayLogs(userID, familyID string) ([]model.MedicationLog, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, err
	}
	return s.scheduleRepo.GetFamilyTodayLogs(familyID)
}

// GetFamilyLogsByDate 获取家庭指定日期的服药记录
func (s *ScheduleService) GetFamilyLogsByDate(userID, familyID string, date time.Time) ([]model.MedicationLog, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, err
	}
	
	// 先尝试生成该日期的记录（如果还没生成）
	s.generateLogsForDate(familyID, date)
	
	return s.scheduleRepo.GetFamilyLogsByDate(familyID, date)
}

// generateLogsForDate 为指定日期生成服药记录
func (s *ScheduleService) generateLogsForDate(familyID string, date time.Time) {
	schedules, err := s.scheduleRepo.GetByFamilyID(familyID)
	if err != nil {
		return
	}
	
	for _, schedule := range schedules {
		s.generateLogsForScheduleDate(&schedule, date)
	}
}

// generateLogsForScheduleDate 为指定计划和日期生成服药记录
func (s *ScheduleService) generateLogsForScheduleDate(schedule *model.Schedule, date time.Time) {
	if !schedule.IsActive {
		return
	}

	// 检查是否在有效期内
	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.Local)
	startOnly := time.Date(schedule.StartDate.Year(), schedule.StartDate.Month(), schedule.StartDate.Day(), 0, 0, 0, 0, time.Local)
	
	if dateOnly.Before(startOnly) {
		return
	}
	if schedule.EndDate != nil {
		endOnly := time.Date(schedule.EndDate.Year(), schedule.EndDate.Month(), schedule.EndDate.Day(), 0, 0, 0, 0, time.Local)
		if dateOnly.After(endOnly) {
			return
		}
	}

	// 检查频率
	if !s.shouldTakeOnDate(schedule, dateOnly) {
		return
	}

	// 解析服药时间
	var times []string
	if err := json.Unmarshal([]byte(schedule.Times), &times); err != nil {
		return
	}

	// 获取该计划在该日期已有的记录
	existingLogs, _ := s.scheduleRepo.GetScheduleLogsByDate(schedule.ID, dateOnly)
	
	// 构建已存在时间的 map，使用 HH:MM 格式
	existingTimes := make(map[string]bool)
	for _, log := range existingLogs {
		// 提取小时和分钟，忽略时区问题
		timeStr := log.ScheduledAt.Format("15:04")
		existingTimes[timeStr] = true
	}

	// 只创建不存在的记录
	dateStr := dateOnly.Format("2006-01-02")
	for _, t := range times {
		if existingTimes[t] {
			continue // 已存在，跳过
		}
		
		scheduledAt, err := time.ParseInLocation("2006-01-02 15:04", dateStr+" "+t, time.Local)
		if err != nil {
			continue
		}
		
		log := model.MedicationLog{
			ScheduleID:  schedule.ID,
			MedicineID:  schedule.MedicineID,
			UserID:      schedule.UserID,
			FamilyID:    schedule.FamilyID,
			ScheduledAt: scheduledAt,
			Status:      "PENDING",
			Dosage:      schedule.Dosage,
		}
		s.scheduleRepo.CreateLog(&log)
		
		// 添加到已存在 map，防止同一次调用中重复创建
		existingTimes[t] = true
	}
}

// shouldTakeOnDate 检查指定日期是否需要服药
func (s *ScheduleService) shouldTakeOnDate(schedule *model.Schedule, date time.Time) bool {
	switch schedule.Frequency {
	case "DAILY":
		return true
	case "WEEKLY":
		var weekDays []int
		if err := json.Unmarshal([]byte(schedule.WeekDays), &weekDays); err != nil {
			return false
		}
		weekday := int(date.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		for _, d := range weekDays {
			if d == weekday {
				return true
			}
		}
		return false
	case "INTERVAL":
		if schedule.IntervalDays <= 0 {
			return true
		}
		daysSinceStart := int(date.Sub(schedule.StartDate).Hours() / 24)
		return daysSinceStart%schedule.IntervalDays == 0
	default:
		return true
	}
}

// GetFamilyLogsDateRange 获取家庭日期范围内的服药记录
func (s *ScheduleService) GetFamilyLogsDateRange(userID, familyID string, start, end time.Time) ([]model.MedicationLog, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, err
	}
	return s.scheduleRepo.GetFamilyLogsDateRange(familyID, start, end)
}

// GetFamilyMemberStats 获取家庭成员用药统计
func (s *ScheduleService) GetFamilyMemberStats(userID, familyID string, days int) ([]map[string]interface{}, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, err
	}

	// 获取家庭成员
	family, err := s.familyRepo.GetFamilyByID(familyID)
	if err != nil {
		return nil, err
	}

	end := time.Now()
	start := end.AddDate(0, 0, -days)

	var result []map[string]interface{}
	for _, member := range family.Members {
		logs, _ := s.scheduleRepo.GetLogsByDateRange(member.UserID, start, end)
		
		total := len(logs)
		taken := 0
		pending := 0
		missed := 0
		for _, log := range logs {
			switch log.Status {
			case "TAKEN":
				taken++
			case "PENDING":
				pending++
			case "MISSED":
				missed++
			}
		}

		rate := 0.0
		if total > 0 {
			rate = float64(taken) / float64(total) * 100
		}

		result = append(result, map[string]interface{}{
			"user_id":    member.UserID,
			"nickname":   member.User.Nickname,
			"avatar_url": member.User.AvatarURL,
			"total":      total,
			"taken":      taken,
			"pending":    pending,
			"missed":     missed,
			"compliance": rate,
		})
	}

	return result, nil
}

// TakeMedication 服药打卡
func (s *ScheduleService) TakeMedication(userID, logID string) error {
	log, err := s.scheduleRepo.GetLogByID(logID)
	if err != nil {
		return errors.New("记录不存在")
	}
	if log.UserID != userID {
		// 检查是否是家庭成员帮忙打卡
		if err := s.checkFamilyAccess(userID, log.FamilyID); err != nil {
			return errors.New("无权操作")
		}
	}
	// 允许补打卡：PENDING 和 MISSED 状态都可以打卡
	if log.Status != "PENDING" && log.Status != "MISSED" {
		return errors.New("该记录已处理")
	}

	now := time.Now()
	if err := s.scheduleRepo.UpdateLogStatus(logID, "TAKEN", &now); err != nil {
		return err
	}

	// 扣减库存
	s.medicineRepo.UpdateStock(log.MedicineID, -log.Dosage)

	// 增加积分和统计（每次服药 +10 积分）
	if s.rewardRepo != nil {
		// 计算连续天数
		streak := s.calculateStreak(log.UserID)
		// 使用新的统一方法记录服药
		s.rewardRepo.AddPoints(log.UserID, log.FamilyID, 10, "服药打卡", "")
		s.rewardRepo.UpdateStreak(log.UserID, log.FamilyID, streak)

		// 检查成就
		go s.checkAndUpdateAchievements(log.UserID, log.FamilyID)
	}

	return nil
}

// checkAndUpdateAchievements 检查并更新成就
func (s *ScheduleService) checkAndUpdateAchievements(userID, familyID string) {
	if s.rewardRepo == nil {
		return
	}
	
	// 获取用户积分数据
	points, err := s.rewardRepo.GetUserPointsByFamily(userID, familyID)
	if err != nil {
		return
	}
	
	// 检查成就
	for _, def := range model.AchievementDefs {
		var progress int
		switch def.Type {
		case "TOTAL":
			progress = points.TotalTaken
		case "STREAK":
			progress = points.MaxStreak
		}
		
		if progress >= def.Target {
			s.rewardRepo.UnlockAchievement(userID, def.ID)
		}
	}
}

// calculateStreak 计算连续服药天数
func (s *ScheduleService) calculateStreak(userID string) int {
	streak := 0
	today := time.Now()

	for i := 0; i < 365; i++ { // 最多检查一年
		date := today.AddDate(0, 0, -i)
		dateStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.Local)
		dateEnd := dateStart.Add(24 * time.Hour)

		// 获取该日期的服药记录
		logs, err := s.scheduleRepo.GetLogsByDateRange(userID, dateStart, dateEnd)
		if err != nil || len(logs) == 0 {
			// 如果是今天且没有记录，继续检查昨天
			if i == 0 {
				continue
			}
			break
		}

		// 检查是否全部完成
		allCompleted := true
		hasTaken := false
		for _, log := range logs {
			if log.Status == "TAKEN" {
				hasTaken = true
			} else if log.Status == "PENDING" {
				// 今天的待处理不算中断
				if i == 0 {
					continue
				}
				// 过去的待处理视为未完成
				allCompleted = false
			} else if log.Status == "SKIPPED" || log.Status == "MISSED" {
				allCompleted = false
			}
		}

		if hasTaken && allCompleted {
			streak++
		} else if i > 0 {
			// 不是今天且未全部完成，中断连续
			break
		}
	}

	return streak
}

// UpdateMissedLogs 更新漏服状态（将过期的 PENDING 更新为 MISSED）
func (s *ScheduleService) UpdateMissedLogs() (int64, error) {
	return s.scheduleRepo.UpdateMissedLogs()
}

// GetMissedLogsCount 获取漏服记录数量
func (s *ScheduleService) GetMissedLogsCount(userID string, days int) (int64, error) {
	end := time.Now()
	start := end.AddDate(0, 0, -days)
	return s.scheduleRepo.CountMissedLogs(userID, start, end)
}

// SkipMedication 跳过服药
func (s *ScheduleService) SkipMedication(userID, logID, reason string) error {
	log, err := s.scheduleRepo.GetLogByID(logID)
	if err != nil {
		return errors.New("记录不存在")
	}
	if log.UserID != userID {
		if err := s.checkFamilyAccess(userID, log.FamilyID); err != nil {
			return errors.New("无权操作")
		}
	}
	if log.Status != "PENDING" {
		return errors.New("该记录已处理")
	}

	log.Status = "SKIPPED"
	log.Notes = reason
	return s.scheduleRepo.UpdateLog(log)
}

// GenerateDailyLogs 生成每日服药记录（定时任务调用）
func (s *ScheduleService) GenerateDailyLogs(familyID string) error {
	schedules, err := s.scheduleRepo.GetByFamilyID(familyID)
	if err != nil {
		return err
	}
	for _, schedule := range schedules {
		s.generateTodayLogs(&schedule)
	}
	return nil
}

// generateTodayLogs 为计划生成今日服药记录
func (s *ScheduleService) generateTodayLogs(schedule *model.Schedule) {
	if !schedule.IsActive {
		return
	}

	today := time.Now()
	// 检查是否在有效期内
	if schedule.EndDate != nil && today.After(*schedule.EndDate) {
		return
	}
	if today.Before(schedule.StartDate) {
		return
	}

	// 检查频率
	if !s.shouldTakeToday(schedule, today) {
		return
	}

	// 解析服药时间
	var times []string
	if err := json.Unmarshal([]byte(schedule.Times), &times); err != nil {
		return
	}

	// 生成记录
	var logs []model.MedicationLog
	for _, t := range times {
		scheduledAt, err := time.Parse("2006-01-02 15:04", today.Format("2006-01-02")+" "+t)
		if err != nil {
			continue
		}
		logs = append(logs, model.MedicationLog{
			ScheduleID:  schedule.ID,
			MedicineID:  schedule.MedicineID,
			UserID:      schedule.UserID,
			FamilyID:    schedule.FamilyID,
			ScheduledAt: scheduledAt,
			Status:      "PENDING",
			Dosage:      schedule.Dosage,
		})
	}

	s.scheduleRepo.BatchCreateLogs(logs)
}

func (s *ScheduleService) shouldTakeToday(schedule *model.Schedule, today time.Time) bool {
	switch schedule.Frequency {
	case "DAILY":
		return true
	case "WEEKLY":
		var weekDays []int
		if err := json.Unmarshal([]byte(schedule.WeekDays), &weekDays); err != nil {
			return false
		}
		todayWeekday := int(today.Weekday())
		if todayWeekday == 0 {
			todayWeekday = 7 // 周日改为7
		}
		for _, d := range weekDays {
			if d == todayWeekday {
				return true
			}
		}
		return false
	case "INTERVAL":
		if schedule.IntervalDays <= 0 {
			return true
		}
		daysSinceStart := int(today.Sub(schedule.StartDate).Hours() / 24)
		return daysSinceStart%schedule.IntervalDays == 0
	default:
		return true
	}
}

// GetUserStats 获取用户服药统计
func (s *ScheduleService) GetUserStats(userID string, days int) (map[string]interface{}, error) {
	end := time.Now()
	start := end.AddDate(0, 0, -days)
	
	logs, err := s.scheduleRepo.GetLogsByDateRange(userID, start, end)
	if err != nil {
		return nil, err
	}

	total := len(logs)
	taken := 0
	skipped := 0
	missed := 0
	for _, log := range logs {
		switch log.Status {
		case "TAKEN":
			taken++
		case "SKIPPED":
			skipped++
		case "MISSED":
			missed++
		}
	}

	rate := 0.0
	if total > 0 {
		rate = float64(taken) / float64(total) * 100
	}

	return map[string]interface{}{
		"total":      total,
		"taken":      taken,
		"skipped":    skipped,
		"missed":     missed,
		"compliance": rate,
	}, nil
}
