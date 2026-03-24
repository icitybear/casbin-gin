# 实施计划：RBAC 管理前端

## 概述

基于 Vue 3 (Composition API) + TDesign Vue Next + Vue Router + axios + Vite 构建 RBAC 管理前端，放置在 `web/` 目录下。按照项目初始化 → API 层 → 页面组件 → 集成联调的顺序逐步实现。

## 任务

- [x] 1. 初始化项目结构与基础配置
  - [x] 1.1 使用 Vite 创建 Vue 3 项目，安装 tdesign-vue-next、vue-router、axios 依赖
    - 在 `web/` 目录下初始化项目
    - 配置 `vite.config.js`（开发代理可选）
    - 配置 `package.json` 脚本
    - _需求：1.1_

  - [x] 1.2 创建入口文件和根组件
    - 创建 `src/main.js`，挂载 App、注册 TDesign 和 Vue Router
    - 创建 `src/App.vue`，实现侧边栏导航布局（使用 TDesign Layout + Menu 组件），包含路由管理、角色管理、用户管理、用户角色分配、角色路由分配五个导航入口
    - _需求：1.1, 1.2, 1.3_

  - [x] 1.3 配置 Vue Router
    - 创建 `src/router/index.js`，定义五个页面路由（`/routers`, `/roles`, `/users`, `/user-roles`, `/router-roles`），默认重定向到 `/routers`
    - 使用路由懒加载
    - _需求：1.3_

  - [x] 1.4 封装 axios 实例
    - 创建 `src/api/request.js`，配置 baseURL（`http://127.0.0.1:8080`）、超时 10s
    - 实现响应拦截器：成功时直接返回 `response.data`；失败时提取 `error.response.data.msg` 并通过 `MessagePlugin.error` 展示
    - _需求：1.4, 1.5_

- [ ] 2. 检查点 - 确保项目可正常启动
  - 确保所有依赖安装完成，项目可正常启动，侧边栏导航和路由切换正常工作，如有问题请询问用户。

- [x] 3. 实现 API 模块
  - [x] 3.1 创建路由 API 模块（`src/api/router.js`）
    - 导出 `getRouters()`、`createRouter(data)`、`updateRouter(id, data)`、`deleteRouter(id)` 四个函数
    - 对应 GET/POST/PUT/DELETE `/api/routers` 端点
    - _需求：2.1, 2.3, 2.5, 2.6_

  - [x] 3.2 创建角色 API 模块（`src/api/role.js`）
    - 导出 `getRoles()`、`createRole(data)`、`updateRole(id, data)`、`deleteRole(id)` 四个函数
    - 对应 GET/POST/PUT/DELETE `/api/roles` 端点
    - _需求：3.1, 3.3, 3.5, 3.6_

  - [x] 3.3 创建用户 API 模块（`src/api/user.js`）
    - 导出 `getUsers()`、`createUser(data)`、`updateUser(id, data)`、`deleteUser(id)` 四个函数
    - 对应 GET/POST/PUT/DELETE `/api/users` 端点
    - _需求：4.1, 4.3, 4.5, 4.6_

  - [x] 3.4 创建用户角色 API 模块（`src/api/userRole.js`）
    - 导出 `getUserRoles(userId)`、`assignUserRole(data)`、`removeUserRole(data)` 三个函数
    - 对应 GET `/api/user-roles/:userId`、POST `/api/user-roles`、DELETE `/api/user-roles` 端点
    - _需求：5.2, 5.4, 5.5_

  - [x] 3.5 创建角色路由 API 模块（`src/api/routerRole.js`）
    - 导出 `getRoleRouters(roleId)`、`assignRouterRole(data)`、`removeRouterRole(data)` 三个函数
    - 对应 GET `/api/router-roles/:roleId`、POST `/api/router-roles`、DELETE `/api/router-roles` 端点
    - _需求：6.2, 6.4, 6.5_

- [x] 4. 实现路由管理页面（RouterPage）
  - [x] 4.1 创建 `src/views/RouterPage.vue`，实现完整 CRUD 功能
    - 页面加载时调用 `getRouters()` 获取列表，使用 TDesign Table 展示（列：路由名称、URI、请求方法、状态、操作）
    - 表格绑定 `loading` 状态，请求中显示加载动画
    - 实现"新增路由"按钮，点击弹出 TDesign Dialog 表单（r_name 必填、r_uri 必填、r_method 必填下拉选择 GET/POST/PUT/DELETE、r_status）
    - 实现"编辑"按钮，点击弹出 Dialog 并回填当前行数据
    - 实现"删除"按钮，点击弹出确认对话框，确认后调用删除 API
    - 表单提交时禁用提交按钮（submitting 状态），成功后刷新列表、关闭对话框、展示成功提示
    - 操作失败时通过 MessagePlugin 展示错误信息
    - _需求：2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 2.7, 7.1, 7.2, 7.3, 7.4_

  - [ ]* 4.2 编写 RouterPage 属性测试
    - **属性 2：创建操作流程完整性** - 验证提交新增表单后调用 POST API、列表刷新、对话框关闭
    - **属性 3：编辑对话框数据回填** - 验证编辑时表单字段与行数据一致
    - **属性 4：更新操作流程完整性** - 验证提交编辑表单后调用 PUT API、列表刷新、对话框关闭
    - **属性 5：删除操作流程完整性** - 验证确认删除后调用 DELETE API、列表刷新
    - **验证需求：2.3, 2.4, 2.5, 2.6**

- [x] 5. 实现角色管理页面（RolePage）
  - [x] 5.1 创建 `src/views/RolePage.vue`，实现完整 CRUD 功能
    - 页面加载时调用 `getRoles()` 获取列表，使用 TDesign Table 展示（列：角色名称、父角色ID、备注、操作）
    - 表格绑定 `loading` 状态
    - 实现"新增角色"按钮，点击弹出 Dialog 表单（role_name 必填、role_pid、role_comment）
    - 实现"编辑"按钮，点击弹出 Dialog 并回填当前行数据
    - 实现"删除"按钮，点击弹出确认对话框，确认后调用删除 API
    - 表单提交时禁用提交按钮，成功后刷新列表、关闭对话框、展示成功提示
    - 删除失败时（如存在子角色依赖）通过 MessagePlugin 展示后端错误信息
    - _需求：3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 7.1, 7.2, 7.3, 7.4_

  - [ ]* 5.2 编写 RolePage 属性测试
    - **属性 2：创建操作流程完整性**
    - **属性 3：编辑对话框数据回填**
    - **属性 4：更新操作流程完整性**
    - **属性 5：删除操作流程完整性**
    - **验证需求：3.3, 3.4, 3.5, 3.6**

- [x] 6. 实现用户管理页面（UserPage）
  - [x] 6.1 创建 `src/views/UserPage.vue`，实现完整 CRUD 功能
    - 页面加载时调用 `getUsers()` 获取列表，使用 TDesign Table 展示（列：用户ID、用户名、操作）
    - 表格绑定 `loading` 状态
    - 实现"新增用户"按钮，点击弹出 Dialog 表单（user_name 必填）
    - 实现"编辑"按钮，点击弹出 Dialog 并回填当前行数据
    - 实现"删除"按钮，点击弹出确认对话框，确认后调用删除 API
    - 表单提交时禁用提交按钮，成功后刷新列表、关闭对话框、展示成功提示
    - _需求：4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 7.1, 7.2, 7.3, 7.4_

  - [ ]* 6.2 编写 UserPage 属性测试
    - **属性 2：创建操作流程完整性**
    - **属性 3：编辑对话框数据回填**
    - **属性 4：更新操作流程完整性**
    - **属性 5：删除操作流程完整性**
    - **验证需求：4.3, 4.4, 4.5, 4.6**

- [x] 7. 检查点 - 确保三个 CRUD 页面功能正常
  - 确保路由管理、角色管理、用户管理三个页面的增删改查功能正常工作，如有问题请询问用户。

- [x] 8. 实现用户角色分配页面（UserRolePage）
  - [x] 8.1 创建 `src/views/UserRolePage.vue`，实现用户角色分配功能
    - 页面加载时调用 `getUsers()` 获取用户列表，展示为可选择的列表或下拉框
    - 选择用户后调用 `getUserRoles(userId)` 获取已分配角色列表并展示
    - 实现"分配角色"按钮，点击弹出 Dialog，调用 `getRoles()` 获取可选角色列表供选择
    - 确认分配后调用 `assignUserRole({ user_id, role_id })`，成功后刷新已分配角色列表、展示成功提示
    - 实现已分配角色的"移除"按钮，弹出确认对话框，确认后调用 `removeUserRole({ user_id, role_id })`，成功后刷新列表
    - 绑定 loading 和 submitting 状态
    - 操作失败时通过 MessagePlugin 展示后端错误信息
    - _需求：5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 7.1, 7.2, 7.3, 7.4_

  - [ ]* 8.2 编写 UserRolePage 属性测试
    - **属性 6：选择实体后加载关联列表** - 验证选中用户后调用 GET API 获取已分配角色
    - **属性 7：分配操作流程完整性** - 验证确认分配后调用 POST API、列表刷新
    - **属性 8：移除操作流程完整性** - 验证确认移除后调用 DELETE API、列表刷新
    - **验证需求：5.2, 5.4, 5.5**

- [x] 9. 实现角色路由分配页面（RouterRolePage）
  - [x] 9.1 创建 `src/views/RouterRolePage.vue`，实现角色路由分配功能
    - 页面加载时调用 `getRoles()` 获取角色列表，展示为可选择的列表或下拉框
    - 选择角色后调用 `getRoleRouters(roleId)` 获取已分配路由列表并展示
    - 实现"分配路由"按钮，点击弹出 Dialog，调用 `getRouters()` 获取可选路由列表供选择
    - 确认分配后调用 `assignRouterRole({ router_id, role_id })`，成功后刷新已分配路由列表、展示成功提示
    - 实现已分配路由的"移除"按钮，弹出确认对话框，确认后调用 `removeRouterRole({ router_id, role_id })`，成功后刷新列表
    - 绑定 loading 和 submitting 状态
    - 操作失败时通过 MessagePlugin 展示后端错误信息
    - _需求：6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 7.1, 7.2, 7.3, 7.4_

  - [ ]* 9.2 编写 RouterRolePage 属性测试
    - **属性 6：选择实体后加载关联列表** - 验证选中角色后调用 GET API 获取已分配路由
    - **属性 7：分配操作流程完整性** - 验证确认分配后调用 POST API、列表刷新
    - **属性 8：移除操作流程完整性** - 验证确认移除后调用 DELETE API、列表刷新
    - **验证需求：6.2, 6.4, 6.5**

- [x] 10. 检查点 - 确保所有页面功能正常
  - 确保五个页面全部功能正常工作，侧边栏导航切换正常，如有问题请询问用户。

- [ ]* 11. 编写全局属性测试
  - [ ]* 11.1 编写 API 错误处理属性测试
    - **属性 1：API 错误信息统一展示** - 验证非 2xx 响应时 msg 被提取并通过 MessagePlugin.error 展示
    - **验证需求：1.5, 2.7, 7.3**
  - [ ]* 11.2 编写加载状态属性测试
    - **属性 9：加载状态同步** - 验证请求中 loading 为 true，完成后为 false
    - **验证需求：7.1**
  - [ ]* 11.3 编写成功反馈属性测试
    - **属性 10：成功操作反馈** - 验证成功操作后 MessagePlugin.success 被调用
    - **验证需求：7.2**
  - [ ]* 11.4 编写防重复提交属性测试
    - **属性 11：提交按钮防重复提交** - 验证提交中按钮禁用，完成后恢复
    - **验证需求：7.4**

- [ ] 12. 最终检查点 - 确保所有功能完整
  - 确保所有页面功能正常，所有测试通过，如有问题请询问用户。

## 备注

- 标记 `*` 的任务为可选任务，可跳过以加快 MVP 进度
- 每个任务引用了对应的需求编号，确保可追溯性
- 检查点任务用于阶段性验证，确保增量开发的正确性
- 属性测试验证设计文档中定义的正确性属性
