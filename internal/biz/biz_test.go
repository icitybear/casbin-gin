package biz

import (
	"bytes"
	"casbin-gin/internal/models"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// setupTestDB 创建 SQLite 内存数据库并自动建表
func setupTestDB(t *testing.T) *gorm.DB {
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

// setupTestEnforcer 创建基于内存模型的 Casbin Enforcer
func setupTestEnforcer(t *testing.T) *casbin.Enforcer {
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

// performRequest 执行 HTTP 请求并返回 recorder
func performRequest(r http.Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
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

type jsonResp struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func parseResp(t *testing.T, w *httptest.ResponseRecorder) jsonResp {
	t.Helper()
	var resp jsonResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("parse response: %v, body: %s", err, w.Body.String())
	}
	return resp
}

// ==================== RouterBiz Tests ====================

func setupRouterEngine(db *gorm.DB, e *casbin.Enforcer) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	biz := NewRouterBiz(db, e)
	g := r.Group("/api/routers")
	g.POST("", biz.Create)
	g.DELETE("/:id", biz.Delete)
	g.PUT("/:id", biz.Update)
	g.GET("", biz.List)
	return r
}

func TestRouterBiz_Create_Success(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterEngine(db, e)

	w := performRequest(r, "POST", "/api/routers", map[string]interface{}{
		"r_name": "test-route", "r_uri": "/test", "r_method": "GET",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// 验证数据库中有记录
	var count int64
	db.Model(&models.Router{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 router, got %d", count)
	}
}

func TestRouterBiz_Create_BadRequest(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterEngine(db, e)

	// 缺少必填字段 r_name, r_uri, r_method
	w := performRequest(r, "POST", "/api/routers", map[string]interface{}{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRouterBiz_Delete_InvalidId(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterEngine(db, e)

	w := performRequest(r, "DELETE", "/api/routers/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRouterBiz_Delete_CascadeRouterRoles(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterEngine(db, e)

	// 准备数据
	db.Create(&models.Router{RId: 1, RName: "r1", RUri: "/api/test", RMethod: "GET"})
	db.Create(&models.Role{RoleId: 1, RoleName: "admin"})
	db.Create(&models.RouterRole{Id: 1, RouterId: 1, RoleId: 1})
	e.AddPolicy("admin", "/api/test", "GET")

	w := performRequest(r, "DELETE", "/api/routers/1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// 验证级联删除
	var rrCount int64
	db.Model(&models.RouterRole{}).Count(&rrCount)
	if rrCount != 0 {
		t.Fatalf("expected 0 router_roles, got %d", rrCount)
	}

	// 验证 Casbin 策略已移除
	ok, _ := e.Enforce("admin", "/api/test", "GET")
	if ok {
		t.Fatal("expected policy to be removed")
	}
}

func TestRouterBiz_Update_BadRequest(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterEngine(db, e)

	// invalid id
	w := performRequest(r, "PUT", "/api/routers/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestRouterBiz_List(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterEngine(db, e)

	db.Create(&models.Router{RName: "r1", RUri: "/a", RMethod: "GET"})
	db.Create(&models.Router{RName: "r2", RUri: "/b", RMethod: "POST"})

	w := performRequest(r, "GET", "/api/routers", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	resp := parseResp(t, w)
	var routers []models.Router
	json.Unmarshal(resp.Data, &routers)
	if len(routers) != 2 {
		t.Fatalf("expected 2 routers, got %d", len(routers))
	}
}

// ==================== RoleBiz Tests ====================

func setupRoleEngine(db *gorm.DB, e *casbin.Enforcer) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	biz := NewRoleBiz(db, e)
	g := r.Group("/api/roles")
	g.POST("", biz.Create)
	g.DELETE("/:id", biz.Delete)
	g.PUT("/:id", biz.Update)
	g.GET("", biz.List)
	return r
}

func TestRoleBiz_Create_Success(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRoleEngine(db, e)

	w := performRequest(r, "POST", "/api/roles", map[string]interface{}{
		"role_name": "admin",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRoleBiz_Create_BadRequest(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRoleEngine(db, e)

	// 缺少必填字段 role_name
	w := performRequest(r, "POST", "/api/roles", map[string]interface{}{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRoleBiz_Delete_ChildRoleDependency(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRoleEngine(db, e)

	// 创建父角色和子角色
	db.Create(&models.Role{RoleId: 1, RoleName: "parent"})
	db.Create(&models.Role{RoleId: 2, RoleName: "child", RolePid: 1})

	// 尝试删除父角色，应返回 400
	w := performRequest(r, "DELETE", "/api/roles/1", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for child dependency, got %d: %s", w.Code, w.Body.String())
	}

	resp := parseResp(t, w)
	if resp.Msg != "存在子角色依赖，无法删除" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

func TestRoleBiz_Delete_CascadeCleanup(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRoleEngine(db, e)

	// 准备数据
	db.Create(&models.Role{RoleId: 1, RoleName: "editor"})
	db.Create(&models.Router{RId: 1, RName: "r1", RUri: "/edit", RMethod: "POST"})
	db.Create(&models.User{UserId: 1, UserName: "alice"})
	db.Create(&models.RouterRole{Id: 1, RouterId: 1, RoleId: 1})
	db.Create(&models.UserRole{Id: 1, UserId: 1, RoleId: 1})
	e.AddPolicy("editor", "/edit", "POST")
	e.AddRoleForUser("alice", "editor")

	w := performRequest(r, "DELETE", "/api/roles/1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// 验证级联删除
	var rrCount, urCount int64
	db.Model(&models.RouterRole{}).Count(&rrCount)
	db.Model(&models.UserRole{}).Count(&urCount)
	if rrCount != 0 {
		t.Fatalf("expected 0 router_roles, got %d", rrCount)
	}
	if urCount != 0 {
		t.Fatalf("expected 0 user_roles, got %d", urCount)
	}

	// 验证 Casbin 策略已移除
	ok, _ := e.Enforce("editor", "/edit", "POST")
	if ok {
		t.Fatal("expected policy to be removed")
	}
	roles, _ := e.GetRolesForUser("alice")
	for _, role := range roles {
		if role == "editor" {
			t.Fatal("expected role binding to be removed")
		}
	}
}

func TestRoleBiz_Delete_InvalidId(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRoleEngine(db, e)

	w := performRequest(r, "DELETE", "/api/roles/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestRoleBiz_Update_BadRequest(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRoleEngine(db, e)

	w := performRequest(r, "PUT", "/api/roles/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestRoleBiz_List(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRoleEngine(db, e)

	db.Create(&models.Role{RoleName: "admin"})
	db.Create(&models.Role{RoleName: "user"})

	w := performRequest(r, "GET", "/api/roles", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	resp := parseResp(t, w)
	var roles []models.Role
	json.Unmarshal(resp.Data, &roles)
	if len(roles) != 2 {
		t.Fatalf("expected 2 roles, got %d", len(roles))
	}
}

// ==================== UserBiz Tests ====================

func setupUserEngine(db *gorm.DB, e *casbin.Enforcer) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	biz := NewUserBiz(db, e)
	g := r.Group("/api/users")
	g.POST("", biz.Create)
	g.DELETE("/:id", biz.Delete)
	g.PUT("/:id", biz.Update)
	g.GET("", biz.List)
	return r
}

func TestUserBiz_Create_Success(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserEngine(db, e)

	w := performRequest(r, "POST", "/api/users", map[string]interface{}{
		"user_name": "alice",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUserBiz_Create_BadRequest(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserEngine(db, e)

	// 缺少必填字段 user_name
	w := performRequest(r, "POST", "/api/users", map[string]interface{}{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUserBiz_Delete_InvalidId(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserEngine(db, e)

	w := performRequest(r, "DELETE", "/api/users/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestUserBiz_Delete_CascadeUserRoles(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserEngine(db, e)

	// 准备数据
	db.Create(&models.User{UserId: 1, UserName: "bob"})
	db.Create(&models.Role{RoleId: 1, RoleName: "viewer"})
	db.Create(&models.UserRole{Id: 1, UserId: 1, RoleId: 1})
	e.AddRoleForUser("bob", "viewer")

	w := performRequest(r, "DELETE", "/api/users/1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// 验证级联删除
	var urCount int64
	db.Model(&models.UserRole{}).Count(&urCount)
	if urCount != 0 {
		t.Fatalf("expected 0 user_roles, got %d", urCount)
	}

	// 验证 Casbin 角色绑定已移除
	roles, _ := e.GetRolesForUser("bob")
	if len(roles) != 0 {
		t.Fatalf("expected 0 roles for bob, got %v", roles)
	}
}

func TestUserBiz_Update_BadRequest(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserEngine(db, e)

	w := performRequest(r, "PUT", "/api/users/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestUserBiz_List(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserEngine(db, e)

	db.Create(&models.User{UserName: "alice"})
	db.Create(&models.User{UserName: "bob"})

	w := performRequest(r, "GET", "/api/users", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	resp := parseResp(t, w)
	var users []models.User
	json.Unmarshal(resp.Data, &users)
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
}
