package models

// RouterRole 路由角色关联模型，对应 router_roles 表
type RouterRole struct {
	Id       int `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	RouterId int `gorm:"column:router_id;not null" json:"router_id" binding:"required"`
	RoleId   int `gorm:"column:role_id;not null" json:"role_id" binding:"required"`
}

func (RouterRole) TableName() string { return "router_roles" }
