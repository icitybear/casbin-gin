package biz

import (
	"log/slog"

	"github.com/casbin/casbin/v2"
	"gorm.io/gorm"
)

// CasbinSync 负责启动时从数据库全量加载策略到 Casbin Enforcer
type CasbinSync struct {
	db       *gorm.DB
	enforcer *casbin.Enforcer
}

func NewCasbinSync(db *gorm.DB, e *casbin.Enforcer) *CasbinSync {
	return &CasbinSync{db: db, enforcer: e}
}

// policyRow 用于接收 router_roles JOIN routers JOIN roles 的查询结果
type policyRow struct {
	RoleName string
	RUri     string
	RMethod  string
}

// roleBindingRow 用于接收 user_roles JOIN users JOIN roles 的查询结果
type roleBindingRow struct {
	UserName string
	RoleName string
}

// LoadAll 清除现有策略，从数据库全量加载所有策略和角色绑定到 Enforcer
func (s *CasbinSync) LoadAll() error {
	// 1. 清除现有策略
	s.enforcer.ClearPolicy()

	// 2. 从 router_roles JOIN routers JOIN roles 加载所有策略
	var policies []policyRow
	err := s.db.Table("router_roles").
		Select("roles.role_name, routers.r_uri, routers.r_method").
		Joins("JOIN routers ON routers.r_id = router_roles.router_id").
		Joins("JOIN roles ON roles.role_id = router_roles.role_id").
		Scan(&policies).Error
	if err != nil {
		slog.Error("load policies from db failed", "error", err)
		return err
	}

	for _, p := range policies {
		if _, err := s.enforcer.AddPolicy(p.RoleName, p.RUri, p.RMethod); err != nil {
			slog.Error("add policy failed", "role", p.RoleName, "uri", p.RUri, "method", p.RMethod, "error", err)
			return err
		}
	}

	// 3. 从 user_roles JOIN users JOIN roles 加载所有角色绑定
	var bindings []roleBindingRow
	err = s.db.Table("user_roles").
		Select("users.user_name, roles.role_name").
		Joins("JOIN users ON users.user_id = user_roles.user_id").
		Joins("JOIN roles ON roles.role_id = user_roles.role_id").
		Scan(&bindings).Error
	if err != nil {
		slog.Error("load role bindings from db failed", "error", err)
		return err
	}

	for _, b := range bindings {
		if _, err := s.enforcer.AddRoleForUser(b.UserName, b.RoleName); err != nil {
			slog.Error("add role for user failed", "user", b.UserName, "role", b.RoleName, "error", err)
			return err
		}
	}

	// 4. 持久化策略
	if err := s.enforcer.SavePolicy(); err != nil {
		slog.Error("save policy failed", "error", err)
		return err
	}

	slog.Info("casbin policies loaded", "policies", len(policies), "bindings", len(bindings))
	return nil
}
