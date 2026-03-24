package models

// Router 路由模型，对应 routers 表
type Router struct {
	RId     int    `gorm:"column:r_id;primaryKey;autoIncrement" json:"r_id"`
	RName   string `gorm:"column:r_name;type:varchar(50);not null" json:"r_name" binding:"required"`
	RUri    string `gorm:"column:r_uri;type:varchar(500);not null" json:"r_uri" binding:"required"`
	RMethod string `gorm:"column:r_method;type:varchar(10);not null" json:"r_method" binding:"required"`
	RStatus int8   `gorm:"column:r_status;type:tinyint(3);default:1" json:"r_status"`
}

func (Router) TableName() string { return "routers" }
