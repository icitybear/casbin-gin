package models

// UserRole 用户角色关联模型，对应 user_roles 表
type UserRole struct {
	Id     int `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserId int `gorm:"column:user_id;not null" json:"user_id" binding:"required"`
	RoleId int `gorm:"column:role_id;not null" json:"role_id" binding:"required"`
}

func (UserRole) TableName() string { return "user_roles" }
