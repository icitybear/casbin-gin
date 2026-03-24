package tests

import (
	"bytes"
	"casbin-gin/internal/biz"
	"casbin-gin/internal/models"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// ==================== Test Helpers ====================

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

// setupFullEngine creates a Gin engine with ALL route groups registered,
// mimicking cmd/casbingorm/main.go but without middleware (no auth/trace/recovery).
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

type respJSON struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func parseResponse(t *testing.T, w *httptest.ResponseRecorder) respJSON {
	t.Helper()
	var resp respJSON
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("parse response: %v, body: %s", err, w.Body.String())
	}
	return resp
}

// ==================== Cross-Route-Group Integration Tests ====================

// TestIntegration_CrossGroup_CreateRouterAndRole_ThenAssign tests the full workflow:
// create a router + role via their respective APIs, then assign router to role,
// and verify the Casbin policy is created.
// Validates: Requirements 6.4, 2.5
func TestIntegration_CrossGroup_CreateRouterAndRole_ThenAssign(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// Step 1: Create a router via /api/routers
	w := doRequest(r, "POST", "/api/routers", map[string]any{
		"r_name": "get-users", "r_uri": "/api/users", "r_method": "GET",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create router: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdRouter models.Router
	resp := parseResponse(t, w)
	json.Unmarshal(resp.Data, &createdRouter)

	// Step 2: Create a role via /api/roles
	w = doRequest(r, "POST", "/api/roles", map[string]any{
		"role_name": "viewer",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create role: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdRole models.Role
	resp = parseResponse(t, w)
	json.Unmarshal(resp.Data, &createdRole)

	// Step 3: Assign router to role via /api/router-roles
	w = doRequest(r, "POST", "/api/router-roles", map[string]any{
		"router_id": createdRouter.RId, "role_id": createdRole.RoleId,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("assign router-role: expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// Step 4: Verify Casbin policy exists
	ok, _ := e.Enforce("viewer", "/api/users", "GET")
	if !ok {
		t.Fatal("expected casbin policy (viewer, /api/users, GET) to exist after assignment")
	}

	// Step 5: Verify via ListByRole
	w = doRequest(r, "GET", "/api/router-roles/"+itoa(createdRole.RoleId), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list by role: expected 200, got %d", w.Code)
	}
	resp = parseResponse(t, w)
	var routers []models.Router
	json.Unmarshal(resp.Data, &routers)
	if len(routers) != 1 {
		t.Fatalf("expected 1 router for role, got %d", len(routers))
	}
}

// TestIntegration_CrossGroup_CreateUserAndRole_ThenAssign tests user-role assignment
// across route groups and verifies Casbin role binding.
// Validates: Requirements 5.4, 3.5
func TestIntegration_CrossGroup_CreateUserAndRole_ThenAssign(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// Step 1: Create a user
	w := doRequest(r, "POST", "/api/users", map[string]any{
		"user_name": "alice",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create user: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdUser models.User
	resp := parseResponse(t, w)
	json.Unmarshal(resp.Data, &createdUser)

	// Step 2: Create a role
	w = doRequest(r, "POST", "/api/roles", map[string]any{
		"role_name": "editor",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create role: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdRole models.Role
	resp = parseResponse(t, w)
	json.Unmarshal(resp.Data, &createdRole)

	// Step 3: Assign role to user
	w = doRequest(r, "POST", "/api/user-roles", map[string]any{
		"user_id": createdUser.UserId, "role_id": createdRole.RoleId,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("assign user-role: expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// Step 4: Verify Casbin role binding
	roles, _ := e.GetRolesForUser("alice")
	found := false
	for _, role := range roles {
		if role == "editor" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected casbin role binding (alice -> editor) to exist")
	}

	// Step 5: Verify via ListByUser
	w = doRequest(r, "GET", "/api/user-roles/"+itoa(createdUser.UserId), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list by user: expected 200, got %d", w.Code)
	}
	resp = parseResponse(t, w)
	var userRoles []models.Role
	json.Unmarshal(resp.Data, &userRoles)
	if len(userRoles) != 1 {
		t.Fatalf("expected 1 role for user, got %d", len(userRoles))
	}
}

// TestIntegration_FullRBACWorkflow tests the complete RBAC workflow:
// create router + role + user, assign router to role, assign role to user,
// verify user can access the route via Casbin enforcement.
// Validates: Requirements 5.4, 6.4
func TestIntegration_FullRBACWorkflow(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// Create router
	w := doRequest(r, "POST", "/api/routers", map[string]any{
		"r_name": "edit-post", "r_uri": "/api/posts", "r_method": "PUT",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create router: expected 201, got %d", w.Code)
	}
	var router models.Router
	json.Unmarshal(parseResponse(t, w).Data, &router)

	// Create role
	w = doRequest(r, "POST", "/api/roles", map[string]any{"role_name": "author"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create role: expected 201, got %d", w.Code)
	}
	var role models.Role
	json.Unmarshal(parseResponse(t, w).Data, &role)

	// Create user
	w = doRequest(r, "POST", "/api/users", map[string]any{"user_name": "bob"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create user: expected 201, got %d", w.Code)
	}
	var user models.User
	json.Unmarshal(parseResponse(t, w).Data, &user)

	// Assign router to role
	w = doRequest(r, "POST", "/api/router-roles", map[string]any{
		"router_id": router.RId, "role_id": role.RoleId,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("assign router-role: expected 201, got %d", w.Code)
	}

	// Assign role to user
	w = doRequest(r, "POST", "/api/user-roles", map[string]any{
		"user_id": user.UserId, "role_id": role.RoleId,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("assign user-role: expected 201, got %d", w.Code)
	}

	// Verify: bob (as author) can access PUT /api/posts
	ok, _ := e.Enforce("bob", "/api/posts", "PUT")
	if !ok {
		t.Fatal("expected bob to have access to PUT /api/posts via author role")
	}

	// Verify: bob cannot access a route not assigned
	ok, _ = e.Enforce("bob", "/api/admin", "GET")
	if ok {
		t.Fatal("expected bob NOT to have access to GET /api/admin")
	}
}

// ==================== Parameter Validation 400 Tests ====================

// TestIntegration_Router_Create_BadRequest tests that creating a router with
// missing required fields returns 400.
// Validates: Requirements 2.5
func TestIntegration_Router_Create_BadRequest(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// Missing all required fields
	w := doRequest(r, "POST", "/api/routers", map[string]any{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}

	// Missing r_uri and r_method
	w = doRequest(r, "POST", "/api/routers", map[string]any{"r_name": "test"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for partial fields, got %d: %s", w.Code, w.Body.String())
	}
}

// TestIntegration_Router_Delete_InvalidId tests that deleting a router with
// a non-numeric ID returns 400.
// Validates: Requirements 2.5
func TestIntegration_Router_Delete_InvalidId(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	w := doRequest(r, "DELETE", "/api/routers/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// TestIntegration_Router_Update_InvalidId tests that updating a router with
// a non-numeric ID returns 400.
// Validates: Requirements 2.5
func TestIntegration_Router_Update_InvalidId(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	w := doRequest(r, "PUT", "/api/routers/xyz", map[string]any{"r_name": "x"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// TestIntegration_Role_Create_BadRequest tests that creating a role with
// missing required fields returns 400.
// Validates: Requirements 3.5
func TestIntegration_Role_Create_BadRequest(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	w := doRequest(r, "POST", "/api/roles", map[string]any{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// TestIntegration_Role_Delete_InvalidId tests that deleting a role with
// a non-numeric ID returns 400.
// Validates: Requirements 3.5
func TestIntegration_Role_Delete_InvalidId(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	w := doRequest(r, "DELETE", "/api/roles/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// TestIntegration_Role_Delete_ChildDependency tests that deleting a role
// with child roles returns 400.
// Validates: Requirements 3.5
func TestIntegration_Role_Delete_ChildDependency(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// Create parent role
	w := doRequest(r, "POST", "/api/roles", map[string]any{"role_name": "parent"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create parent: expected 201, got %d", w.Code)
	}
	var parent models.Role
	json.Unmarshal(parseResponse(t, w).Data, &parent)

	// Create child role referencing parent
	w = doRequest(r, "POST", "/api/roles", map[string]any{
		"role_name": "child", "role_pid": parent.RoleId,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create child: expected 201, got %d", w.Code)
	}

	// Try to delete parent — should fail with 400
	w = doRequest(r, "DELETE", "/api/roles/"+itoa(parent.RoleId), nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for child dependency, got %d: %s", w.Code, w.Body.String())
	}
}

// TestIntegration_UserRole_Assign_UserNotExist tests that assigning a role
// to a non-existent user returns 400.
// Validates: Requirements 5.4
func TestIntegration_UserRole_Assign_UserNotExist(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// Create a role but no user
	doRequest(r, "POST", "/api/roles", map[string]any{"role_name": "admin"})

	w := doRequest(r, "POST", "/api/user-roles", map[string]any{
		"user_id": 999, "role_id": 1,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	resp := parseResponse(t, w)
	if resp.Msg != "user_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

// TestIntegration_UserRole_Assign_RoleNotExist tests that assigning a
// non-existent role to a user returns 400.
// Validates: Requirements 5.4
func TestIntegration_UserRole_Assign_RoleNotExist(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// Create a user but no role
	doRequest(r, "POST", "/api/users", map[string]any{"user_name": "alice"})

	w := doRequest(r, "POST", "/api/user-roles", map[string]any{
		"user_id": 1, "role_id": 999,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	resp := parseResponse(t, w)
	if resp.Msg != "role_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

// TestIntegration_UserRole_Assign_BadRequest tests that assigning with
// missing required fields returns 400.
// Validates: Requirements 5.4
func TestIntegration_UserRole_Assign_BadRequest(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	w := doRequest(r, "POST", "/api/user-roles", map[string]any{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// TestIntegration_RouterRole_Assign_RouterNotExist tests that assigning a
// non-existent router to a role returns 400.
// Validates: Requirements 6.4
func TestIntegration_RouterRole_Assign_RouterNotExist(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// Create a role but no router
	doRequest(r, "POST", "/api/roles", map[string]any{"role_name": "admin"})

	w := doRequest(r, "POST", "/api/router-roles", map[string]any{
		"router_id": 999, "role_id": 1,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	resp := parseResponse(t, w)
	if resp.Msg != "router_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

// TestIntegration_RouterRole_Assign_RoleNotExist tests that assigning a
// router to a non-existent role returns 400.
// Validates: Requirements 6.4
func TestIntegration_RouterRole_Assign_RoleNotExist(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	// Create a router but no role
	doRequest(r, "POST", "/api/routers", map[string]any{
		"r_name": "test", "r_uri": "/test", "r_method": "GET",
	})

	w := doRequest(r, "POST", "/api/router-roles", map[string]any{
		"router_id": 1, "role_id": 999,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	resp := parseResponse(t, w)
	if resp.Msg != "role_id 不存在" {
		t.Fatalf("unexpected msg: %s", resp.Msg)
	}
}

// TestIntegration_RouterRole_Assign_BadRequest tests that assigning with
// missing required fields returns 400.
// Validates: Requirements 6.4
func TestIntegration_RouterRole_Assign_BadRequest(t *testing.T) {
	db := setupIntegrationDB(t)
	e := setupIntegrationEnforcer(t)
	r := setupFullEngine(db, e)

	w := doRequest(r, "POST", "/api/router-roles", map[string]any{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// itoa is a small helper to convert int to string for URL paths.
func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
