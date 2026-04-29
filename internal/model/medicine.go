package model

import "time"

// Medicine 药品信息（以家庭为单位）
type Medicine struct {
	ID           string     `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	FamilyID     string     `json:"family_id" gorm:"type:uuid;not null;index"`
	Name         string     `json:"name" gorm:"not null"`
	Dosage       string     `json:"dosage"`                    // 规格，如 "500mg"
	Unit         string     `json:"unit"`                      // 单位，如 "片"、"粒"、"ml"
	ImageURL     string     `json:"image_url"`                 // 药品图片
	TotalStock   int        `json:"total_stock"`               // 总库存
	CurrentStock int        `json:"current_stock"`             // 当前库存
	StockAlert   int        `json:"stock_alert" gorm:"default:5"` // 库存预警阈值
	ExpireDate   *time.Time `json:"expire_date"`               // 过期日期
	Category     string     `json:"category"`                  // 分类：处方药、非处方药、保健品等
	Notes        string     `json:"notes"`                     // 备注/用法说明
	CreatedBy    string     `json:"created_by" gorm:"type:uuid"` // 添加人
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Family Family `json:"-" gorm:"foreignKey:FamilyID"`
}

// MedicineCategory 药品分类常量
var MedicineCategories = []string{
	"处方药",
	"非处方药",
	"保健品",
	"中药",
	"外用药",
	"其他",
}
