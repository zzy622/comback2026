package service

import (
	"errors"

	"satchelcare-server/internal/model"
	"satchelcare-server/internal/repository"
)

// 药品模块常量
const (
	MaxMedicinesPerFamily = 200 // 每个家庭最多药品数
	MaxStockQuantity      = 99999 // 库存数量上限
	DefaultExpireDays     = 30  // 默认过期预警天数
)

type MedicineService struct {
	medicineRepo *repository.MedicineRepo
	familyRepo   *repository.FamilyRepo
}

func NewMedicineService(medicineRepo *repository.MedicineRepo, familyRepo *repository.FamilyRepo) *MedicineService {
	return &MedicineService{
		medicineRepo: medicineRepo,
		familyRepo:   familyRepo,
	}
}

// checkFamilyAccess 检查用户是否有权限访问该家庭
func (s *MedicineService) checkFamilyAccess(userID, familyID string) error {
	member, err := s.familyRepo.GetMemberByFamilyAndUser(familyID, userID)
	if err != nil || member == nil {
		return errors.New("无权访问该家庭")
	}
	return nil
}

// Create 创建药品
func (s *MedicineService) Create(userID string, m *model.Medicine) error {
	if err := s.checkFamilyAccess(userID, m.FamilyID); err != nil {
		return err
	}

	// 检查家庭药品数量上限
	count, err := s.medicineRepo.CountByFamilyID(m.FamilyID)
	if err != nil {
		return errors.New("查询药品数量失败")
	}
	if count >= MaxMedicinesPerFamily {
		return errors.New("该家庭药品数量已达上限")
	}

	// 校验库存数量
	if m.TotalStock < 0 {
		m.TotalStock = 0
	}
	if m.TotalStock > MaxStockQuantity {
		m.TotalStock = MaxStockQuantity
	}
	if m.StockAlert < 0 {
		m.StockAlert = 0
	}

	m.CreatedBy = userID
	m.CurrentStock = m.TotalStock
	return s.medicineRepo.Create(m)
}

// GetByID 获取药品详情
func (s *MedicineService) GetByID(userID, medicineID string) (*model.Medicine, error) {
	m, err := s.medicineRepo.GetByID(medicineID)
	if err != nil {
		return nil, errors.New("药品不存在")
	}
	if err := s.checkFamilyAccess(userID, m.FamilyID); err != nil {
		return nil, err
	}
	return m, nil
}

// GetByFamilyID 获取家庭的所有药品
func (s *MedicineService) GetByFamilyID(userID, familyID string) ([]model.Medicine, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, err
	}
	return s.medicineRepo.GetByFamilyID(familyID)
}

// Search 搜索药品
func (s *MedicineService) Search(userID, familyID, keyword string) ([]model.Medicine, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, err
	}
	if keyword == "" {
		return s.medicineRepo.GetByFamilyID(familyID)
	}
	return s.medicineRepo.Search(familyID, keyword)
}

// Update 更新药品
func (s *MedicineService) Update(userID string, m *model.Medicine) error {
	existing, err := s.medicineRepo.GetByID(m.ID)
	if err != nil {
		return errors.New("药品不存在")
	}
	if err := s.checkFamilyAccess(userID, existing.FamilyID); err != nil {
		return err
	}

	// 校验库存数量
	if m.TotalStock < 0 {
		m.TotalStock = 0
	}
	if m.TotalStock > MaxStockQuantity {
		m.TotalStock = MaxStockQuantity
	}
	if m.CurrentStock < 0 {
		m.CurrentStock = 0
	}
	if m.CurrentStock > MaxStockQuantity {
		m.CurrentStock = MaxStockQuantity
	}
	if m.StockAlert < 0 {
		m.StockAlert = 0
	}

	// 保留不可修改的字段
	m.FamilyID = existing.FamilyID
	m.CreatedBy = existing.CreatedBy
	m.CreatedAt = existing.CreatedAt
	return s.medicineRepo.Update(m)
}

// Delete 删除药品（级联删除关联数据）
func (s *MedicineService) Delete(userID, medicineID string) error {
	m, err := s.medicineRepo.GetByID(medicineID)
	if err != nil {
		return errors.New("药品不存在")
	}
	if err := s.checkFamilyAccess(userID, m.FamilyID); err != nil {
		return err
	}
	return s.medicineRepo.DeleteWithCascade(medicineID)
}

// BatchDelete 批量删除药品
func (s *MedicineService) BatchDelete(userID, familyID string, medicineIDs []string) error {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return err
	}
	// 验证所有药品都属于该家庭
	for _, id := range medicineIDs {
		m, err := s.medicineRepo.GetByID(id)
		if err != nil {
			continue
		}
		if m.FamilyID != familyID {
			return errors.New("部分药品不属于该家庭")
		}
	}
	return s.medicineRepo.BatchDelete(medicineIDs)
}

// UpdateStock 更新库存
func (s *MedicineService) UpdateStock(userID, medicineID string, delta int) error {
	m, err := s.medicineRepo.GetByID(medicineID)
	if err != nil {
		return errors.New("药品不存在")
	}
	if err := s.checkFamilyAccess(userID, m.FamilyID); err != nil {
		return err
	}
	return s.medicineRepo.UpdateStock(medicineID, delta)
}

// BatchUpdateStock 批量更新库存
func (s *MedicineService) BatchUpdateStock(userID, familyID string, updates map[string]int) error {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return err
	}
	return s.medicineRepo.BatchUpdateStock(updates)
}

// GetAlerts 获取预警信息（库存不足 + 即将过期）
func (s *MedicineService) GetAlerts(userID, familyID string, expireDays int) (map[string][]model.Medicine, error) {
	if err := s.checkFamilyAccess(userID, familyID); err != nil {
		return nil, err
	}

	if expireDays <= 0 {
		expireDays = DefaultExpireDays
	}

	lowStock, _ := s.medicineRepo.GetLowStock(familyID)
	expiring, _ := s.medicineRepo.GetExpiringSoon(familyID, expireDays)

	return map[string][]model.Medicine{
		"low_stock": lowStock,
		"expiring":  expiring,
	}, nil
}
