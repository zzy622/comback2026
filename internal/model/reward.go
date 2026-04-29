package model

import "time"

// Reward 奖励项目（由家庭管理员设置）
type Reward struct {
	ID          string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	FamilyID    string    `json:"family_id" gorm:"type:uuid;not null;index"`
	Name        string    `json:"name" gorm:"size:64;not null"`        // 奖励名称
	Description string    `json:"description" gorm:"size:255"`         // 描述
	Points      int       `json:"points" gorm:"not null"`              // 所需积分
	Icon        string    `json:"icon" gorm:"size:32;default:'Gift'"` // 图标名称
	IsActive    bool      `json:"is_active" gorm:"default:true"`       // 是否启用
	CreatedBy   string    `json:"created_by" gorm:"type:uuid"`         // 创建人
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Family Family `json:"-" gorm:"foreignKey:FamilyID"`
}

// RewardRedemption 奖励兑换记录
type RewardRedemption struct {
	ID        string     `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	RewardID  string     `json:"reward_id" gorm:"type:uuid;not null;index"`
	UserID    string     `json:"user_id" gorm:"type:uuid;not null;index"` // 兑换人（儿童）
	FamilyID  string     `json:"family_id" gorm:"type:uuid;not null;index"`
	Points    int        `json:"points" gorm:"not null"`                  // 消耗积分
	Status    string     `json:"status" gorm:"default:'PENDING'"`         // PENDING=待确认 APPROVED=已批准 USED=已使用 REJECTED=已拒绝
	ApprovedBy *string   `json:"approved_by" gorm:"type:uuid"`            // 批准人
	ApprovedAt *time.Time `json:"approved_at"`                            // 批准时间
	UsedAt    *time.Time `json:"used_at"`                                 // 使用时间
	Notes     string     `json:"notes" gorm:"size:255"`                   // 备注
	CreatedAt time.Time  `json:"created_at"`

	Reward Reward `json:"reward" gorm:"foreignKey:RewardID"`
	User   User   `json:"user" gorm:"foreignKey:UserID"`
}

// UserPoints 用户积分（按家庭分开）
type UserPoints struct {
	ID          string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      string    `json:"user_id" gorm:"type:uuid;not null;uniqueIndex:idx_user_family_points"`
	FamilyID    string    `json:"family_id" gorm:"type:uuid;not null;uniqueIndex:idx_user_family_points"`
	Points      int       `json:"points" gorm:"default:0"`           // 当前积分
	TotalEarned int       `json:"total_earned" gorm:"default:0"`     // 累计获得
	TotalSpent  int       `json:"total_spent" gorm:"default:0"`      // 累计消费
	TotalTaken  int       `json:"total_taken" gorm:"default:0"`      // 累计服药次数
	MaxStreak   int       `json:"max_streak" gorm:"default:0"`       // 最长连续天数
	UpdatedAt   time.Time `json:"updated_at"`

	User User `json:"user" gorm:"foreignKey:UserID"`
}

// PointsHistory 积分变动历史
type PointsHistory struct {
	ID        string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `json:"user_id" gorm:"type:uuid;not null;index"`
	FamilyID  string    `json:"family_id" gorm:"type:uuid;not null;index"`
	Amount    int       `json:"amount" gorm:"not null"`              // 变动数量（正数增加，负数减少）
	Balance   int       `json:"balance" gorm:"not null"`             // 变动后余额
	Type      string    `json:"type" gorm:"size:32;not null"`        // EARN=获得 SPEND=消费 REFUND=退还
	Reason    string    `json:"reason" gorm:"size:128"`              // 变动原因
	RefID     string    `json:"ref_id" gorm:"type:uuid"`             // 关联ID（如兑换记录ID）
	CreatedAt time.Time `json:"created_at"`
}

// UserAchievement 用户成就
type UserAchievement struct {
	ID            string     `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID        string     `json:"user_id" gorm:"type:uuid;not null;index"`
	AchievementID string     `json:"achievement_id" gorm:"size:32;not null"` // 成就标识
	UnlockedAt    time.Time  `json:"unlocked_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

// Achievement 成就定义（静态配置）
type AchievementDef struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Desc     string `json:"desc"`
	Icon     string `json:"icon"`
	Color    string `json:"color"`
	Type     string `json:"type"`     // STREAK / TOTAL
	Target   int    `json:"target"`   // 目标值
}

// 成就配置
var AchievementDefs = []AchievementDef{
	{ID: "first_take", Name: "初出茅庐", Desc: "完成第一次服药打卡", Icon: "Star", Color: "#F59E0B", Type: "TOTAL", Target: 1},
	{ID: "streak_3", Name: "坚持不懈", Desc: "连续打卡3天", Icon: "Flame", Color: "#F97316", Type: "STREAK", Target: 3},
	{ID: "streak_7", Name: "健康卫士", Desc: "连续打卡7天", Icon: "Shield", Color: "#06B6D4", Type: "STREAK", Target: 7},
	{ID: "total_10", Name: "小小勇士", Desc: "累计完成10次服药", Icon: "Heart", Color: "#EC4899", Type: "TOTAL", Target: 10},
	{ID: "streak_14", Name: "闪电侠", Desc: "连续打卡14天", Icon: "Zap", Color: "#F59E0B", Type: "STREAK", Target: 14},
	{ID: "total_50", Name: "百发百中", Desc: "累计完成50次服药", Icon: "Target", Color: "#10B981", Type: "TOTAL", Target: 50},
	{ID: "streak_30", Name: "传奇勇者", Desc: "连续打卡30天", Icon: "Crown", Color: "#8B5CF6", Type: "STREAK", Target: 30},
	{ID: "total_100", Name: "健康大师", Desc: "累计完成100次服药", Icon: "Medal", Color: "#F59E0B", Type: "TOTAL", Target: 100},
}
