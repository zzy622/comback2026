package repository

import (
	"satchelcare-server/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FamilyRepo struct {
	db *gorm.DB
}

func NewFamilyRepo(db *gorm.DB) *FamilyRepo {
	return &FamilyRepo{db: db}
}

// Transaction 执行事务
func (r *FamilyRepo) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// ========== Family ==========

func (r *FamilyRepo) CreateFamily(family *model.Family) error {
	return r.db.Create(family).Error
}

func (r *FamilyRepo) GetFamilyByID(id string) (*model.Family, error) {
	var family model.Family
	err := r.db.Preload("Members.User").First(&family, "id = ?", id).Error
	return &family, err
}

func (r *FamilyRepo) UpdateFamilyName(id, name string) error {
	return r.db.Model(&model.Family{}).Where("id = ?", id).Update("name", name).Error
}

func (r *FamilyRepo) DeleteFamily(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 删除服药记录
		if err := tx.Delete(&model.MedicationLog{}, "family_id = ?", id).Error; err != nil {
			return err
		}
		// 删除用药计划
		if err := tx.Delete(&model.Schedule{}, "family_id = ?", id).Error; err != nil {
			return err
		}
		// 删除药品
		if err := tx.Delete(&model.Medicine{}, "family_id = ?", id).Error; err != nil {
			return err
		}
		// 删除奖励兑换记录
		if err := tx.Delete(&model.RewardRedemption{}, "family_id = ?", id).Error; err != nil {
			return err
		}
		// 删除奖励
		if err := tx.Delete(&model.Reward{}, "family_id = ?", id).Error; err != nil {
			return err
		}
		// 删除用户积分
		if err := tx.Delete(&model.UserPoints{}, "family_id = ?", id).Error; err != nil {
			return err
		}
		// 删除成员备注
		if err := tx.Delete(&model.MemberRemark{}, "family_id = ?", id).Error; err != nil {
			return err
		}
		// 删除家庭成员
		if err := tx.Delete(&model.FamilyMember{}, "family_id = ?", id).Error; err != nil {
			return err
		}
		// 删除邀请码
		if err := tx.Delete(&model.FamilyInvite{}, "family_id = ?", id).Error; err != nil {
			return err
		}
		// 删除家庭
		return tx.Delete(&model.Family{}, "id = ?", id).Error
	})
}

// ========== FamilyMember ==========

func (r *FamilyRepo) AddMember(member *model.FamilyMember) error {
	return r.db.Create(member).Error
}

func (r *FamilyRepo) AddMemberTx(tx *gorm.DB, member *model.FamilyMember) error {
	return tx.Create(member).Error
}

func (r *FamilyRepo) GetMemberByFamilyAndUser(familyID, userID string) (*model.FamilyMember, error) {
	var member model.FamilyMember
	err := r.db.Where("family_id = ? AND user_id = ?", familyID, userID).First(&member).Error
	return &member, err
}

func (r *FamilyRepo) GetUserFamilies(userID string) ([]model.Family, error) {
	var families []model.Family
	err := r.db.
		Joins("JOIN family_members ON family_members.family_id = families.id").
		Where("family_members.user_id = ?", userID).
		Preload("Members.User").
		Find(&families).Error
	return families, err
}

func (r *FamilyRepo) CountUserFamilies(userID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.FamilyMember{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *FamilyRepo) CountFamilyMembers(familyID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.FamilyMember{}).Where("family_id = ?", familyID).Count(&count).Error
	return count, err
}

func (r *FamilyRepo) RemoveMember(familyID, userID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 删除成员备注（该成员设置的和被设置的）
		if err := tx.Delete(&model.MemberRemark{}, "family_id = ? AND (from_user_id = ? OR to_user_id = ?)", familyID, userID, userID).Error; err != nil {
			return err
		}
		// 删除成员
		return tx.Delete(&model.FamilyMember{}, "family_id = ? AND user_id = ?", familyID, userID).Error
	})
}

func (r *FamilyRepo) UpdateMemberRole(familyID, userID, role string) error {
	return r.db.Model(&model.FamilyMember{}).
		Where("family_id = ? AND user_id = ?", familyID, userID).
		Update("role", role).Error
}

func (r *FamilyRepo) GetMemberWithUser(familyID, userID string) (*model.FamilyMember, error) {
	var member model.FamilyMember
	err := r.db.Preload("User").Where("family_id = ? AND user_id = ?", familyID, userID).First(&member).Error
	return &member, err
}

func (r *FamilyRepo) CountAdmins(familyID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.FamilyMember{}).Where("family_id = ? AND role = ?", familyID, "ADMIN").Count(&count).Error
	return count, err
}

// ========== FamilyInvite ==========

func (r *FamilyRepo) CreateInvite(invite *model.FamilyInvite) error {
	return r.db.Create(invite).Error
}

func (r *FamilyRepo) GetInviteByCode(code string) (*model.FamilyInvite, error) {
	var invite model.FamilyInvite
	err := r.db.Where("code = ? AND used = false AND expires_at > NOW()", code).First(&invite).Error
	return &invite, err
}

// GetInviteByCodeForUpdate 获取邀请码并加锁（用于事务）
func (r *FamilyRepo) GetInviteByCodeForUpdate(tx *gorm.DB, code string) (*model.FamilyInvite, error) {
	var invite model.FamilyInvite
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("code = ? AND used = false AND expires_at > NOW()", code).
		First(&invite).Error
	return &invite, err
}

func (r *FamilyRepo) MarkInviteUsed(id, usedBy string) error {
	return r.db.Model(&model.FamilyInvite{}).Where("id = ?", id).
		Updates(map[string]interface{}{"used": true, "used_by": usedBy}).Error
}

func (r *FamilyRepo) MarkInviteUsedTx(tx *gorm.DB, id, usedBy string) error {
	return tx.Model(&model.FamilyInvite{}).Where("id = ?", id).
		Updates(map[string]interface{}{"used": true, "used_by": usedBy}).Error
}

// ========== MemberRemark 成员备注（每个人可以给其他成员设置不同备注）==========

func (r *FamilyRepo) SetMemberRemark(remark *model.MemberRemark) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "family_id"}, {Name: "from_user_id"}, {Name: "to_user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"remark", "updated_at"}),
	}).Create(remark).Error
}

func (r *FamilyRepo) GetMemberRemark(familyID, fromUserID, toUserID string) (*model.MemberRemark, error) {
	var remark model.MemberRemark
	err := r.db.Where("family_id = ? AND from_user_id = ? AND to_user_id = ?", familyID, fromUserID, toUserID).First(&remark).Error
	return &remark, err
}

func (r *FamilyRepo) GetUserRemarks(familyID, fromUserID string) ([]model.MemberRemark, error) {
	var remarks []model.MemberRemark
	err := r.db.Where("family_id = ? AND from_user_id = ?", familyID, fromUserID).Find(&remarks).Error
	return remarks, err
}

// GetByUserID 获取用户所属的家庭列表
func (r *FamilyRepo) GetByUserID(userID string) ([]model.Family, error) {
	return r.GetUserFamilies(userID)
}

// IsMember 检查用户是否是家庭成员
func (r *FamilyRepo) IsMember(familyID, userID string) bool {
	var count int64
	r.db.Model(&model.FamilyMember{}).Where("family_id = ? AND user_id = ?", familyID, userID).Count(&count)
	return count > 0
}

// GetMembers 获取家庭成员列表
func (r *FamilyRepo) GetMembers(familyID string) ([]model.FamilyMember, error) {
	var members []model.FamilyMember
	err := r.db.Preload("User").Where("family_id = ?", familyID).Find(&members).Error
	return members, err
}
