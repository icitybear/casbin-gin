package biz

import (
	"casbin-gin/internal/models"
	"casbin-gin/pkg/response"
	"log/slog"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserRoleBiz struct {
	db       *gorm.DB
	enforcer *casbin.Enforcer
}

func NewUserRoleBiz(db *gorm.DB, e *casbin.Enforcer) *UserRoleBiz {
	return &UserRoleBiz{db: db, enforcer: e}
}

// Assign 为用户分配角色，创建关联记录并同步 Casbin 角色绑定
func (b *UserRoleBiz) Assign(c *gin.Context) {
	var ur models.UserRole
	if err := c.ShouldBindJSON(&ur); err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 校验 user_id 是否存在
	var user models.User
	if err := b.db.Where("user_id = ?", ur.UserId).First(&user).Error; err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "user_id 不存在"})
		return
	}

	// 校验 role_id 是否存在
	var role models.Role
	if err := b.db.Where("role_id = ?", ur.RoleId).First(&role).Error; err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "role_id 不存在"})
		return
	}

	// 创建关联记录
	if err := b.db.Create(&ur).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 同步 Casbin 角色绑定
	if _, err := b.enforcer.AddRoleForUser(user.UserName, role.RoleName); err != nil {
		slog.Error("add role for user failed", "user", user.UserName, "role", role.RoleName, "error", err)
	}

	response.SuccessCreated(c, ur, nil)
}

// Remove 移除用户的角色关联，删除记录并同步 Casbin 角色绑定
func (b *UserRoleBiz) Remove(c *gin.Context) {
	var ur models.UserRole
	if err := c.ShouldBindJSON(&ur); err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 查询 user 信息用于 Casbin 角色移除
	var user models.User
	if err := b.db.Where("user_id = ?", ur.UserId).First(&user).Error; err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "user_id 不存在"})
		return
	}

	// 查询 role 信息用于 Casbin 角色移除
	var role models.Role
	if err := b.db.Where("role_id = ?", ur.RoleId).First(&role).Error; err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "role_id 不存在"})
		return
	}

	// 删除关联记录
	if err := b.db.Where("user_id = ? AND role_id = ?", ur.UserId, ur.RoleId).Delete(&models.UserRole{}).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 同步 Casbin 角色移除
	if _, err := b.enforcer.DeleteRoleForUser(user.UserName, role.RoleName); err != nil {
		slog.Error("delete role for user failed", "user", user.UserName, "role", role.RoleName, "error", err)
	}

	response.Success(c, nil, &response.ResponseOption{Msg: "deleted"})
}

// ListByUser 查询用户的角色列表
func (b *UserRoleBiz) ListByUser(c *gin.Context) {
	userId := c.Param("userId")

	var roles []models.Role
	if err := b.db.Table("roles").
		Joins("JOIN user_roles ON roles.role_id = user_roles.role_id").
		Where("user_roles.user_id = ?", userId).
		Find(&roles).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	response.Success(c, roles, nil)
}
