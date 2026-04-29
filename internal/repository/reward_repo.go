package repository

import (
	"gorm.io/gorm"
	"satchelcare-server/internal/model"
)

type RewardRepo struct {
	db *gorm.DB
}

func NewRewardRepo(db *gorm.DB) *RewardRepo {
	return &RewardRepo{db: db}
}

// ========== Reward ==========

func (r *RewardRepo) Create(reward *model.Reward) error {
	return r.db.Create(reward).Error
}

func (r *RewardRepo) GetByID(id string) (*model.Reward, error) {
	var reward model.Reward
	err := r.db.Where("id = ?", id).First(&reward).Error
	return &reward, err
}

func (r *RewardRepo) GetByFamilyID(familyID string) ([]model.Reward, error) {
	var rewards []model.Reward
	err := r.db.Where("family_id = ?", familyID).Order("points ASC").Find(&rewards).Error
	return rewards, err
}

func (r *RewardRepo) GetActiveByFamilyID(familyID string) ([]model.Reward, error) {
	var rewards []model.Reward
	err := r.db.Where("family_id = ? AND is_active = true", familyID).Order("points ASC").Find(&rewards).Error
	return rewards, err
}

func (r *RewardRepo) CountByFamilyID(familyID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Reward{}).Where("family_id = ?", familyID).Count(&count).Error
	return count, err
}

func (r *RewardRepo) Update(reward *model.Reward) error {
	return r.db.Save(reward).Error
}

func (r *RewardRepo) Delete(id string) error {
	return r.db.Delete(&model.Reward{}, "id = ?", id).Error
}

// DeleteWithCascade 级联删除奖励及关联的兑换记录
func (r *RewardRepo) DeleteWithCascade(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 删除关联的兑换记录
		if err := tx.Where("reward_id = ?", id).Delete(&model.RewardRedemption{}).Error; err != nil {
			return err
		}
		// 删除奖励
		if err := tx.Delete(&model.Reward{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}

// ========== RewardRedemption ==========

func (r *RewardRepo) CreateRedemption(redemption *model.RewardRedemption) error {
	return r.db.Create(redemption).Error
}

func (r *RewardRepo) GetRedemptionByID(id string) (*model.RewardRedemption, error) {
	var redemption model.RewardRedemption
	err := r.db.Preload("Reward").Preload("User").Where("id = ?", id).First(&redemption).Error
	return &redemption, err
}

func (r *RewardRepo) GetRedemptionsByUserID(userID string) ([]model.RewardRedemption, error) {
	var redemptions []model.RewardRedemption
	err := r.db.Preload("Reward").Where("user_id = ?", userID).Order("created_at DESC").Find(&redemptions).Error
	return redemptions, err
}

// GetRedemptionsByUserIDPaged 分页获取用户兑换记录
func (r *RewardRepo) GetRedemptionsByUserIDPaged(userID string, page, pageSize int) ([]model.RewardRedemption, int64, error) {
	var redemptions []model.RewardRedemption
	var total int64

	r.db.Model(&model.RewardRedemption{}).Where("user_id = ?", userID).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Preload("Reward").Where("user_id = ?", userID).
		Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&redemptions).Error
	return redemptions, total, err
}

func (r *RewardRepo) GetRedemptionsByFamilyID(familyID string) ([]model.RewardRedemption, error) {
	var redemptions []model.RewardRedemption
	err := r.db.Preload("Reward").Preload("User").Where("family_id = ?", familyID).Order("created_at DESC").Find(&redemptions).Error
	return redemptions, err
}

// GetRedemptionsByFamilyIDPaged 分页获取家庭兑换记录
func (r *RewardRepo) GetRedemptionsByFamilyIDPaged(familyID string, page, pageSize int) ([]model.RewardRedemption, int64, error) {
	var redemptions []model.RewardRedemption
	var total int64

	r.db.Model(&model.RewardRedemption{}).Where("family_id = ?", familyID).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Preload("Reward").Preload("User").Where("family_id = ?", familyID).
		Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&redemptions).Error
	return redemptions, total, err
}

func (r *RewardRepo) GetPendingRedemptionsByFamilyID(familyID string) ([]model.RewardRedemption, error) {
	var redemptions []model.RewardRedemption
	err := r.db.Preload("Reward").Preload("User").Where("family_id = ? AND status = 'PENDING'", familyID).Order("created_at ASC").Find(&redemptions).Error
	return redemptions, err
}

func (r *RewardRepo) UpdateRedemption(redemption *model.RewardRedemption) error {
	return r.db.Save(redemption).Error
}

func (r *RewardRepo) DeleteRedemption(id string) error {
	return r.db.Delete(&model.RewardRedemption{}, "id = ?", id).Error
}

// ========== UserPoints ==========

func (r *RewardRepo) GetUserPoints(userID string) (*model.UserPoints, error) {
	var points model.UserPoints
	err := r.db.Where("user_id = ?", userID).First(&points).Error
	return &points, err
}

// GetUserPointsByFamily 获取用户在指定家庭的积分
func (r *RewardRepo) GetUserPointsByFamily(userID, familyID string) (*model.UserPoints, error) {
	var points model.UserPoints
	err := r.db.Where("user_id = ? AND family_id = ?", userID, familyID).First(&points).Error
	return &points, err
}

func (r *RewardRepo) GetOrCreateUserPoints(userID, familyID string) (*model.UserPoints, error) {
	var points model.UserPoints
	err := r.db.Where("user_id = ? AND family_id = ?", userID, familyID).First(&points).Error
	if err == gorm.ErrRecordNotFound {
		points = model.UserPoints{
			UserID:   userID,
			FamilyID: familyID,
			Points:   0,
		}
		err = r.db.Create(&points).Error
	}
	return &points, err
}

// AddPoints 增加积分（带事务和历史记录）
func (r *RewardRepo) AddPoints(userID, familyID string, amount int, reason, refID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 锁定记录防止并发
		var points model.UserPoints
		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where("user_id = ? AND family_id = ?", userID, familyID).First(&points).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				points = model.UserPoints{
					UserID:   userID,
					FamilyID: familyID,
					Points:   0,
				}
				if err := tx.Create(&points).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}

		// 更新积分
		points.Points += amount
		points.TotalEarned += amount
		if err := tx.Save(&points).Error; err != nil {
			return err
		}

		// 记录历史
		history := model.PointsHistory{
			UserID:   userID,
			FamilyID: familyID,
			Amount:   amount,
			Balance:  points.Points,
			Type:     "EARN",
			Reason:   reason,
			RefID:    refID,
		}
		return tx.Create(&history).Error
	})
}

// SpendPoints 消费积分（带事务和历史记录）
func (r *RewardRepo) SpendPoints(userID, familyID string, amount int, reason, refID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var points model.UserPoints
		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where("user_id = ? AND family_id = ?", userID, familyID).First(&points).Error; err != nil {
			return err
		}

		if points.Points < amount {
			return gorm.ErrRecordNotFound // 积分不足
		}

		points.Points -= amount
		points.TotalSpent += amount
		if err := tx.Save(&points).Error; err != nil {
			return err
		}

		history := model.PointsHistory{
			UserID:   userID,
			FamilyID: familyID,
			Amount:   -amount,
			Balance:  points.Points,
			Type:     "SPEND",
			Reason:   reason,
			RefID:    refID,
		}
		return tx.Create(&history).Error
	})
}

// RefundPoints 退还积分（带事务和历史记录）
func (r *RewardRepo) RefundPoints(userID, familyID string, amount int, reason, refID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var points model.UserPoints
		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where("user_id = ? AND family_id = ?", userID, familyID).First(&points).Error; err != nil {
			return err
		}

		points.Points += amount
		// 退还时减少已消费
		if points.TotalSpent >= amount {
			points.TotalSpent -= amount
		}
		if err := tx.Save(&points).Error; err != nil {
			return err
		}

		history := model.PointsHistory{
			UserID:   userID,
			FamilyID: familyID,
			Amount:   amount,
			Balance:  points.Points,
			Type:     "REFUND",
			Reason:   reason,
			RefID:    refID,
		}
		return tx.Create(&history).Error
	})
}

// UpdateStreak 更新连续天数和服药次数
func (r *RewardRepo) UpdateStreak(userID, familyID string, currentStreak int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var points model.UserPoints
		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where("user_id = ? AND family_id = ?", userID, familyID).First(&points).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				points = model.UserPoints{
					UserID:   userID,
					FamilyID: familyID,
				}
				if err := tx.Create(&points).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}

		points.TotalTaken++
		if currentStreak > points.MaxStreak {
			points.MaxStreak = currentStreak
		}
		return tx.Save(&points).Error
	})
}

// GetFamilyPointsRanking 获取家庭积分排行
func (r *RewardRepo) GetFamilyPointsRanking(familyID string) ([]model.UserPoints, error) {
	var ranking []model.UserPoints
	err := r.db.Preload("User").Where("family_id = ?", familyID).
		Order("points DESC").Find(&ranking).Error
	return ranking, err
}

// GetPointsHistory 获取积分历史（分页）
func (r *RewardRepo) GetPointsHistory(userID, familyID string, page, pageSize int) ([]model.PointsHistory, int64, error) {
	var history []model.PointsHistory
	var total int64

	query := r.db.Model(&model.PointsHistory{}).Where("user_id = ? AND family_id = ?", userID, familyID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&history).Error
	return history, total, err
}

// ========== Achievement ==========

func (r *RewardRepo) GetUserAchievements(userID string) ([]model.UserAchievement, error) {
	var achievements []model.UserAchievement
	err := r.db.Where("user_id = ?", userID).Find(&achievements).Error
	return achievements, err
}

func (r *RewardRepo) UnlockAchievement(userID, achievementID string) error {
	achievement := model.UserAchievement{
		UserID:        userID,
		AchievementID: achievementID,
	}
	// 使用 FirstOrCreate 避免重复
	return r.db.Where("user_id = ? AND achievement_id = ?", userID, achievementID).
		FirstOrCreate(&achievement).Error
}
