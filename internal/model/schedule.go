package model

import "time"

// Schedule 用药计划
type Schedule struct {
	ID           string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	FamilyID     string    `json:"family_id" gorm:"type:uuid;not null;index"`
	MedicineID   string    `json:"medicine_id" gorm:"type:uuid;not null;index"`
	UserID       string    `json:"user_id" gorm:"type:uuid;not null;index"` // 服药人
	CreatedBy    string    `json:"created_by" gorm:"type:uuid"`             // 创建人
	Dosage       int       `json:"dosage" gorm:"default:1"`                 // 每次服用数量
	Times        string    `json:"times" gorm:"not null"`                   // 服药时间 JSON ["08:00","12:00","20:00"]
	Frequency    string    `json:"frequency" gorm:"default:DAILY"`          // DAILY=每天 WEEKLY=每周 INTERVAL=间隔
	WeekDays     string    `json:"week_days"`                               // 周几服药 JSON [1,3,5] (1=周一)
	IntervalDays int       `json:"interval_days" gorm:"default:0"`          // 间隔天数
	StartDate    time.Time `json:"start_date"`                              // 开始日期
	EndDate      *time.Time `json:"end_date"`                               // 结束日期（可选）
	IsActive     bool      `json:"is_active" gorm:"default:true"`
	Notes        string    `json:"notes"`                                   // 备注
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Family   Family   `json:"-" gorm:"foreignKey:FamilyID"`
	Medicine Medicine `json:"medicine" gorm:"foreignKey:MedicineID"`
	User     User     `json:"user" gorm:"foreignKey:UserID"`
}

// MedicationLog 服药记录
type MedicationLog struct {
	ID          string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ScheduleID  string    `json:"schedule_id" gorm:"type:uuid;not null;index"`
	MedicineID  string    `json:"medicine_id" gorm:"type:uuid;not null;index"`
	UserID      string    `json:"user_id" gorm:"type:uuid;not null;index"` // 服药人
	FamilyID    string    `json:"family_id" gorm:"type:uuid;not null;index"`
	ScheduledAt time.Time `json:"scheduled_at" gorm:"not null;index"`      // 计划服药时间
	TakenAt     *time.Time `json:"taken_at"`                               // 实际服药时间
	Status      string    `json:"status" gorm:"default:PENDING"`           // PENDING=待服药 TAKEN=已服药 SKIPPED=跳过 MISSED=漏服
	Dosage      int       `json:"dosage"`                                  // 服用数量
	Notes       string    `json:"notes"`                                   // 备注
	CreatedAt   time.Time `json:"created_at"`

	Schedule Schedule `json:"-" gorm:"foreignKey:ScheduleID"`
	Medicine Medicine `json:"medicine" gorm:"foreignKey:MedicineID"`
	User     User     `json:"user" gorm:"foreignKey:UserID"`
}
