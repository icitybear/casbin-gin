# RBAC 管理系统 - 设计文档

## 概述

本设计文档描述如何将现有 Casbin-Gin 项目中硬编码的 RBAC 策略改造为数据库驱动的动态管理系统。通过定义 5 张 GORM 模型表（routers、roles、users、router_roles、user_roles），实现完整的 RESTful CRUD 接口，并在数据变更时自动同步 Casbin 策略。

### 设计决策

1. **业务逻辑层注入 Enforcer**：各 biz 层结构体持有 `*casbin.Enforcer` 和 `*gorm.DB` 引用，在关联关系变更时直接调用 Casbin API 同步策略，避免引入额外的事件系统。
2. **启动时全量同步**：应用启动时从 router_roles + user_roles 表全量加载策略到 Casbin Enforcer，替代原有硬编码方式。
3. **遵循现有项目结构**：模型放 `internal/models/`，业务逻辑放 `internal/biz/`，响应使用 `pkg/response/`，路由注册在 `cmd/` 入口文件中完成。
4. **级联删除关联记录**：删除角色/用户/路由时，在业务层使用事务同步删除关联表记录并同步 Casbin 策略。

## 架构

### 整体架构

```mermaid
graph TD
    Client[客户端] --> GinRouter[Gin 路由层]
    GinRouter --> Middleware[中间件链<br/>Trace → JWT → Casbin Authz]
    GinRouter --> BizLayer[业务逻辑层 internal/biz]
    BizLayer --> Models[模型层 internal/models]
    BizLayer --> CasbinEnforcer[Casbin Enforcer]
    Models --> GORMDB[(MySQL via GORM)]
    CasbinEnforcer --> GormAdapter[gorm-adapter<br/>casbin_rule 表]
    GormAdapter --> GORMDB
```

### 请求处理流程

```mermaid
sequenceDiagram
    participant C as 客户端
    participant G as Gin Router
    participant B as Biz 层
    participant DB as MySQL
    participant E as Casbin Enforcer

    C->>G: POST /api/router-roles (分配路由给角色)
    G->>B: RouterRoleBiz.Assign()
    B->>DB: 查询 router 和 role 是否存在
    B->>DB: 插入 router_roles 记录
    B->>E: AddPolicy(roleName, routerUri, routerMethod)
    E->>DB: 更新 casbin_rule 表
    B->>G: 返回结果
    G->>C: JSON 响应
```

## 组件与接口

### 1. 模型层 (`internal/models/`)

| 文件 | 结构体 | 职责 |
|------|--------|------|
| `router.go` | `Router` | routers 表模型 |
| `role.go` | `Role` | roles 表模型 |
| `user.go` | `User` | users 表模型 |
| `router_role.go` | `RouterRole` | router_roles 关联表模型 |
| `user_role.go` | `UserRole` | user_roles 关联表模型 |

### 2. 业务逻辑层 (`internal/biz/`)

| 文件 | 结构体 | 职责 |
|------|--------|------|
| `router_biz.go` | `RouterBiz` | 路由 CRUD，持有 `*gorm.DB` 和 `*casbin.Enforcer` |
| `role_biz.go` | `RoleBiz` | 角色 CRUD，删除时级联清理关联 |
| `user_biz.go` | `UserBiz` | 用户 CRUD，删除时级联清理关联 |
| `router_role_biz.go` | `RouterRoleBiz` | 路由角色关联管理 + Casbin AddPolicy/RemovePolicy |
| `user_role_biz.go` | `UserRoleBiz` | 用户角色关联管理 + Casbin AddRoleForUser/DeleteRoleForUser |
| `casbin_sync.go` | `CasbinSync` | 启动时全量同步策略到 Enforcer |

每个 Biz 结构体的构造函数签名：

```go
// 示例：RouterRoleBiz
type RouterRoleBiz struct {
    db       *gorm.DB
    enforcer *casbin.Enforcer
}

func NewRouterRoleBiz(db *gorm.DB, e *casbin.Enforcer) *RouterRoleBiz {
    return &RouterRoleBiz{db: db, enforcer: e}
}
```

### 3. API 接口定义

#### 路由管理 `/api/routers`

| 方法 | 路径 | Handler | 说明 |
|------|------|---------|------|
| POST | `/api/routers` | `RouterBiz.Create` | 创建路由 |
| DELETE | `/api/routers/:id` | `RouterBiz.Delete` | 删除路由（级联删除 router_roles） |
| PUT | `/api/routers/:id` | `RouterBiz.Update` | 更新路由 |
| GET | `/api/routers` | `RouterBiz.List` | 查询路由列表 |

#### 角色管理 `/api/roles`

| 方法 | 路径 | Handler | 说明 |
|------|------|---------|------|
| POST | `/api/roles` | `RoleBiz.Create` | 创建角色 |
| DELETE | `/api/roles/:id` | `RoleBiz.Delete` | 删除角色（检查子角色，级联删除关联） |
| PUT | `/api/roles/:id` | `RoleBiz.Update` | 更新角色 |
| GET | `/api/roles` | `RoleBiz.List` | 查询角色列表 |

#### 用户管理 `/api/users`

| 方法 | 路径 | Handler | 说明 |
|------|------|---------|------|
| POST | `/api/users` | `UserBiz.Create` | 创建用户 |
| DELETE | `/api/users/:id` | `UserBiz.Delete` | 删除用户（级联删除 user_roles） |
| PUT | `/api/users/:id` | `UserBiz.Update` | 更新用户 |
| GET | `/api/users` | `UserBiz.List` | 查询用户列表 |

#### 用户角色关联 `/api/user-roles`

| 方法 | 路径 | Handler | 说明 |
|------|------|---------|------|
| POST | `/api/user-roles` | `UserRoleBiz.Assign` | 为用户分配角色 |
| DELETE | `/api/user-roles` | `UserRoleBiz.Remove` | 移除用户角色 |
| GET | `/api/user-roles/:userId` | `UserRoleBiz.ListByUser` | 查询用户的角色列表 |

#### 路由角色关联 `/api/router-roles`

| 方法 | 路径 | Handler | 说明 |
|------|------|---------|------|
| POST | `/api/router-roles` | `RouterRoleBiz.Assign` | 为角色分配路由 |
| DELETE | `/api/router-roles` | `RouterRoleBiz.Remove` | 移除角色路由 |
| GET | `/api/router-roles/:roleId` | `RouterRoleBiz.ListByRole` | 查询角色的路由列表 |

### 4. 策略同步组件 (`CasbinSync`)

```go
type CasbinSync struct {
    db       *gorm.DB
    enforcer *casbin.Enforcer
}

// LoadAll 启动时全量加载策略
func (s *CasbinSync) LoadAll() error {
    // 1. 清除 Enforcer 中现有策略
    // 2. 从 router_roles JOIN routers JOIN roles 加载所有策略
    // 3. 批量调用 AddPolicy
    // 4. 从 user_roles JOIN users JOIN roles 加载所有角色绑定
    // 5. 批量调用 AddRoleForUser
    // 6. SavePolicy 持久化
}
```

## 数据模型

### ER 关系图

```mermaid
erDiagram
    routers {
        INT r_id PK
        VARCHAR_50 r_name
        VARCHAR_500 r_uri
        VARCHAR_10 r_method
        TINYINT_3 r_status
    }
    roles {
        INT role_id PK
        VARCHAR_50 role_name
        INT role_pid
        VARCHAR_20 role_comment
    }
    users {
        INT user_id PK
        VARCHAR_50 user_name
    }
    router_roles {
        INT id PK
        INT router_id FK
        INT role_id FK
    }
    user_roles {
        INT id PK
        INT user_id FK
        INT role_id FK
    }

    routers ||--o{ router_roles : "被分配给角色"
    roles ||--o{ router_roles : "拥有路由权限"
    users ||--o{ user_roles : "拥有角色"
    roles ||--o{ user_roles : "被分配给用户"
    roles ||--o{ roles : "父子层级 (role_pid)"
```

### GORM 模型定义

#### Router 模型

```go
type Router struct {
    RId      int    `gorm:"column:r_id;primaryKey;autoIncrement" json:"r_id"`
    RName    string `gorm:"column:r_name;type:varchar(50);not null" json:"r_name" binding:"required"`
    RUri     string `gorm:"column:r_uri;type:varchar(500);not null" json:"r_uri" binding:"required"`
    RMethod  string `gorm:"column:r_method;type:varchar(10);not null" json:"r_method" binding:"required"`
    RStatus  int8   `gorm:"column:r_status;type:tinyint(3);default:1" json:"r_status"`
}

func (Router) TableName() string { return "routers" }
```

#### Role 模型

```go
type Role struct {
    RoleId      int    `gorm:"column:role_id;primaryKey;autoIncrement" json:"role_id"`
    RoleName    string `gorm:"column:role_name;type:varchar(50);not null" json:"role_name" binding:"required"`
    RolePid     int    `gorm:"column:role_pid;default:0" json:"role_pid"`
    RoleComment string `gorm:"column:role_comment;type:varchar(20)" json:"role_comment"`
}

func (Role) TableName() string { return "roles" }
```

#### User 模型

```go
type User struct {
    UserId   int    `gorm:"column:user_id;primaryKey;autoIncrement" json:"user_id"`
    UserName string `gorm:"column:user_name;type:varchar(50);not null" json:"user_name" binding:"required"`
}

func (User) TableName() string { return "users" }
```

#### RouterRole 模型

```go
type RouterRole struct {
    Id       int `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    RouterId int `gorm:"column:router_id;not null" json:"router_id" binding:"required"`
    RoleId   int `gorm:"column:role_id;not null" json:"role_id" binding:"required"`
}

func (RouterRole) TableName() string { return "router_roles" }
```

#### UserRole 模型

```go
type UserRole struct {
    Id     int `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    UserId int `gorm:"column:user_id;not null" json:"user_id" binding:"required"`
    RoleId int `gorm:"column:role_id;not null" json:"role_id" binding:"required"`
}

func (UserRole) TableName() string { return "user_roles" }
```

