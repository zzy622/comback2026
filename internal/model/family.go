package model

import "time"

// Family 家庭
type Family struct {
	ID        string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name      string    `json:"name" gorm:"size:64;not null"`
	CreatorID string    `json:"creator_id" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Creator User           `json:"-" gorm:"foreignKey:CreatorID"`
	Members []FamilyMember `json:"members,omitempty" gorm:"foreignKey:FamilyID"`
}

// FamilyMember 家庭成员
type FamilyMember struct {
	ID       string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	FamilyID string    `json:"family_id" gorm:"not null"`
	UserID   string    `json:"user_id" gorm:"not null"`
	Role     string    `json:"role" gorm:"default:MEMBER"` // ADMIN | MEMBER
	JoinedAt time.Time `json:"joined_at" gorm:"autoCreateTime"`

	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// MemberRemark 成员备注（每个用户可以给其他成员设置不同的备注）
type MemberRemark struct {
	ID         string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	FamilyID   string    `json:"family_id" gorm:"not null;uniqueIndex:idx_member_remark"`
	FromUserID string    `json:"from_user_id" gorm:"not null;uniqueIndex:idx_member_remark"` // 设置备注的人
	ToUserID   string    `json:"to_user_id" gorm:"not null;uniqueIndex:idx_member_remark"`   // 被设置备注的人
	Remark     string    `json:"remark" gorm:"size:32"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// FamilyInvite 家庭邀请码
type FamilyInvite struct {
	ID        string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	FamilyID  string    `json:"family_id" gorm:"not null"`
	Code      string    `json:"code" gorm:"uniqueIndex;size:8;not null"`
	CreatedBy string    `json:"created_by" gorm:"not null"`
	Used      bool      `json:"used" gorm:"default:false"`
	UsedBy    string    `json:"used_by"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}
