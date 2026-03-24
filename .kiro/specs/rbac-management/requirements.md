# 需求文档

## 简介

基于 ER 图中定义的五张表（routers、roles、users、router_roles、user_roles），为现有的 Casbin-Gin 项目生成 GORM 模型文件，并实现完整的 RBAC 管理接口。当前项目中 Casbin 策略通过硬编码方式添加，本需求旨在将其改造为数据库驱动的动态 RBAC 管理系统，通过 RESTful API 实现用户、角色、路由及其关联关系的增删改查，并在数据变更时自动同步 Casbin 策略。

## 术语表

- **RBAC_System**: 基于角色的访问控制管理系统，包含用户、角色、路由及其关联关系的管理功能
- **Router_Model**: 路由模型，对应数据库 routers 表，存储 API 路由信息（路径、方法、状态）
- **Role_Model**: 角色模型，对应数据库 roles 表，存储角色信息及父子层级关系
- **User_Model**: 用户模型，对应数据库 users 表，存储用户基本信息
- **RouterRole_Model**: 路由角色关联模型，对应数据库 router_roles 表，存储路由与角色的多对多关系
- **UserRole_Model**: 用户角色关联模型，对应数据库 user_roles 表，存储用户与角色的多对多关系
- **Casbin_Enforcer**: Casbin 权限执行器，负责加载和执行 RBAC 策略
- **Policy_Sync**: 策略同步机制，在数据库中角色权限或用户角色关系变更时，将变更同步到 Casbin Enforcer
- **GORM_DB**: GORM 数据库实例，用于所有数据库操作

## 需求

### 需求 1：GORM 模型定义

**用户故事：** 作为开发者，我希望根据 ER 图生成对应的 GORM 模型文件，以便通过 ORM 操作数据库中的 RBAC 相关表。

#### 验收标准

1. THE RBAC_System SHALL 定义 Router_Model 结构体，包含字段 RId（INT，主键）、RName（VARCHAR_50）、RUri（VARCHAR_500）、RMethod（VARCHAR_10）、RStatus（TINYINT_3）
2. THE RBAC_System SHALL 定义 Role_Model 结构体，包含字段 RoleId（INT，主键）、RoleName（VARCHAR_50）、RolePid（INT，父角色ID）、RoleComment（VARCHAR_20）
3. THE RBAC_System SHALL 定义 User_Model 结构体，包含字段 UserId（INT，主键）、UserName（VARCHAR_50）
4. THE RBAC_System SHALL 定义 RouterRole_Model 结构体，包含字段 Id（INT，主键）、RouterId（INT，外键关联 routers 表）、RoleId（INT，外键关联 roles 表）
5. THE RBAC_System SHALL 定义 UserRole_Model 结构体，包含字段 Id（INT，主键）、UserId（INT，外键关联 users 表）、RoleId（INT，外键关联 roles 表）
6. THE RBAC_System SHALL 为每个模型指定正确的 GORM 表名标签（TableName 方法），分别对应 routers、roles、users、router_roles、user_roles

### 需求 2：路由管理接口

**用户故事：** 作为管理员，我希望通过 API 管理系统路由，以便动态控制系统中可被授权的 API 端点。

#### 验收标准

1. WHEN 收到创建路由的 POST 请求时，THE RBAC_System SHALL 验证请求参数并在 routers 表中创建新路由记录，返回创建结果
2. WHEN 收到删除路由的 DELETE 请求时，THE RBAC_System SHALL 删除指定路由记录及其在 router_roles 表中的关联记录，并触发 Policy_Sync
3. WHEN 收到更新路由的 PUT 请求时，THE RBAC_System SHALL 更新指定路由记录，并触发 Policy_Sync
4. WHEN 收到查询路由列表的 GET 请求时，THE RBAC_System SHALL 返回路由列表数据
5. IF 请求参数校验失败，THEN THE RBAC_System SHALL 返回 400 状态码及错误描述

### 需求 3：角色管理接口

**用户故事：** 作为管理员，我希望通过 API 管理角色，以便灵活配置系统中的角色层级和权限分组。

#### 验收标准

1. WHEN 收到创建角色的 POST 请求时，THE RBAC_System SHALL 验证请求参数并在 roles 表中创建新角色记录，返回创建结果
2. WHEN 收到删除角色的 DELETE 请求时，THE RBAC_System SHALL 删除指定角色记录及其在 router_roles 和 user_roles 表中的关联记录，并触发 Policy_Sync
3. WHEN 收到更新角色的 PUT 请求时，THE RBAC_System SHALL 更新指定角色记录，返回更新结果
4. WHEN 收到查询角色列表的 GET 请求时，THE RBAC_System SHALL 返回角色列表数据
5. IF 删除的角色存在子角色（role_pid 引用），THEN THE RBAC_System SHALL 返回 400 状态码并提示存在子角色依赖

### 需求 4：用户管理接口

**用户故事：** 作为管理员，我希望通过 API 管理用户，以便维护系统中的用户信息。

#### 验收标准

1. WHEN 收到创建用户的 POST 请求时，THE RBAC_System SHALL 验证请求参数并在 users 表中创建新用户记录，返回创建结果
2. WHEN 收到删除用户的 DELETE 请求时，THE RBAC_System SHALL 删除指定用户记录及其在 user_roles 表中的关联记录，并触发 Policy_Sync
3. WHEN 收到更新用户的 PUT 请求时，THE RBAC_System SHALL 更新指定用户记录，返回更新结果
4. WHEN 收到查询用户列表的 GET 请求时，THE RBAC_System SHALL 返回用户列表数据

### 需求 5：用户角色关联管理接口

**用户故事：** 作为管理员，我希望通过 API 为用户分配和移除角色，以便动态管理用户的权限。

#### 验收标准

1. WHEN 收到为用户分配角色的 POST 请求时，THE RBAC_System SHALL 在 user_roles 表中创建关联记录，并调用 Casbin_Enforcer 的 AddRoleForUser 方法同步角色分配
2. WHEN 收到移除用户角色的 DELETE 请求时，THE RBAC_System SHALL 删除 user_roles 表中的关联记录，并调用 Casbin_Enforcer 的 DeleteRoleForUser 方法同步角色移除
3. WHEN 收到查询用户角色的 GET 请求时，THE RBAC_System SHALL 返回指定用户的所有角色列表
4. IF 分配的用户ID或角色ID在数据库中不存在，THEN THE RBAC_System SHALL 返回 400 状态码及错误描述

### 需求 6：路由角色关联管理接口

**用户故事：** 作为管理员，我希望通过 API 为角色分配和移除路由权限，以便动态管理角色可访问的 API 端点。

#### 验收标准

1. WHEN 收到为角色分配路由的 POST 请求时，THE RBAC_System SHALL 在 router_roles 表中创建关联记录，并调用 Casbin_Enforcer 的 AddPolicy 方法添加策略（角色名, 路由URI, 路由Method）
2. WHEN 收到移除角色路由的 DELETE 请求时，THE RBAC_System SHALL 删除 router_roles 表中的关联记录，并调用 Casbin_Enforcer 的 RemovePolicy 方法移除对应策略
3. WHEN 收到查询角色路由的 GET 请求时，THE RBAC_System SHALL 返回指定角色的所有路由列表
4. IF 分配的路由ID或角色ID在数据库中不存在，THEN THE RBAC_System SHALL 返回 400 状态码及错误描述

### 需求 7：Casbin 策略同步机制

**用户故事：** 作为开发者，我希望在 RBAC 数据变更时自动同步 Casbin 策略，以便权限变更能实时生效，替代当前的硬编码策略方式。

#### 验收标准

1. WHEN 应用启动时，THE RBAC_System SHALL 从数据库中加载所有 router_roles 和 user_roles 数据，并批量同步到 Casbin_Enforcer
2. WHEN router_roles 关联记录发生增删时，THE Policy_Sync SHALL 调用 Casbin_Enforcer 对应的 AddPolicy 或 RemovePolicy 方法实时更新策略
3. WHEN user_roles 关联记录发生增删时，THE Policy_Sync SHALL 调用 Casbin_Enforcer 对应的 AddRoleForUser 或 DeleteRoleForUser 方法实时更新角色绑定
4. THE RBAC_System SHALL 移除 core/casbin.go 中现有的硬编码策略添加代码（e.AddPolicy 和 e.AddRoleForUser 调用）
5. WHEN 策略同步操作失败时，THE Policy_Sync SHALL 记录错误日志并返回错误信息给调用方

### 需求 8：API 路由注册

**用户故事：** 作为开发者，我希望所有 RBAC 管理接口以分组方式注册到 Gin 路由中，以便统一管理和维护。

#### 验收标准

1. THE RBAC_System SHALL 在 Gin 引擎中注册 /api/routers 路由组，包含路由的增删改查接口
2. THE RBAC_System SHALL 在 Gin 引擎中注册 /api/roles 路由组，包含角色的增删改查接口
3. THE RBAC_System SHALL 在 Gin 引擎中注册 /api/users 路由组，包含用户的增删改查接口
4. THE RBAC_System SHALL 在 Gin 引擎中注册 /api/user-roles 路由组，包含用户角色关联的增删查接口
5. THE RBAC_System SHALL 在 Gin 引擎中注册 /api/router-roles 路由组，包含路由角色关联的增删查接口
6. THE RBAC_System SHALL 将 Casbin_Enforcer 和 GORM_DB 实例传递给各管理接口的处理函数
