package service

import (
	"errors"
	"time"

	"satchelcare-server/internal/model"
	"satchelcare-server/internal/repository"
)

// 常量限制
const (
	MaxRewardsPerFamily = 50    // 每个家庭最多50个奖励
	MaxPointsValue      = 10000 // 单个奖励最大积分值
	MinPointsValue      = 1     // 单个奖励最小积分值
)

// 有效的图标列表
var ValidRewardIcons = map[string]bool{
	"Gift": true, "Star": true, "Heart": true, "Trophy": true,
	"Crown": true, "Medal": true, "Gem": true, "Sparkles": true,
	"Cake": true, "IceCream": true, "Pizza": true, "Cookie": true,
	"Gamepad": true, "Music": true, "Film": true, "Book": true,
	"Palette": true, "Bike": true, "Car": true, "Plane": true,
	"ShoppingBag": true, "Shirt": true, "Watch": true, "Headphones": true,
}

type RewardService struct {
	rewardRepo *repository.RewardRepo
	familyRepo *repository.FamilyRepo
}

func NewRewardService(rewardRepo *repository.RewardRepo, familyRepo *repository.FamilyRepo) *RewardService {
	return &RewardService{
		rewardRepo: rewardRepo,
		familyRepo: familyRepo,
	}
}

func (s *RewardService) checkFamilyAccess(userID, familyID string) error {
	member, err := s.familyRepo.GetMemberByFamilyAndUser(familyID, userID)
	if err != nil || member == nil {
		return errors.New("无权访问该家庭")
	}
	return nil
}

func (s *RewardService) checkAdmin(userID, familyID string) error {
	member, err := s.familyRepo.GetMemberByFamilyAndUser(familyID, userID)
	if err != nil || member == nil {
		return errors.New("无权访问该家庭")
	}
	if member.Role != "ADMIN" {
		return errors.New("需要管理员权限")
	}
	return nil
}

// ========== 奖励管理（管理员） ==========

// CreateReward 创建奖励项目
func (s *RewardService) CreateReward(operatorID string, reward *model.Reward) (*model.Reward, error) {
	if err := s.checkAdmin(operatorID, reward.FamilyID); err != nil {
		return nil, err
	}
	if reward.Name == "" {
		return nil, errors.New("奖励名称不能为空")
	}
	if reward.Points < MinPointsValue || reward.Points > MaxPointsValue {
		return nil, errors.New("积分必须在1-10000之间")
	}

	// 检查奖励数量限制
	count, err := s.rewardRepo.CountByFamilyID(reward.FamilyID)
	if err != nil {
		return nil, err
	}
	if count >= MaxRewardsPerFamily {
		return nil, errors.New("家庭奖励数量已达上限(50个)")
	}

	// 验证图标
	if reward.Icon == "" {
		reward.Icon = "Gift"
	} else if !ValidRewardIcons[reward.Icon] {
		reward.Icon = "Gift" // 无效图标使用默认
	}

	reward.CreatedBy = operatorID
	reward.IsActive = true

	if err := s.rewardRepo.Create(reward); err != nil {
		return nil, err
	}
	return reward, nil
}

// GetFamilyRewards 获取家庭奖励列表
func (s *RewardService) GetFamilyRewards(userID, familyID string, activeOnly bool) ([]model.Reward, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, err
	}
	if activeOnly {
		return s.rewardRepo.GetActiveByFamilyID(familyID)
	}
	return s.rewardRepo.GetByFamilyID(familyID)
}

// UpdateReward 更新奖励
func (s *RewardService) UpdateReward(operatorID string, reward *model.Reward) error {
	existing, err := s.rewardRepo.GetByID(reward.ID)
	if err != nil {
		return errors.New("奖励不存在")
	}
	if err := s.checkAdmin(operatorID, existing.FamilyID); err != nil {
		return err
	}

	if reward.Points < MinPointsValue || reward.Points > MaxPointsValue {
		return errors.New("积分必须在1-10000之间")
	}

	// 验证图标
	if reward.Icon != "" && !ValidRewardIcons[reward.Icon] {
		reward.Icon = existing.Icon // 保持原图标
	}

	existing.Name = reward.Name
	existing.Description = reward.Description
	existing.Points = reward.Points
	existing.Icon = reward.Icon
	existing.IsActive = reward.IsActive

	return s.rewardRepo.Update(existing)
}

// DeleteReward 删除奖励（级联删除兑换记录）
func (s *RewardService) DeleteReward(operatorID, rewardID string) error {
	reward, err := s.rewardRepo.GetByID(rewardID)
	if err != nil {
		return errors.New("奖励不存在")
	}
	if err := s.checkAdmin(operatorID, reward.FamilyID); err != nil {
		return err
	}
	return s.rewardRepo.DeleteWithCascade(rewardID)
}

// GetValidIcons 获取有效图标列表
func (s *RewardService) GetValidIcons() []string {
	icons := make([]string, 0, len(ValidRewardIcons))
	for icon := range ValidRewardIcons {
		icons = append(icons, icon)
	}
	return icons
}

// ========== 积分与兑换 ==========

// GetUserPoints 获取用户积分
func (s *RewardService) GetUserPoints(userID, familyID string) (*model.UserPoints, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, err
	}
	return s.rewardRepo.GetOrCreateUserPoints(userID, familyID)
}

// AddPoints 增加积分（服药完成时调用）
func (s *RewardService) AddPoints(userID, familyID string, amount int, reason string) error {
	if amount <= 0 || amount > MaxPointsValue {
		return errors.New("积分数量无效")
	}
	return s.rewardRepo.AddPoints(userID, familyID, amount, reason, "")
}

// RedeemReward 兑换奖励
func (s *RewardService) RedeemReward(userID, rewardID string) (*model.RewardRedemption, error) {
	reward, err := s.rewardRepo.GetByID(rewardID)
	if err != nil {
		return nil, errors.New("奖励不存在")
	}
	if !reward.IsActive {
		return nil, errors.New("该奖励已下架")
	}

	if err := s.checkFamilyAccess(userID, reward.FamilyID); err != nil {
		return nil, err
	}

	// 检查积分
	points, err := s.rewardRepo.GetOrCreateUserPoints(userID, reward.FamilyID)
	if err != nil {
		return nil, err
	}
	if points.Points < reward.Points {
		return nil, errors.New("积分不足")
	}

	// 创建兑换记录
	redemption := &model.RewardRedemption{
		RewardID: rewardID,
		UserID:   userID,
		FamilyID: reward.FamilyID,
		Points:   reward.Points,
		Status:   "PENDING",
	}
	if err := s.rewardRepo.CreateRedemption(redemption); err != nil {
		return nil, err
	}

	// 扣除积分（带事务）
	if err := s.rewardRepo.SpendPoints(userID, reward.FamilyID, reward.Points, "兑换奖励: "+reward.Name, redemption.ID); err != nil {
		// 删除兑换记录
		s.rewardRepo.DeleteRedemption(redemption.ID)
		return nil, errors.New("扣除积分失败")
	}

	// 重新查询以获取关联数据
	return s.rewardRepo.GetRedemptionByID(redemption.ID)
}

// GetUserRedemptions 获取用户兑换记录
func (s *RewardService) GetUserRedemptions(userID string) ([]model.RewardRedemption, error) {
	return s.rewardRepo.GetRedemptionsByUserID(userID)
}

// GetUserRedemptionsPaged 获取用户兑换记录（分页）
func (s *RewardService) GetUserRedemptionsPaged(userID string, page, pageSize int) ([]model.RewardRedemption, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	return s.rewardRepo.GetRedemptionsByUserIDPaged(userID, page, pageSize)
}

// GetFamilyRedemptions 获取家庭兑换记录（管理员）
func (s *RewardService) GetFamilyRedemptions(operatorID, familyID string) ([]model.RewardRedemption, error) {
	if err := s.checkFamilyAccess(operatorID, familyID); err != nil {
		return nil, err
	}
	return s.rewardRepo.GetRedemptionsByFamilyID(familyID)
}

// GetFamilyRedemptionsPaged 获取家庭兑换记录（分页）
func (s *RewardService) GetFamilyRedemptionsPaged(operatorID, familyID string, page, pageSize int) ([]model.RewardRedemption, int64, error) {
	if err := s.checkFamilyAccess(operatorID, familyID); err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	return s.rewardRepo.GetRedemptionsByFamilyIDPaged(familyID, page, pageSize)
}

// GetPendingRedemptions 获取待审批的兑换（管理员）
func (s *RewardService) GetPendingRedemptions(operatorID, familyID string) ([]model.RewardRedemption, error) {
	if err := s.checkAdmin(operatorID, familyID); err != nil {
		return nil, err
	}
	return s.rewardRepo.GetPendingRedemptionsByFamilyID(familyID)
}

// ApproveRedemption 批准兑换
func (s *RewardService) ApproveRedemption(operatorID, redemptionID string) error {
	redemption, err := s.rewardRepo.GetRedemptionByID(redemptionID)
	if err != nil {
		return errors.New("兑换记录不存在")
	}
	if err := s.checkAdmin(operatorID, redemption.FamilyID); err != nil {
		return err
	}
	if redemption.Status != "PENDING" {
		return errors.New("该兑换已处理")
	}

	now := time.Now()
	redemption.Status = "APPROVED"
	redemption.ApprovedBy = &operatorID
	redemption.ApprovedAt = &now

	return s.rewardRepo.UpdateRedemption(redemption)
}

// RejectRedemption 拒绝兑换（退还积分）
func (s *RewardService) RejectRedemption(operatorID, redemptionID, reason string) error {
	redemption, err := s.rewardRepo.GetRedemptionByID(redemptionID)
	if err != nil {
		return errors.New("兑换记录不存在")
	}
	if err := s.checkAdmin(operatorID, redemption.FamilyID); err != nil {
		return err
	}
	if redemption.Status != "PENDING" {
		return errors.New("该兑换已处理")
	}

	// 退还积分（带事务）
	if err := s.rewardRepo.RefundPoints(redemption.UserID, redemption.FamilyID, redemption.Points, "兑换被拒绝", redemptionID); err != nil {
		return errors.New("退还积分失败")
	}

	now := time.Now()
	redemption.Status = "REJECTED"
	redemption.ApprovedBy = &operatorID
	redemption.ApprovedAt = &now
	redemption.Notes = reason

	return s.rewardRepo.UpdateRedemption(redemption)
}

// MarkRedemptionUsed 标记奖励已使用
func (s *RewardService) MarkRedemptionUsed(operatorID, redemptionID string) error {
	redemption, err := s.rewardRepo.GetRedemptionByID(redemptionID)
	if err != nil {
		return errors.New("兑换记录不存在")
	}
	if err := s.checkAdmin(operatorID, redemption.FamilyID); err != nil {
		return err
	}
	if redemption.Status != "APPROVED" {
		return errors.New("该兑换未批准")
	}

	now := time.Now()
	redemption.Status = "USED"
	redemption.UsedAt = &now

	return s.rewardRepo.UpdateRedemption(redemption)
}

// GetFamilyPointsRanking 获取家庭积分排行
func (s *RewardService) GetFamilyPointsRanking(userID, familyID string) ([]model.UserPoints, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, err
	}
	return s.rewardRepo.GetFamilyPointsRanking(familyID)
}

// GetPointsHistory 获取积分历史
func (s *RewardService) GetPointsHistory(userID, familyID string, page, pageSize int) ([]model.PointsHistory, int64, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	return s.rewardRepo.GetPointsHistory(userID, familyID, page, pageSize)
}

// ========== Streak & Achievement ==========

// RecordMedicationTaken 记录服药并更新积分/成就
func (s *RewardService) RecordMedicationTaken(userID, familyID string, currentStreak, pointsEarned int) error {
	// 更新连续天数
	if err := s.rewardRepo.UpdateStreak(userID, familyID, currentStreak); err != nil {
		return err
	}

	// 增加积分
	if pointsEarned > 0 {
		if err := s.rewardRepo.AddPoints(userID, familyID, pointsEarned, "服药打卡", ""); err != nil {
			return err
		}
	}

	// 检查并解锁成就
	points, _ := s.rewardRepo.GetUserPointsByFamily(userID, familyID)
	if points != nil {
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

	return nil
}

// GetUserStreak 获取用户连续服药天数
func (s *RewardService) GetUserStreak(userID string) (int, error) {
	points, err := s.rewardRepo.GetUserPoints(userID)
	if err != nil {
		return 0, nil
	}
	return points.MaxStreak, nil
}

// GetUserAchievements 获取用户成就列表（包含进度）
func (s *RewardService) GetUserAchievements(userID string) ([]map[string]interface{}, error) {
	// 获取用户数据
	points, _ := s.rewardRepo.GetUserPoints(userID)
	totalTaken := 0
	maxStreak := 0
	if points != nil {
		totalTaken = points.TotalTaken
		maxStreak = points.MaxStreak
	}

	// 获取已解锁的成就
	unlocked, _ := s.rewardRepo.GetUserAchievements(userID)
	unlockedMap := make(map[string]time.Time)
	for _, a := range unlocked {
		unlockedMap[a.AchievementID] = a.UnlockedAt
	}

	// 构建成就列表
	var result []map[string]interface{}
	for _, def := range model.AchievementDefs {
		var progress int
		switch def.Type {
		case "TOTAL":
			progress = totalTaken
		case "STREAK":
			progress = maxStreak
		}
		if progress > def.Target {
			progress = def.Target
		}

		item := map[string]interface{}{
			"id":       def.ID,
			"name":     def.Name,
			"desc":     def.Desc,
			"icon":     def.Icon,
			"color":    def.Color,
			"target":   def.Target,
			"progress": progress,
			"unlocked": false,
		}

		if unlockedAt, ok := unlockedMap[def.ID]; ok {
			item["unlocked"] = true
			item["unlocked_at"] = unlockedAt
		}

		result = append(result, item)
	}

	return result, nil
}

// GetUserGameStats 获取用户游戏化统计（积分、连续天数、成就数）
func (s *RewardService) GetUserGameStats(userID, familyID string) (map[string]interface{}, error) {
	points, _ := s.rewardRepo.GetOrCreateUserPoints(userID, familyID)
	unlocked, _ := s.rewardRepo.GetUserAchievements(userID)

	return map[string]interface{}{
		"points":             points.Points,
		"total_earned":       points.TotalEarned,
		"total_taken":        points.TotalTaken,
		"max_streak":         points.MaxStreak,
		"achievements":       len(unlocked),
		"total_achievements": len(model.AchievementDefs),
	}, nil
}
