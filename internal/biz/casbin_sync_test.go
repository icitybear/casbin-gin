package biz

import (
	"casbin-gin/internal/models"
	"os"
	"path/filepath"
	"testing"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	fileadapter "github.com/casbin/casbin/v2/persist/file-adapter"
)

// setupSyncEnforcer 创建带文件适配器的 Enforcer，使 SavePolicy 可正常工作
func setupSyncEnforcer(t *testing.T) *casbin.Enforcer {
	t.Helper()
	m, err := model.NewModelFromString(`
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act
`)
	if err != nil {
		t.Fatalf("new model: %v", err)
	}

	tmpDir := t.TempDir()
	policyFile := filepath.Join(tmpDir, "policy.csv")
	os.WriteFile(policyFile, []byte(""), 0644)

	a := fileadapter.NewAdapter(policyFile)
	e, err := casbin.NewEnforcer(m, a)
	if err != nil {
		t.Fatalf("new enforcer: %v", err)
	}
	return e
}

// ==================== CasbinSync Tests ====================

func TestCasbinSync_LoadAll_PoliciesAndBindings(t *testing.T) {
	db := setupTestDB(t)
	e := setupSyncEnforcer(t)

	// 准备数据：2 个路由、2 个角色、2 个用户
	db.Create(&models.Router{RId: 1, RName: "r1", RUri: "/api/orders", RMethod: "GET"})
	db.Create(&models.Router{RId: 2, RName: "r2", RUri: "/api/orders", RMethod: "POST"})
	db.Create(&models.Role{RoleId: 1, RoleName: "viewer"})
	db.Create(&models.Role{RoleId: 2, RoleName: "editor"})
	db.Create(&models.User{UserId: 1, UserName: "alice"})
	db.Create(&models.User{UserId: 2, UserName: "bob"})

	// 创建关联：viewer->GET, editor->GET+POST
	db.Create(&models.RouterRole{Id: 1, RouterId: 1, RoleId: 1})
	db.Create(&models.RouterRole{Id: 2, RouterId: 1, RoleId: 2})
	db.Create(&models.RouterRole{Id: 3, RouterId: 2, RoleId: 2})

	// 创建用户角色绑定：alice->viewer, bob->editor
	db.Create(&models.UserRole{Id: 1, UserId: 1, RoleId: 1})
	db.Create(&models.UserRole{Id: 2, UserId: 2, RoleId: 2})

	sync := NewCasbinSync(db, e)
	if err := sync.LoadAll(); err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	// 验证策略数量：3 条 policy（viewer-GET, editor-GET, editor-POST）
	policies, _ := e.GetPolicy()
	if len(policies) != 3 {
		t.Fatalf("expected 3 policies, got %d: %v", len(policies), policies)
	}

	// 验证角色绑定
	aliceRoles, _ := e.GetRolesForUser("alice")
	if len(aliceRoles) != 1 || aliceRoles[0] != "viewer" {
		t.Fatalf("expected alice to have [viewer], got %v", aliceRoles)
	}
	bobRoles, _ := e.GetRolesForUser("bob")
	if len(bobRoles) != 1 || bobRoles[0] != "editor" {
		t.Fatalf("expected bob to have [editor], got %v", bobRoles)
	}

	// 验证实际权限执行
	ok, _ := e.Enforce("alice", "/api/orders", "GET")
	if !ok {
		t.Fatal("alice (viewer) should access GET /api/orders")
	}
	ok, _ = e.Enforce("alice", "/api/orders", "POST")
	if ok {
		t.Fatal("alice (viewer) should NOT access POST /api/orders")
	}
	ok, _ = e.Enforce("bob", "/api/orders", "POST")
	if !ok {
		t.Fatal("bob (editor) should access POST /api/orders")
	}
}

func TestCasbinSync_LoadAll_ClearsPreviousPolicies(t *testing.T) {
	db := setupTestDB(t)
	e := setupSyncEnforcer(t)

	// 预先添加一条不在数据库中的策略
	e.AddPolicy("ghost", "/secret", "GET")

	// 数据库中只有一条关联
	db.Create(&models.Router{RId: 1, RName: "r1", RUri: "/api/data", RMethod: "GET"})
	db.Create(&models.Role{RoleId: 1, RoleName: "reader"})
	db.Create(&models.User{UserId: 1, UserName: "alice"})
	db.Create(&models.RouterRole{Id: 1, RouterId: 1, RoleId: 1})
	db.Create(&models.UserRole{Id: 1, UserId: 1, RoleId: 1})

	sync := NewCasbinSync(db, e)
	if err := sync.LoadAll(); err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	// 旧 p 策略应被 ClearPolicy 清除，只剩数据库中的 1 条
	policies, _ := e.GetPolicy()
	if len(policies) != 1 {
		t.Fatalf("expected 1 policy after reload, got %d: %v", len(policies), policies)
	}

	// 验证 ghost 策略已不存在
	ok, _ := e.Enforce("ghost", "/secret", "GET")
	if ok {
		t.Fatal("expected ghost policy to be cleared")
	}
}

func TestCasbinSync_LoadAll_EmptyDatabase(t *testing.T) {
	db := setupTestDB(t)
	e := setupSyncEnforcer(t)

	// 预先添加策略
	e.AddPolicy("admin", "/test", "GET")

	sync := NewCasbinSync(db, e)
	if err := sync.LoadAll(); err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	// 空数据库 → 策略应全部清空
	policies, _ := e.GetPolicy()
	if len(policies) != 0 {
		t.Fatalf("expected 0 policies for empty db, got %d: %v", len(policies), policies)
	}
}
