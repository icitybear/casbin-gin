package models

// Role 角色模型，对应 roles 表
type Role struct {
	RoleId      int    `gorm:"column:role_id;primaryKey;autoIncrement" json:"role_id"`
	RoleName    string `gorm:"column:role_name;type:varchar(50);not null" json:"role_name" binding:"required"`
	RolePid     int    `gorm:"column:role_pid;default:0" json:"role_pid"`
	RoleComment string `gorm:"column:role_comment;type:varchar(20)" json:"role_comment"`
}

func (Role) TableName() string { return "roles" }
