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

type RouterBiz struct {
	db       *gorm.DB
	enforcer *casbin.Enforcer
}

func NewRouterBiz(db *gorm.DB, e *casbin.Enforcer) *RouterBiz {
	return &RouterBiz{db: db, enforcer: e}
}

// Create 创建路由
func (b *RouterBiz) Create(c *gin.Context) {
	var router models.Router
	if err := c.ShouldBindJSON(&router); err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}
	if err := b.db.Create(&router).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}
	response.SuccessCreated(c, router, nil)
}

// Delete 删除路由 + 级联删除 router_roles + 同步 Casbin 移除策略
func (b *RouterBiz) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "invalid id"})
		return
	}

	var router models.Router
	if err := b.db.Where("r_id = ?", id).First(&router).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 使用事务处理级联删除
	err = b.db.Transaction(func(tx *gorm.DB) error {
		// 1. 查询关联的 router_roles 记录
		var routerRoles []models.RouterRole
		if err := tx.Where("router_id = ?", id).Find(&routerRoles).Error; err != nil {
			return err
		}

		// 2. 移除对应 Casbin 策略
		for _, rr := range routerRoles {
			var role models.Role
			if err := tx.Where("role_id = ?", rr.RoleId).First(&role).Error; err != nil {
				slog.Error("find role failed", "roleId", rr.RoleId, "error", err)
				continue
			}
			if _, err := b.enforcer.RemovePolicy(role.RoleName, router.RUri, router.RMethod); err != nil {
				slog.Error("remove casbin policy failed", "role", role.RoleName, "uri", router.RUri, "method", router.RMethod, "error", err)
			}
		}

		// 3. 删除关联记录
		if err := tx.Where("router_id = ?", id).Delete(&models.RouterRole{}).Error; err != nil {
			return err
		}

		// 4. 删除路由记录
		if err := tx.Where("r_id = ?", id).Delete(&models.Router{}).Error; err != nil {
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

// Update 更新路由 + 同步 Casbin 策略
func (b *RouterBiz) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: "invalid id"})
		return
	}

	// 查询旧路由记录
	var oldRouter models.Router
	if err := b.db.Where("r_id = ?", id).First(&oldRouter).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 绑定新数据
	var newRouter models.Router
	if err := c.ShouldBindJSON(&newRouter); err != nil {
		response.BadRequest(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	// 如果 URI 或 Method 发生变更，同步 Casbin 策略
	if oldRouter.RUri != newRouter.RUri || oldRouter.RMethod != newRouter.RMethod {
		var routerRoles []models.RouterRole
		if err := b.db.Where("router_id = ?", id).Find(&routerRoles).Error; err != nil {
			response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
			return
		}

		for _, rr := range routerRoles {
			var role models.Role
			if err := b.db.Where("role_id = ?", rr.RoleId).First(&role).Error; err != nil {
				slog.Error("find role failed", "roleId", rr.RoleId, "error", err)
				continue
			}
			// 移除旧策略
			if _, err := b.enforcer.RemovePolicy(role.RoleName, oldRouter.RUri, oldRouter.RMethod); err != nil {
				slog.Error("remove old casbin policy failed", "error", err)
			}
			// 添加新策略
			if _, err := b.enforcer.AddPolicy(role.RoleName, newRouter.RUri, newRouter.RMethod); err != nil {
				slog.Error("add new casbin policy failed", "error", err)
			}
		}

		// 持久化策略
		if err := b.enforcer.SavePolicy(); err != nil {
			slog.Error("save casbin policy failed", "error", err)
		}
	}

	// 更新路由记录
	newRouter.RId = id
	if err := b.db.Model(&models.Router{}).Where("r_id = ?", id).Updates(&newRouter).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}

	response.Success(c, newRouter, nil)
}

// List 查询路由列表
func (b *RouterBiz) List(c *gin.Context) {
	var routers []models.Router
	if err := b.db.Find(&routers).Error; err != nil {
		response.InternalServerError(c, nil, &response.ResponseOption{Msg: err.Error()})
		return
	}
	response.Success(c, routers, nil)
}
