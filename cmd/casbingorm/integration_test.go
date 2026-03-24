package main

import (
	"bytes"
	"casbin-gin/internal/biz"
	"casbin-gin/internal/models"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// setupIntegrationDB 创建 SQLite 内存数据库并自动建表
func setupIntegrationDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.Router{}, &models.Role{}, &models.User{}, &models.RouterRole{}, &models.UserRole{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	return db
}

// setupIntegrationEnforcer 创建基于内存模型的 Casbin Enforcer
func setupIntegrationEnforcer(t *testing.T) *casbin.Enforcer {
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
	e, err := casbin.NewEnforcer(m)
	if err != nil {
		t.Fatalf("new enforcer: %v", err)
	}
	return e
}

// setupFullEngine 创建包含所有 API 路由组的 Gin 引擎，模拟 main.go 中的路由注册
func setupFullEngine(db *gorm.DB, e *casbin.Enforcer) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	routerBiz := biz.NewRouterBiz(db, e)
	roleBiz := biz.NewRoleBiz(db, e)
	userBiz := biz.NewUserBiz(db, e)
	userRoleBiz := biz.NewUserRoleBiz(db, e)
	routerRoleBiz := biz.NewRouterRoleBiz(db, e)

	routersAPI := r.Group("/api/routers")
	{
		routersAPI.POST("", routerBiz.Create)
		routersAPI.DELETE("/:id", routerBiz.Delete)
		routersAPI.PUT("/:id", routerBiz.Update)
		routersAPI.GET("", routerBiz.List)
	}

	rolesAPI := r.Group("/api/roles")
	{
		rolesAPI.POST("", roleBiz.Create)
		rolesAPI.DELETE("/:id", roleBiz.Delete)
		rolesAPI.PUT("/:id", roleBiz.Update)
		rolesAPI.GET("", roleBiz.List)
	}

	usersAPI := r.Group("/api/users")
	{
		usersAPI.POST("", userBiz.Create)
		usersAPI.DELETE("/:id", userBiz.Delete)
		usersAPI.PUT("/:id", userBiz.Update)
		usersAPI.GET("", userBiz.List)
	}

	userRolesAPI := r.Group("/api/user-roles")
	{
		userRolesAPI.POST("", userRoleBiz.Assign)
		userRolesAPI.DELETE("", userRoleBiz.Remove)
		userRolesAPI.GET("/:userId", userRoleBiz.ListByUser)
	}

	routerRolesAPI := r.Group("/api/router-roles")
	{
		routerRolesAPI.POST("", routerRoleBiz.Assign)
		routerRolesAPI.DELETE("", routerRoleBiz.Remove)
		routerRolesAPI.GET("/:roleId", routerRoleBiz.ListByRole)
	}

	return r
}

type integrationResp struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func doRequest(r http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func parseIntegrationResp(t *testing.T, w *httptest.ResponseRecorder) integrationResp {
	t.Helper()
	var resp integrationResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("parse response: %v, body: %s", err, w.Body.String())
	}
	return resp
}

// ==================== 路由管理集成测试 ====================

func TestIntegration_Routers_CreateBadRequest(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// 缺少必填字段
	w := doRequest(r, "POST", "/api/routers", map[string]any{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}

	// 只提供部分字段
	w = doRequest(r, "POST", "/api/routers", map[string]any{"r_name": "test"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestIntegration_Routers_DeleteInvalidId(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	w := doRequest(r, "DELETE", "/api/routers/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestIntegration_Routers_UpdateInvalidId(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	w := doRequest(r, "PUT", "/api/routers/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// ==================== 角色管理集成测试 ====================

func TestIntegration_Roles_CreateBadRequest(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	w := doRequest(r, "POST", "/api/roles", map[string]any{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestIntegration_Roles_DeleteChildDependency(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	db.Create(&models.Role{RoleId: 1, RoleName: "parent"})
	db.Create(&models.Role{RoleId: 2, RoleName: "child", RolePid: 1})

	w := doRequest(r, "DELETE", "/api/roles/1", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	resp := parseIntegrationResp(t, w)
	if resp.Msg != "存在子角色依赖，无法删除" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

func TestIntegration_Roles_DeleteInvalidId(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	w := doRequest(r, "DELETE", "/api/roles/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// ==================== 用户角色关联集成测试 ====================

func TestIntegration_UserRoles_AssignBadRequest(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// 缺少必填字段
	w := doRequest(r, "POST", "/api/user-roles", map[string]any{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestIntegration_UserRoles_AssignUserNotExist(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	db.Create(&models.Role{RoleId: 1, RoleName: "admin"})

	w := doRequest(r, "POST", "/api/user-roles", map[string]any{"user_id": 999, "role_id": 1})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	resp := parseIntegrationResp(t, w)
	if resp.Msg != "user_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

func TestIntegration_UserRoles_AssignRoleNotExist(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	db.Create(&models.User{UserId: 1, UserName: "alice"})

	w := doRequest(r, "POST", "/api/user-roles", map[string]any{"user_id": 1, "role_id": 999})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	resp := parseIntegrationResp(t, w)
	if resp.Msg != "role_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

// ==================== 路由角色关联集成测试 ====================

func TestIntegration_RouterRoles_AssignBadRequest(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	w := doRequest(r, "POST", "/api/router-roles", map[string]any{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestIntegration_RouterRoles_AssignRouterNotExist(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	db.Create(&models.Role{RoleId: 1, RoleName: "admin"})

	w := doRequest(r, "POST", "/api/router-roles", map[string]any{"router_id": 999, "role_id": 1})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	resp := parseIntegrationResp(t, w)
	if resp.Msg != "router_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

func TestIntegration_RouterRoles_AssignRoleNotExist(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	db.Create(&models.Router{RId: 1, RName: "test", RUri: "/test", RMethod: "GET"})

	w := doRequest(r, "POST", "/api/router-roles", map[string]any{"router_id": 1, "role_id": 999})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	resp := parseIntegrationResp(t, w)
	if resp.Msg != "role_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

// ==================== 端到端流程集成测试 ====================

// TestIntegration_FullRBACFlow 测试完整的 RBAC 流程：
// 创建路由 → 创建角色 → 创建用户 → 分配路由给角色 → 分配角色给用户 → 验证 Casbin 策略 → 清理
func TestIntegration_FullRBACFlow(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// 1. 创建路由
	w := doRequest(r, "POST", "/api/routers", map[string]any{
		"r_name": "get-orders", "r_uri": "/api/orders", "r_method": "GET",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create router: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdRouter models.Router
	resp := parseIntegrationResp(t, w)
	json.Unmarshal(resp.Data, &createdRouter)

	// 2. 创建角色
	w = doRequest(r, "POST", "/api/roles", map[string]any{"role_name": "viewer"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create role: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdRole models.Role
	resp = parseIntegrationResp(t, w)
	json.Unmarshal(resp.Data, &createdRole)

	// 3. 创建用户
	w = doRequest(r, "POST", "/api/users", map[string]any{"user_name": "testuser"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create user: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdUser models.User
	resp = parseIntegrationResp(t, w)
	json.Unmarshal(resp.Data, &createdUser)

	// 4. 为角色分配路由
	w = doRequest(r, "POST", "/api/router-roles", map[string]any{
		"router_id": createdRouter.RId, "role_id": createdRole.RoleId,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("assign router-role: expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// 5. 为用户分配角色
	w = doRequest(r, "POST", "/api/user-roles", map[string]any{
		"user_id": createdUser.UserId, "role_id": createdRole.RoleId,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("assign user-role: expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// 6. 验证 Casbin 策略已正确同步
	ok, err := e.Enforce("testuser", "/api/orders", "GET")
	if err != nil {
		t.Fatalf("enforce error: %v", err)
	}
	if !ok {
		t.Fatal("expected testuser to have access to /api/orders GET via viewer role")
	}

	// 7. 验证查询接口
	w = doRequest(r, "GET", "/api/routers", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list routers: expected 200, got %d", w.Code)
	}

	w = doRequest(r, "GET", "/api/roles", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list roles: expected 200, got %d", w.Code)
	}

	w = doRequest(r, "GET", "/api/users", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list users: expected 200, got %d", w.Code)
	}

	// 8. 查询角色的路由列表
	w = doRequest(r, "GET", "/api/router-roles/"+itoa(createdRole.RoleId), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list router-roles: expected 200, got %d", w.Code)
	}
	resp = parseIntegrationResp(t, w)
	var routers []models.Router
	json.Unmarshal(resp.Data, &routers)
	if len(routers) != 1 {
		t.Fatalf("expected 1 router for role, got %d", len(routers))
	}

	// 9. 查询用户的角色列表
	w = doRequest(r, "GET", "/api/user-roles/"+itoa(createdUser.UserId), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list user-roles: expected 200, got %d", w.Code)
	}
	resp = parseIntegrationResp(t, w)
	var roles []models.Role
	json.Unmarshal(resp.Data, &roles)
	if len(roles) != 1 {
		t.Fatalf("expected 1 role for user, got %d", len(roles))
	}

	// 10. 移除用户角色关联，验证 Casbin 策略更新
	w = doRequest(r, "DELETE", "/api/user-roles", map[string]any{
		"user_id": createdUser.UserId, "role_id": createdRole.RoleId,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("remove user-role: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	ok, _ = e.Enforce("testuser", "/api/orders", "GET")
	if ok {
		t.Fatal("expected testuser to lose access after role removal")
	}
}

// TestIntegration_DeleteRoleCascade 测试通过统一引擎删除角色时的级联清理
func TestIntegration_DeleteRoleCascade(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// 准备数据
	db.Create(&models.Router{RId: 1, RName: "r1", RUri: "/data", RMethod: "POST"})
	db.Create(&models.Role{RoleId: 1, RoleName: "editor"})
	db.Create(&models.User{UserId: 1, UserName: "bob"})
	db.Create(&models.RouterRole{Id: 1, RouterId: 1, RoleId: 1})
	db.Create(&models.UserRole{Id: 1, UserId: 1, RoleId: 1})
	e.AddPolicy("editor", "/data", "POST")
	e.AddRoleForUser("bob", "editor")

	// 删除角色
	w := doRequest(r, "DELETE", "/api/roles/1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// 验证关联记录已清理
	var rrCount, urCount int64
	db.Model(&models.RouterRole{}).Count(&rrCount)
	db.Model(&models.UserRole{}).Count(&urCount)
	if rrCount != 0 {
		t.Fatalf("expected 0 router_roles, got %d", rrCount)
	}
	if urCount != 0 {
		t.Fatalf("expected 0 user_roles, got %d", urCount)
	}

	// 验证 Casbin 策略已清理
	ok, _ := e.Enforce("editor", "/data", "POST")
	if ok {
		t.Fatal("expected policy to be removed after role deletion")
	}
	ok, _ = e.Enforce("bob", "/data", "POST")
	if ok {
		t.Fatal("expected bob to lose access after role deletion")
	}
}

func itoa(i int) string {
	return strconv.Itoa(i)
}
