package service

import (
	"crypto/rand"
	"errors"
	"math/big"
	"time"

	"satchelcare-server/internal/model"
	"satchelcare-server/internal/repository"

	"gorm.io/gorm"
)

type FamilyService struct {
	familyRepo *repository.FamilyRepo
}

func NewFamilyService(familyRepo *repository.FamilyRepo) *FamilyService {
	return &FamilyService{familyRepo: familyRepo}
}

// 家庭成员数量限制
const MaxFamilyMembers = 20
// 用户加入家庭数量限制
const MaxUserFamilies = 10

// CreateFamily 创建家庭，创建者自动成为管理员
func (s *FamilyService) CreateFamily(userID, name string) (*model.Family, error) {
	if name == "" {
		return nil, errors.New("家庭名称不能为空")
	}

	// 检查用户加入的家庭数量
	count, _ := s.familyRepo.CountUserFamilies(userID)
	if count >= MaxUserFamilies {
		return nil, errors.New("最多只能加入10个家庭")
	}

	family := &model.Family{
		Name:      name,
		CreatorID: userID,
	}
	if err := s.familyRepo.CreateFamily(family); err != nil {
		return nil, err
	}

	// 创建者加入为管理员
	member := &model.FamilyMember{
		FamilyID: family.ID,
		UserID:   userID,
		Role:     "ADMIN",
	}
	if err := s.familyRepo.AddMember(member); err != nil {
		return nil, err
	}

	return family, nil
}

// GetUserFamilies 获取用户所属的所有家庭
func (s *FamilyService) GetUserFamilies(userID string) ([]map[string]interface{}, error) {
	families, err := s.familyRepo.GetUserFamilies(userID)
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, f := range families {
		// 获取当前用户对这个家庭成员的备注
		remarks, _ := s.familyRepo.GetUserRemarks(f.ID, userID)
		remarkMap := make(map[string]string)
		for _, r := range remarks {
			remarkMap[r.ToUserID] = r.Remark
		}

		// 找出当前用户在这个家庭的角色
		var myRole string
		var members []map[string]interface{}
		for _, m := range f.Members {
			if m.UserID == userID {
				myRole = m.Role
			}
			// 使用当前用户设置的备注
			remark := remarkMap[m.UserID]
			members = append(members, map[string]interface{}{
				"user_id":    m.UserID,
				"username":   m.User.Username,
				"nickname":   m.User.Nickname,
				"avatar_url": m.User.AvatarURL,
				"user_role":  m.User.Role,
				"phone":      m.User.Phone,
				"role":       m.Role,
				"remark":     remark,
				"joined_at":  m.JoinedAt,
			})
		}
		result = append(result, map[string]interface{}{
			"id":         f.ID,
			"name":       f.Name,
			"creator_id": f.CreatorID,
			"my_role":    myRole,
			"members":    members,
			"created_at": f.CreatedAt,
		})
	}
	return result, nil
}

// UpdateFamilyName 修改家庭名称（仅管理员）
func (s *FamilyService) UpdateFamilyName(userID, familyID, name string) error {
	if err := s.checkAdmin(familyID, userID); err != nil {
		return err
	}
	if name == "" {
		return errors.New("家庭名称不能为空")
	}
	return s.familyRepo.UpdateFamilyName(familyID, name)
}

// DeleteFamily 解散家庭（仅创建者）
func (s *FamilyService) DeleteFamily(userID, familyID string) error {
	family, err := s.familyRepo.GetFamilyByID(familyID)
	if err != nil {
		return errors.New("家庭不存在")
	}
	if family.CreatorID != userID {
		return errors.New("只有创建者可以解散家庭")
	}
	return s.familyRepo.DeleteFamily(familyID)
}

// GenerateInviteCode 生成邀请码（仅管理员）
// expireDays: 有效期天数，默认1天，最多7天
func (s *FamilyService) GenerateInviteCode(userID, familyID string, expireDays int) (*model.FamilyInvite, error) {
	if err := s.checkAdmin(familyID, userID); err != nil {
		return nil, err
	}

	// 限制有效期范围
	if expireDays <= 0 {
		expireDays = 1
	}
	if expireDays > 7 {
		expireDays = 7
	}

	invite := &model.FamilyInvite{
		FamilyID:  familyID,
		Code:      randomCode(8),
		CreatedBy: userID,
		ExpiresAt: time.Now().Add(time.Duration(expireDays) * 24 * time.Hour),
	}
	if err := s.familyRepo.CreateInvite(invite); err != nil {
		return nil, err
	}
	return invite, nil
}

// JoinByCode 通过邀请码加入家庭（使用事务防止并发问题）
func (s *FamilyService) JoinByCode(userID, code string) (*model.Family, error) {
	// 检查用户加入的家庭数量
	count, _ := s.familyRepo.CountUserFamilies(userID)
	if count >= MaxUserFamilies {
		return nil, errors.New("最多只能加入10个家庭")
	}

	var family *model.Family
	
	err := s.familyRepo.Transaction(func(tx *gorm.DB) error {
		// 在事务中获取并锁定邀请码
		invite, err := s.familyRepo.GetInviteByCodeForUpdate(tx, code)
		if err != nil {
			return errors.New("邀请码无效或已过期")
		}

		// 检查家庭成员数量
		memberCount, _ := s.familyRepo.CountFamilyMembers(invite.FamilyID)
		if memberCount >= MaxFamilyMembers {
			return errors.New("该家庭成员已满")
		}

		// 检查是否已是成员
		_, err = s.familyRepo.GetMemberByFamilyAndUser(invite.FamilyID, userID)
		if err == nil {
			return errors.New("你已经是这个家庭的成员了")
		}

		// 加入为普通成员
		member := &model.FamilyMember{
			FamilyID: invite.FamilyID,
			UserID:   userID,
			Role:     "MEMBER",
		}
		if err := s.familyRepo.AddMemberTx(tx, member); err != nil {
			return err
		}

		// 标记邀请码已使用
		if err := s.familyRepo.MarkInviteUsedTx(tx, invite.ID, userID); err != nil {
			return err
		}

		family, err = s.familyRepo.GetFamilyByID(invite.FamilyID)
		return err
	})

	if err != nil {
		return nil, err
	}
	return family, nil
}

// RemoveMember 移除成员（管理员可移除普通成员，成员可自己退出）
func (s *FamilyService) RemoveMember(operatorID, familyID, targetUserID string) error {
	// 自己退出
	if operatorID == targetUserID {
		// 检查是否是唯一管理员
		member, err := s.familyRepo.GetMemberByFamilyAndUser(familyID, operatorID)
		if err != nil {
			return errors.New("你不是这个家庭的成员")
		}
		if member.Role == "ADMIN" {
			count, _ := s.familyRepo.CountAdmins(familyID)
			if count <= 1 {
				return errors.New("你是唯一的管理员，请先转让管理员或解散家庭")
			}
		}
		return s.familyRepo.RemoveMember(familyID, targetUserID)
	}

	// 管理员移除他人
	if err := s.checkAdmin(familyID, operatorID); err != nil {
		return err
	}

	// 不能移除其他管理员
	target, err := s.familyRepo.GetMemberByFamilyAndUser(familyID, targetUserID)
	if err != nil {
		return errors.New("该用户不是家庭成员")
	}
	if target.Role == "ADMIN" {
		return errors.New("不能移除其他管理员")
	}

	return s.familyRepo.RemoveMember(familyID, targetUserID)
}

// SetMemberRole 设置成员角色（仅管理员）
func (s *FamilyService) SetMemberRole(operatorID, familyID, targetUserID, role string) error {
	if role != "ADMIN" && role != "MEMBER" {
		return errors.New("无效的角色")
	}
	if err := s.checkAdmin(familyID, operatorID); err != nil {
		return err
	}
	_, err := s.familyRepo.GetMemberByFamilyAndUser(familyID, targetUserID)
	if err != nil {
		return errors.New("该用户不是家庭成员")
	}
	return s.familyRepo.UpdateMemberRole(familyID, targetUserID, role)
}

// SetMemberRemark 设置成员备注（每个用户可以给其他成员设置不同备注）
func (s *FamilyService) SetMemberRemark(operatorID, familyID, targetUserID, remark string) error {
	// 检查操作者是否是家庭成员
	_, err := s.familyRepo.GetMemberByFamilyAndUser(familyID, operatorID)
	if err != nil {
		return errors.New("你不是这个家庭的成员")
	}
	// 检查目标是否是家庭成员
	_, err = s.familyRepo.GetMemberByFamilyAndUser(familyID, targetUserID)
	if err != nil {
		return errors.New("该用户不是家庭成员")
	}
	
	// 保存备注（upsert）
	memberRemark := &model.MemberRemark{
		FamilyID:   familyID,
		FromUserID: operatorID,
		ToUserID:   targetUserID,
		Remark:     remark,
	}
	return s.familyRepo.SetMemberRemark(memberRemark)
}

// GetMemberDetail 获取成员详情（包括用药情况等）
func (s *FamilyService) GetMemberDetail(operatorID, familyID, targetUserID string) (map[string]interface{}, error) {
	// 检查操作者是否是家庭成员
	_, err := s.familyRepo.GetMemberByFamilyAndUser(familyID, operatorID)
	if err != nil {
		return nil, errors.New("你不是这个家庭的成员")
	}
	// 获取目标成员信息
	member, err := s.familyRepo.GetMemberWithUser(familyID, targetUserID)
	if err != nil {
		return nil, errors.New("该用户不是家庭成员")
	}

	// 获取当前用户对该成员的备注
	var remark string
	remarkObj, err := s.familyRepo.GetMemberRemark(familyID, operatorID, targetUserID)
	if err == nil {
		remark = remarkObj.Remark
	}

	return map[string]interface{}{
		"user_id":    member.UserID,
		"username":   member.User.Username,
		"nickname":   member.User.Nickname,
		"avatar_url": member.User.AvatarURL,
		"user_role":  member.User.Role,
		"phone":      member.User.Phone,
		"role":       member.Role,
		"remark":     remark,
		"joined_at":  member.JoinedAt,
	}, nil
}

func (s *FamilyService) checkAdmin(familyID, userID string) error {
	member, err := s.familyRepo.GetMemberByFamilyAndUser(familyID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("你不是这个家庭的成员")
		}
		return err
	}
	if member.Role != "ADMIN" {
		return errors.New("需要管理员权限")
	}
	return nil
}

func randomCode(n int) string {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, n)
	for i := range b {
		num, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		b[i] = chars[num.Int64()]
	}
	return string(b)
}
