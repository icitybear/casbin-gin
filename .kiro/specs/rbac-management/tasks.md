# 实施计划：RBAC 动态管理系统

## 概述

将现有 Casbin-Gin 项目中硬编码的 RBAC 策略改造为数据库驱动的动态管理系统。按照模型层 → 业务逻辑层 → 策略同步 → API 路由注册 → 重构入口的顺序逐步实现，每一步都在前一步基础上构建。

## 任务

- [x] 1. 定义 GORM 模型并自动建表
  - [x] 1.1 创建 `internal/models/router.go`，定义 Router 结构体及 TableName 方法
    - 字段：RId（主键）、RName、RUri、RMethod、RStatus
    - 包含 GORM 标签和 JSON/binding 标签
    - _需求：1.1, 1.6_

  - [x] 1.2 创建 `internal/models/role.go`，定义 Role 结构体及 TableName 方法
    - 字段：RoleId（主键）、RoleName、RolePid、RoleComment
    - _需求：1.2, 1.6_

  - [x] 1.3 创建 `internal/models/user.go`，定义 User 结构体及 TableName 方法
    - 字段：UserId（主键）、UserName
    - _需求：1.3, 1.6_

  - [x] 1.4 创建 `internal/models/router_role.go`，定义 RouterRole 结构体及 TableName 方法
    - 字段：Id（主键）、RouterId、RoleId
    - _需求：1.4, 1.6_

  - [x] 1.5 创建 `internal/models/user_role.go`，定义 UserRole 结构体及 TableName 方法
    - 字段：Id（主键）、UserId、RoleId
    - _需求：1.5, 1.6_

  - [x] 1.6 在 `cmd/casbingorm/main.go` 中添加 `db.AutoMigrate` 调用，自动创建 5 张表
    - _需求：1.1, 1.2, 1.3, 1.4, 1.5_

- [x] 2. 检查点 - 确认模型定义
  - 确保代码编译通过，运行程序后 5 张表在 MySQL 中正确创建，如有问题请向用户确认。

- [x] 3. 实现基础实体业务逻辑层（Router、Role、User CRUD）
  - [x] 3.1 创建 `internal/biz/router_biz.go`，实现 RouterBiz 结构体
    - 持有 `*gorm.DB` 和 `*casbin.Enforcer`
    - 实现 Create（创建路由）、Delete（删除路由 + 级联删除 router_roles + 同步 Casbin 移除策略）、Update（更新路由 + 同步 Casbin 策略）、List（查询列表）
    - Delete 使用事务：先查询关联的 router_roles 记录，移除对应 Casbin 策略，再删除关联记录和路由记录
    - Update 需处理 URI/Method 变更时的策略更新（先移除旧策略，再添加新策略）
    - _需求：2.1, 2.2, 2.3, 2.4, 2.5, 7.2_

  - [x] 3.2 创建 `internal/biz/role_biz.go`，实现 RoleBiz 结构体
    - 持有 `*gorm.DB` 和 `*casbin.Enforcer`
    - 实现 Create、Delete（检查子角色依赖 + 级联删除 router_roles 和 user_roles + 同步 Casbin）、Update、List
    - Delete 前检查是否存在 role_pid 引用该角色的子角色，若存在返回 400 错误
    - _需求：3.1, 3.2, 3.3, 3.4, 3.5, 7.2, 7.3_

  - [x] 3.3 创建 `internal/biz/user_biz.go`，实现 UserBiz 结构体
    - 持有 `*gorm.DB` 和 `*casbin.Enforcer`
    - 实现 Create、Delete（级联删除 user_roles + 同步 Casbin DeleteRoleForUser）、Update、List
    - _需求：4.1, 4.2, 4.3, 4.4, 7.3_

  - [x] 3.4 为 RouterBiz、RoleBiz、UserBiz 编写单元测试
    - 测试 CRUD 操作的参数校验和错误处理逻辑
    - 测试级联删除时的事务一致性
    - _需求：2.2, 2.5, 3.2, 3.5, 4.2_

- [x] 4. 实现关联关系业务逻辑层（RouterRole、UserRole + Casbin 实时同步）
  - [x] 4.1 创建 `internal/biz/router_role_biz.go`，实现 RouterRoleBiz 结构体
    - 持有 `*gorm.DB` 和 `*casbin.Enforcer`
    - 实现 Assign（创建关联 + AddPolicy(roleName, routerUri, routerMethod)）
    - 实现 Remove（删除关联 + RemovePolicy）
    - 实现 ListByRole（查询角色的路由列表，JOIN routers 表）
    - Assign 前校验 router_id 和 role_id 是否存在，不存在返回 400
    - _需求：6.1, 6.2, 6.3, 6.4, 7.2_

  - [x] 4.2 创建 `internal/biz/user_role_biz.go`，实现 UserRoleBiz 结构体
    - 持有 `*gorm.DB` 和 `*casbin.Enforcer`
    - 实现 Assign（创建关联 + AddRoleForUser(userName, roleName)）
    - 实现 Remove（删除关联 + DeleteRoleForUser）
    - 实现 ListByUser（查询用户的角色列表，JOIN roles 表）
    - Assign 前校验 user_id 和 role_id 是否存在，不存在返回 400
    - _需求：5.1, 5.2, 5.3, 5.4, 7.3_

  - [x] 4.3 为 RouterRoleBiz 和 UserRoleBiz 编写单元测试
    - 测试 Assign 时外键校验逻辑
    - 测试 Casbin AddPolicy/RemovePolicy 和 AddRoleForUser/DeleteRoleForUser 调用
    - _需求：5.4, 6.4, 7.2, 7.3_

- [x] 5. 检查点 - 确认业务逻辑层
  - 确保所有 biz 层代码编译通过，如有问题请向用户确认。

- [x] 6. 实现 Casbin 策略全量同步并重构 core/casbin.go
  - [x] 6.1 创建 `internal/biz/casbin_sync.go`，实现 CasbinSync 结构体
    - 持有 `*gorm.DB` 和 `*casbin.Enforcer`
    - 实现 LoadAll 方法：清除现有策略 → 从 router_roles JOIN routers JOIN roles 加载所有策略并批量 AddPolicy → 从 user_roles JOIN users JOIN roles 加载所有角色绑定并批量 AddRoleForUser → SavePolicy
    - 同步失败时记录 slog 错误日志并返回 error
    - _需求：7.1, 7.5_

  - [x] 6.2 重构 `core/casbin.go`，移除硬编码策略
    - 删除 `e.AddPolicy("customer", "/web2", "POST")` 和 `e.AddRoleForUser("zhangsan", "customer")` 及 `e.SavePolicy()` 调用
    - 保留 NewCasbinAdapter 函数的 Enforcer 初始化和 isSuper 自定义函数注册
    - _需求：7.4_

  - [x] 6.3 为 CasbinSync.LoadAll 编写单元测试
    - 测试全量加载后 Enforcer 中策略数量与数据库记录一致
    - _需求：7.1_

- [x] 7. 注册 API 路由并整合到 main.go
  - [x] 7.1 修改 `cmd/casbingorm/main.go`，初始化所有 Biz 实例并注册路由组
    - 在 Enforcer 创建后、路由注册前，调用 CasbinSync.LoadAll 全量同步策略
    - 创建 `/api/routers` 路由组，绑定 RouterBiz 的 Create/Delete/Update/List
    - 创建 `/api/roles` 路由组，绑定 RoleBiz 的 Create/Delete/Update/List
    - 创建 `/api/users` 路由组，绑定 UserBiz 的 Create/Delete/Update/List
    - 创建 `/api/user-roles` 路由组，绑定 UserRoleBiz 的 Assign/Remove/ListByUser
    - 创建 `/api/router-roles` 路由组，绑定 RouterRoleBiz 的 Assign/Remove/ListByRole
    - 将 db 和 enforcer 实例传递给各 Biz 构造函数
    - _需求：7.1, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6_

  - [ ] 7.2 为 API 路由编写集成测试
    - 使用 httptest 测试各路由组的请求响应
    - 测试参数校验失败返回 400 的场景
    - _需求：2.5, 3.5, 5.4, 6.4_

- [ ] 8. 最终检查点 - 确保所有功能正常
  - 确保所有代码编译通过，测试通过，如有问题请向用户确认。

## 备注

- 带 `*` 标记的任务为可选任务，可跳过以加快 MVP 进度
- 每个任务都引用了对应的需求编号，确保可追溯性
- 检查点任务用于阶段性验证，确保增量开发的正确性
- 项目使用 Go 语言，框架为 Gin + GORM + Casbin，所有代码遵循现有项目结构
