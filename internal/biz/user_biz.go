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

type UserBiz struct {
	db       *gorm.DB
	enforcer *casbin.Enforcer
}

func NewUserBiz(db *gorm.DB, e *casbin.Enforcer) *UserBiz {
	return &UserBiz{db: db, enforcer: e}
}

// Create 创建用户
func (b *UserBiz) Create(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}
	if err := b.db.Create(&user).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}
	response.SuccessCreated(c, user, nil)
}

// Delete 删除用户 + 级联删除 user_roles + 同步 Casbin DeleteRoleForUser
func (b *UserBiz) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "invalid id"})
		return
	}

	var user models.User
	if err := b.db.Where("user_id = ?", id).First(&user).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 使用事务处理级联删除
	err = b.db.Transaction(func(tx *gorm.DB) error {
		// 1. 查询关联的 user_roles 记录，移除对应 Casbin 角色绑定
		var userRoles []models.UserRole
		if err := tx.Where("user_id = ?", id).Find(&userRoles).Error; err != nil {
			return err
		}
		for _, ur := range userRoles {
			var role models.Role
			if err := tx.Where("role_id = ?", ur.RoleId).First(&role).Error; err != nil {
				slog.Error("find role failed", "roleId", ur.RoleId, "error", err)
				continue
			}
			if _, err := b.enforcer.DeleteRoleForUser(user.UserName, role.RoleName); err != nil {
				slog.Error("delete role for user failed", "user", user.UserName, "role", role.RoleName, "error", err)
			}
		}

		// 2. 删除 user_roles 关联记录
		if err := tx.Where("user_id = ?", id).Delete(&models.UserRole{}).Error; err != nil {
			return err
		}

		// 3. 删除用户记录
		if err := tx.Where("user_id = ?", id).Delete(&models.User{}).Error; err != nil {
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

// Update 更新用户
func (b *UserBiz) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "invalid id"})
		return
	}

	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	user.UserId = id
	if err := b.db.Model(&models.User{}).Where("user_id = ?", id).Updates(&user).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	response.Success(c, user, nil)
}

// List 查询用户列表
func (b *UserBiz) List(c *gin.Context) {
	var users []models.User
	if err := b.db.Find(&users).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}
	response.Success(c, users, nil)
}
