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

func setupUserRoleEngine(db *gorm.DB, e *casbin.Enforcer) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	biz := NewUserRoleBiz(db, e)
	g := r.Group("/api/user-roles")
	g.POST("", biz.Assign)
	g.DELETE("", biz.Remove)
	g.GET("/:userId", biz.ListByUser)
	return r
}

// ==================== UserRoleBiz Tests ====================

func TestUserRoleBiz_Assign_Success(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserRoleEngine(db, e)

	// 准备 user 和 role 数据
	db.Create(&models.User{UserId: 1, UserName: "alice"})
	db.Create(&models.Role{RoleId: 1, RoleName: "admin"})

	w := performRequest(r, "POST", "/api/user-roles", map[string]interface{}{
		"user_id": 1, "role_id": 1,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// 验证数据库记录
	var count int64
	db.Model(&models.UserRole{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 user_role, got %d", count)
	}

	// 验证 Casbin 角色绑定已添加
	roles, _ := e.GetRolesForUser("alice")
	found := false
	for _, role := range roles {
		if role == "admin" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected casbin role binding to be added")
	}
}

func TestUserRoleBiz_Assign_UserNotExist(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserRoleEngine(db, e)

	// 只创建 role，不创建 user
	db.Create(&models.Role{RoleId: 1, RoleName: "admin"})

	w := performRequest(r, "POST", "/api/user-roles", map[string]interface{}{
		"user_id": 999, "role_id": 1,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}

	resp := parseResp(t, w)
	if resp.Msg != "user_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

func TestUserRoleBiz_Assign_RoleNotExist(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserRoleEngine(db, e)

	// 只创建 user，不创建 role
	db.Create(&models.User{UserId: 1, UserName: "alice"})

	w := performRequest(r, "POST", "/api/user-roles", map[string]interface{}{
		"user_id": 1, "role_id": 999,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}

	resp := parseResp(t, w)
	if resp.Msg != "role_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

func TestUserRoleBiz_Assign_BadRequest(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserRoleEngine(db, e)

	// 缺少必填字段
	w := performRequest(r, "POST", "/api/user-roles", map[string]interface{}{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUserRoleBiz_Remove_Success(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserRoleEngine(db, e)

	// 准备数据
	db.Create(&models.User{UserId: 1, UserName: "alice"})
	db.Create(&models.Role{RoleId: 1, RoleName: "admin"})
	db.Create(&models.UserRole{Id: 1, UserId: 1, RoleId: 1})
	e.AddRoleForUser("alice", "admin")

	w := performRequest(r, "DELETE", "/api/user-roles", map[string]interface{}{
		"user_id": 1, "role_id": 1,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// 验证数据库记录已删除
	var count int64
	db.Model(&models.UserRole{}).Count(&count)
	if count != 0 {
		t.Fatalf("expected 0 user_roles, got %d", count)
	}

	// 验证 Casbin 角色绑定已移除
	roles, _ := e.GetRolesForUser("alice")
	for _, role := range roles {
		if role == "admin" {
			t.Fatal("expected casbin role binding to be removed")
		}
	}
}

func TestUserRoleBiz_Remove_UserNotExist(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserRoleEngine(db, e)

	w := performRequest(r, "DELETE", "/api/user-roles", map[string]interface{}{
		"user_id": 999, "role_id": 1,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUserRoleBiz_Remove_RoleNotExist(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserRoleEngine(db, e)

	db.Create(&models.User{UserId: 1, UserName: "alice"})

	w := performRequest(r, "DELETE", "/api/user-roles", map[string]interface{}{
		"user_id": 1, "role_id": 999,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUserRoleBiz_ListByUser(t *testing.T) {
	db := setupTestDB(t)
	e := setupTestEnforcer(t)
	r := setupUserRoleEngine(db, e)

	// 准备数据
	db.Create(&models.User{UserId: 1, UserName: "alice"})
	db.Create(&models.Role{RoleId: 1, RoleName: "admin"})
	db.Create(&models.Role{RoleId: 2, RoleName: "editor"})
	db.Create(&models.UserRole{Id: 1, UserId: 1, RoleId: 1})
	db.Create(&models.UserRole{Id: 2, UserId: 1, RoleId: 2})

	w := performRequest(r, "GET", "/api/user-roles/1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	resp := parseResp(t, w)
	var roles []models.Role
	json.Unmarshal(resp.Data, &roles)
	if len(roles) != 2 {
		t.Fatalf("expected 2 roles for user, got %d", len(roles))
	}
}
