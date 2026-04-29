package model

import "time"

type User struct {
	ID        string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Username  string    `json:"username" gorm:"uniqueIndex;size:32;not null"`
	Password  string    `json:"-" gorm:"not null"`
	Nickname  string    `json:"nickname" gorm:"size:32"`
	AvatarURL string    `json:"avatar_url" gorm:"size:255"`
	Role      string    `json:"role" gorm:"default:''"`
	Phone     string    `json:"phone" gorm:"size:20"`           // 手机号
	Age       int       `json:"age" gorm:"default:0"`           // 年龄
	Gender    string    `json:"gender" gorm:"size:10"`          // 性别: male/female/other
	Birthday  string    `json:"birthday" gorm:"size:10"`        // 生日: YYYY-MM-DD
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
