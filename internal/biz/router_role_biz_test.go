package biz

import (
	"casbin-gin/internal/models"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func setupRouterRoleEngine(db *gorm.DB, e *casbin.Enforcer) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	biz := NewRouterRoleBiz(db, e)
	g := r.Group("/api/router-roles")
	g.POST("", biz.Assign)
	g.DELETE("", biz.Remove)
	g.GET("/:roleId", biz.ListByRole)
	return r
}

// ==================== RouterRoleBiz Tests ====================

func TestRouterRoleBiz_Assign_Success(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterRoleEngine(db, e)

	// 准备 router 和 role 数据
	db.Create(&models.Router{RId: 1, RName: "test", RUri: "/api/test", RMethod: "GET"})
	db.Create(&models.Role{RoleId: 1, RoleName: "admin"})

	w := performRequest(r, "POST", "/api/router-roles", map[string]interface{}{
		"router_id": 1, "role_id": 1,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// 验证数据库记录
	var count int64
	db.Model(&models.RouterRole{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 router_role, got %d", count)
	}

	// 验证 Casbin 策略已添加
	ok, _ := e.Enforce("admin", "/api/test", "GET")
	if !ok {
		t.Fatal("expected casbin policy to be added")
	}
}

func TestRouterRoleBiz_Assign_RouterNotExist(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterRoleEngine(db, e)

	// 只创建 role，不创建 router
	db.Create(&models.Role{RoleId: 1, RoleName: "admin"})

	w := performRequest(r, "POST", "/api/router-roles", map[string]interface{}{
		"router_id": 999, "role_id": 1,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}

	resp := parseResp(t, w)
	if resp.Msg != "router_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

func TestRouterRoleBiz_Assign_RoleNotExist(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterRoleEngine(db, e)

	// 只创建 router，不创建 role
	db.Create(&models.Router{RId: 1, RName: "test", RUri: "/api/test", RMethod: "GET"})

	w := performRequest(r, "POST", "/api/router-roles", map[string]interface{}{
		"router_id": 1, "role_id": 999,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}

	resp := parseResp(t, w)
	if resp.Msg != "role_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

func TestRouterRoleBiz_Assign_BadRequest(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterRoleEngine(db, e)

	// 缺少必填字段
	w := performRequest(r, "POST", "/api/router-roles", map[string]interface{}{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRouterRoleBiz_Remove_Success(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterRoleEngine(db, e)

	// 准备数据
	db.Create(&models.Router{RId: 1, RName: "test", RUri: "/api/test", RMethod: "GET"})
	db.Create(&models.Role{RoleId: 1, RoleName: "admin"})
	db.Create(&models.RouterRole{Id: 1, RouterId: 1, RoleId: 1})
	e.AddPolicy("admin", "/api/test", "GET")

	w := performRequest(r, "DELETE", "/api/router-roles", map[string]interface{}{
		"router_id": 1, "role_id": 1,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// 验证数据库记录已删除
	var count int64
	db.Model(&models.RouterRole{}).Count(&count)
	if count != 0 {
		t.Fatalf("expected 0 router_roles, got %d", count)
	}

	// 验证 Casbin 策略已移除
	ok, _ := e.Enforce("admin", "/api/test", "GET")
	if ok {
		t.Fatal("expected casbin policy to be removed")
	}
}

func TestRouterRoleBiz_Remove_RouterNotExist(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterRoleEngine(db, e)

	w := performRequest(r, "DELETE", "/api/router-roles", map[string]interface{}{
		"router_id": 999, "role_id": 1,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRouterRoleBiz_Remove_RoleNotExist(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterRoleEngine(db, e)

	db.Create(&models.Router{RId: 1, RName: "test", RUri: "/api/test", RMethod: "GET"})

	w := performRequest(r, "DELETE", "/api/router-roles", map[string]interface{}{
		"router_id": 1, "role_id": 999,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRouterRoleBiz_ListByRole(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupRouterRoleEngine(db, e)

	// 准备数据
	db.Create(&models.Role{RoleId: 1, RoleName: "admin"})
	db.Create(&models.Router{RId: 1, RName: "r1", RUri: "/a", RMethod: "GET"})
	db.Create(&models.Router{RId: 2, RName: "r2", RUri: "/b", RMethod: "POST"})
	db.Create(&models.RouterRole{Id: 1, RouterId: 1, RoleId: 1})
	db.Create(&models.RouterRole{Id: 2, RouterId: 2, RoleId: 1})

	w := performRequest(r, "GET", "/api/router-roles/1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	resp := parseResp(t, w)
	var routers []models.Router
	json.Unmarshal(resp.Data, &routers)
	if len(routers) != 2 {
		t.Fatalf("expected 2 routers for role, got %d", len(routers))
	}
}
