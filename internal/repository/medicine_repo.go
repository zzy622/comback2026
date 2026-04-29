package repository

import (
	"time"

	"gorm.io/gorm"
	"satchelcare-server/internal/model"
)

type MedicineRepo struct {
	db *gorm.DB
}

func NewMedicineRepo(db *gorm.DB) *MedicineRepo {
	return &MedicineRepo{db: db}
}

// Create 创建药品
func (r *MedicineRepo) Create(m *model.Medicine) error {
	return r.db.Create(m).Error
}

// GetByID 根据ID获取药品
func (r *MedicineRepo) GetByID(id string) (*model.Medicine, error) {
	var m model.Medicine
	if err := r.db.Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// GetByFamilyID 获取家庭的所有药品
func (r *MedicineRepo) GetByFamilyID(familyID string) ([]model.Medicine, error) {
	var medicines []model.Medicine
	err := r.db.Where("family_id = ?", familyID).Order("created_at DESC").Find(&medicines).Error
	return medicines, err
}

// CountByFamilyID 统计家庭药品数量
func (r *MedicineRepo) CountByFamilyID(familyID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Medicine{}).Where("family_id = ?", familyID).Count(&count).Error
	return count, err
}

// Search 搜索药品（按名称或分类）
func (r *MedicineRepo) Search(familyID, keyword string) ([]model.Medicine, error) {
	var medicines []model.Medicine
	err := r.db.Where("family_id = ? AND (name ILIKE ? OR category ILIKE ?)", familyID, "%"+keyword+"%", "%"+keyword+"%").
		Order("created_at DESC").Find(&medicines).Error
	return medicines, err
}

// Update 更新药品
func (r *MedicineRepo) Update(m *model.Medicine) error {
	return r.db.Save(m).Error
}

// Delete 删除药品（事务中使用）
func (r *MedicineRepo) Delete(id string) error {
	return r.db.Delete(&model.Medicine{}, "id = ?", id).Error
}

// DeleteWithCascade 级联删除药品及关联数据
func (r *MedicineRepo) DeleteWithCascade(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 删除关联的用药计划
		if err := tx.Where("medicine_id = ?", id).Delete(&model.Schedule{}).Error; err != nil {
			return err
		}
		// 删除关联的服药记录
		if err := tx.Where("medicine_id = ?", id).Delete(&model.MedicationLog{}).Error; err != nil {
			return err
		}
		// 删除药品
		if err := tx.Delete(&model.Medicine{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}

// BatchDelete 批量删除药品
func (r *MedicineRepo) BatchDelete(ids []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, id := range ids {
			if err := tx.Where("medicine_id = ?", id).Delete(&model.Schedule{}).Error; err != nil {
				return err
			}
			if err := tx.Where("medicine_id = ?", id).Delete(&model.MedicationLog{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Delete(&model.Medicine{}, "id IN ?", ids).Error; err != nil {
			return err
		}
		return nil
	})
}

// UpdateStock 更新库存（带校验，防止负数）
func (r *MedicineRepo) UpdateStock(id string, delta int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var m model.Medicine
		if err := tx.Where("id = ?", id).First(&m).Error; err != nil {
			return err
		}
		newStock := m.CurrentStock + delta
		if newStock < 0 {
			newStock = 0
		}
		return tx.Model(&model.Medicine{}).Where("id = ?", id).Update("current_stock", newStock).Error
	})
}

// BatchUpdateStock 批量更新库存
func (r *MedicineRepo) BatchUpdateStock(updates map[string]int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for id, delta := range updates {
			var m model.Medicine
			if err := tx.Where("id = ?", id).First(&m).Error; err != nil {
				continue
			}
			newStock := m.CurrentStock + delta
			if newStock < 0 {
				newStock = 0
			}
			if err := tx.Model(&model.Medicine{}).Where("id = ?", id).Update("current_stock", newStock).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetLowStock 获取库存不足的药品
func (r *MedicineRepo) GetLowStock(familyID string) ([]model.Medicine, error) {
	var medicines []model.Medicine
	err := r.db.Where("family_id = ? AND current_stock <= stock_alert", familyID).Find(&medicines).Error
	return medicines, err
}

// GetExpiringSoon 获取即将过期的药品（可配置天数，默认30天）
func (r *MedicineRepo) GetExpiringSoon(familyID string, days int) ([]model.Medicine, error) {
	if days <= 0 {
		days = 30
	}
	deadline := time.Now().AddDate(0, 0, days)
	var medicines []model.Medicine
	err := r.db.Where("family_id = ? AND expire_date IS NOT NULL AND expire_date <= ?", familyID, deadline).
		Order("expire_date ASC").Find(&medicines).Error
	return medicines, err
}
