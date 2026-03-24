package biz

import (
	"casbin-gin/internal/models"
	"casbin-gin/pkg/response"
	"log/slog"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RouterRoleBiz struct {
	db       *gorm.DB
	enforcer *casbin.Enforcer
}

func NewRouterRoleBiz(db *gorm.DB, e *casbin.Enforcer) *RouterRoleBiz {
	return &RouterRoleBiz{db: db, enforcer: e}
}

// Assign 为角色分配路由，创建关联记录并同步 Casbin 策略
func (b *RouterRoleBiz) Assign(c *gin.Context) {
	var rr models.RouterRole
	if err := c.ShouldBindJSON(&rr); err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 校验 router_id 是否存在
	var router models.Router
	if err := b.db.Where("r_id = ?", rr.RouterId).First(&router).Error; err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "router_id 不存在"})
		return
	}

	// 校验 role_id 是否存在
	var role models.Role
	if err := b.db.Where("role_id = ?", rr.RoleId).First(&role).Error; err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "role_id 不存在"})
		return
	}

	// 创建关联记录
	if err := b.db.Create(&rr).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 同步 Casbin 策略
	if _, err := b.enforcer.AddPolicy(role.RoleName, router.RUri, router.RMethod); err != nil {
		slog.Error("add casbin policy failed", "role", role.RoleName, "uri", router.RUri, "method", router.RMethod, "error", err)
	}

	response.SuccessCreated(c, rr, nil)
}

// Remove 移除角色的路由关联，删除记录并同步 Casbin 策略
func (b *RouterRoleBiz) Remove(c *gin.Context) {
	var rr models.RouterRole
	if err := c.ShouldBindJSON(&rr); err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 查询 router 信息用于 Casbin 策略移除
	var router models.Router
	if err := b.db.Where("r_id = ?", rr.RouterId).First(&router).Error; err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "router_id 不存在"})
		return
	}

	// 查询 role 信息用于 Casbin 策略移除
	var role models.Role
	if err := b.db.Where("role_id = ?", rr.RoleId).First(&role).Error; err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "role_id 不存在"})
		return
	}

	// 删除关联记录
	if err := b.db.Where("router_id = ? AND role_id = ?", rr.RouterId, rr.RoleId).Delete(&models.RouterRole{}).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 同步 Casbin 策略移除
	if _, err := b.enforcer.RemovePolicy(role.RoleName, router.RUri, router.RMethod); err != nil {
		slog.Error("remove casbin policy failed", "role", role.RoleName, "uri", router.RUri, "method", router.RMethod, "error", err)
	}

	response.Success(c, nil, &response.ResponseOption{Msg: "deleted"})
}

// ListByRole 查询角色的路由列表
func (b *RouterRoleBiz) ListByRole(c *gin.Context) {
	roleId := c.Param("roleId")

	var routers []models.Router
	if err := b.db.Table("routers").
		Joins("JOIN router_roles ON routers.r_id = router_roles.router_id").
		Where("router_roles.role_id = ?", roleId).
		Find(&routers).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	response.Success(c, routers, nil)
}
