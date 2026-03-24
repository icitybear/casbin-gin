package models

// User 用户模型，对应 users 表
type User struct {
	UserId   int    `gorm:"column:user_id;primaryKey;autoIncrement" json:"user_id"`
	UserName string `gorm:"column:user_name;type:varchar(50);not null" json:"user_name" binding:"required"`
}

func (User) TableName() string { return "users" }
