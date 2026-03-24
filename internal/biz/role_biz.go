package biz

import (
	"casbin-gin/internal/models"
	"casbin-gin/pkg/response"
	"log/slog"
	"strconv"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RoleBiz struct {
	db       *gorm.DB
	enforcer *casbin.Enforcer
}

func NewRoleBiz(db *gorm.DB, e *casbin.Enforcer) *RoleBiz {
	return &RoleBiz{db: db, enforcer: e}
}

// Create 创建角色
func (b *RoleBiz) Create(c *gin.Context) {
	var role models.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}
	if err := b.db.Create(&role).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}
	response.SuccessCreated(c, role, nil)
}

// Delete 删除角色 + 检查子角色依赖 + 级联删除 router_roles 和 user_roles + 同步 Casbin
func (b *RoleBiz) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "invalid id"})
		return
	}

	var role models.Role
	if err := b.db.Where("role_id = ?", id).First(&role).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 检查是否存在子角色依赖
	var childCount int64
	if err := b.db.Model(&models.Role{}).Where("role_pid = ?", role.RoleId).Count(&childCount).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}
	if childCount > 0 {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "存在子角色依赖，无法删除"})
		return
	}

	// 使用事务处理级联删除
	err = b.db.Transaction(func(tx *gorm.DB) error {
		// 1. 查询关联的 router_roles 记录，移除对应 Casbin 策略
		var routerRoles []models.RouterRole
		if err := tx.Where("role_id = ?", id).Find(&routerRoles).Error; err != nil {
			return err
		}
		for _, rr := range routerRoles {
			var router models.Router
			if err := tx.Where("r_id = ?", rr.RouterId).First(&router).Error; err != nil {
				slog.Error("find router failed", "routerId", rr.RouterId, "error", err)
				continue
			}
			if _, err := b.enforcer.RemovePolicy(role.RoleName, router.RUri, router.RMethod); err != nil {
				slog.Error("remove casbin policy failed", "role", role.RoleName, "uri", router.RUri, "method", router.RMethod, "error", err)
			}
		}

		// 2. 删除 router_roles 关联记录
		if err := tx.Where("role_id = ?", id).Delete(&models.RouterRole{}).Error; err != nil {
			return err
		}

		// 3. 查询关联的 user_roles 记录，移除对应 Casbin 角色绑定
		var userRoles []models.UserRole
		if err := tx.Where("role_id = ?", id).Find(&userRoles).Error; err != nil {
			return err
		}
		for _, ur := range userRoles {
			var user models.User
			if err := tx.Where("user_id = ?", ur.UserId).First(&user).Error; err != nil {
				slog.Error("find user failed", "userId", ur.UserId, "error", err)
				continue
			}
			if _, err := b.enforcer.DeleteRoleForUser(user.UserName, role.RoleName); err != nil {
				slog.Error("delete role for user failed", "user", user.UserName, "role", role.RoleName, "error", err)
			}
		}

		// 4. 删除 user_roles 关联记录
		if err := tx.Where("role_id = ?", id).Delete(&models.UserRole{}).Error; err != nil {
			return err
		}

		// 5. 删除角色记录
		if err := tx.Where("role_id = ?", id).Delete(&models.Role{}).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	response.Success(c, nil, &response.ResponseOption{Msg: "deleted"})
}

// Update 更新角色
func (b *RoleBiz) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "invalid id"})
		return
	}

	var role models.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	role.RoleId = id
	if err := b.db.Model(&models.Role{}).Where("role_id = ?", id).Updates(&role).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	response.Success(c, role, nil)
}

// List 查询角色列表
func (b *RoleBiz) List(c *gin.Context) {
	var roles []models.Role
	if err := b.db.Find(&roles).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}
	response.Success(c, roles, nil)
}
