# 需求文档

## 简介

基于已有的后端 RBAC RESTful API 接口，构建一套简单的 RBAC 管理前端界面。使用 Vue 3 (Composition API) + TDesign Vue Next 组件库，提供路由管理、角色管理、用户管理、用户角色分配、角色路由分配五个功能模块的可视化操作界面。后端 API 返回统一格式 `{ code, msg, data }`。

## 术语表

- **RBAC_Frontend**: 基于 Vue 3 和 TDesign 构建的 RBAC 管理前端应用
- **Router_Page**: 路由管理页面，展示路由列表并提供增删改操作
- **Role_Page**: 角色管理页面，展示角色列表并提供增删改操作
- **User_Page**: 用户管理页面，展示用户列表并提供增删改操作
- **UserRole_Page**: 用户角色分配页面，管理用户与角色的关联关系
- **RouterRole_Page**: 角色路由分配页面，管理角色与路由的关联关系
- **API_Client**: 封装后端 API 调用的 HTTP 客户端模块
- **TDesign_Table**: TDesign 组件库中的表格组件，用于展示列表数据
- **TDesign_Dialog**: TDesign 组件库中的对话框组件，用于新增和编辑表单
- **TDesign_MessagePlugin**: TDesign 组件库中的消息提示插件，用于操作反馈

## 需求

### 需求 1：项目基础架构

**用户故事：** 作为开发者，我希望搭建 Vue 3 + TDesign 的前端项目基础结构，以便在此基础上开发各管理页面。

#### 验收标准

1. THE RBAC_Frontend SHALL 使用 Vue 3 Composition API 和 TDesign Vue Next 组件库构建
2. THE RBAC_Frontend SHALL 包含一个侧边栏导航布局，提供路由管理、角色管理、用户管理、用户角色分配、角色路由分配五个导航入口
3. THE RBAC_Frontend SHALL 使用 Vue Router 实现页面路由切换
4. THE API_Client SHALL 封装 axios 实例，配置 baseURL 指向后端 API 地址（默认 `http://127.0.0.1:8080`）
5. THE API_Client SHALL 统一处理响应，当后端返回的 HTTP 状态码非 2xx 时，提取 msg 字段并通过 TDesign_MessagePlugin 展示错误提示

### 需求 2：路由管理页面

**用户故事：** 作为管理员，我希望在界面上管理系统路由，以便可视化地控制可被授权的 API 端点。

#### 验收标准

1. WHEN Router_Page 加载时，THE RBAC_Frontend SHALL 调用 `GET /api/routers` 获取路由列表并在 TDesign_Table 中展示，列包含路由名称、URI、请求方法、状态
2. WHEN 管理员点击"新增路由"按钮时，THE RBAC_Frontend SHALL 弹出 TDesign_Dialog 表单，包含路由名称（必填）、URI（必填）、请求方法（必填，下拉选择 GET/POST/PUT/DELETE）、状态字段
3. WHEN 管理员提交新增路由表单时，THE RBAC_Frontend SHALL 调用 `POST /api/routers` 发送 `{ r_name, r_uri, r_method, r_status }` 参数，成功后刷新列表并关闭对话框
4. WHEN 管理员点击某行的"编辑"按钮时，THE RBAC_Frontend SHALL 弹出 TDesign_Dialog 表单并回填该路由的当前数据
5. WHEN 管理员提交编辑路由表单时，THE RBAC_Frontend SHALL 调用 `PUT /api/routers/:id` 发送更新参数，成功后刷新列表并关闭对话框
6. WHEN 管理员点击某行的"删除"按钮时，THE RBAC_Frontend SHALL 弹出确认对话框，确认后调用 `DELETE /api/routers/:id`，成功后刷新列表
7. IF API 调用返回错误，THEN THE RBAC_Frontend SHALL 通过 TDesign_MessagePlugin 展示后端返回的错误信息

### 需求 3：角色管理页面

**用户故事：** 作为管理员，我希望在界面上管理角色，以便可视化地配置系统中的角色层级。

#### 验收标准

1. WHEN Role_Page 加载时，THE RBAC_Frontend SHALL 调用 `GET /api/roles` 获取角色列表并在 TDesign_Table 中展示，列包含角色名称、父角色ID、备注
2. WHEN 管理员点击"新增角色"按钮时，THE RBAC_Frontend SHALL 弹出 TDesign_Dialog 表单，包含角色名称（必填）、父角色ID、备注字段
3. WHEN 管理员提交新增角色表单时，THE RBAC_Frontend SHALL 调用 `POST /api/roles` 发送 `{ role_name, role_pid, role_comment }` 参数，成功后刷新列表并关闭对话框
4. WHEN 管理员点击某行的"编辑"按钮时，THE RBAC_Frontend SHALL 弹出 TDesign_Dialog 表单并回填该角色的当前数据
5. WHEN 管理员提交编辑角色表单时，THE RBAC_Frontend SHALL 调用 `PUT /api/roles/:id` 发送更新参数，成功后刷新列表并关闭对话框
6. WHEN 管理员点击某行的"删除"按钮时，THE RBAC_Frontend SHALL 弹出确认对话框，确认后调用 `DELETE /api/roles/:id`，成功后刷新列表
7. IF 删除角色时后端返回 400 错误（存在子角色依赖），THEN THE RBAC_Frontend SHALL 通过 TDesign_MessagePlugin 展示"存在子角色依赖，无法删除"的提示

### 需求 4：用户管理页面

**用户故事：** 作为管理员，我希望在界面上管理用户，以便可视化地维护系统中的用户信息。

#### 验收标准

1. WHEN User_Page 加载时，THE RBAC_Frontend SHALL 调用 `GET /api/users` 获取用户列表并在 TDesign_Table 中展示，列包含用户ID、用户名
2. WHEN 管理员点击"新增用户"按钮时，THE RBAC_Frontend SHALL 弹出 TDesign_Dialog 表单，包含用户名（必填）字段
3. WHEN 管理员提交新增用户表单时，THE RBAC_Frontend SHALL 调用 `POST /api/users` 发送 `{ user_name }` 参数，成功后刷新列表并关闭对话框
4. WHEN 管理员点击某行的"编辑"按钮时，THE RBAC_Frontend SHALL 弹出 TDesign_Dialog 表单并回填该用户的当前数据
5. WHEN 管理员提交编辑用户表单时，THE RBAC_Frontend SHALL 调用 `PUT /api/users/:id` 发送更新参数，成功后刷新列表并关闭对话框
6. WHEN 管理员点击某行的"删除"按钮时，THE RBAC_Frontend SHALL 弹出确认对话框，确认后调用 `DELETE /api/users/:id`，成功后刷新列表

### 需求 5：用户角色分配页面

**用户故事：** 作为管理员，我希望在界面上为用户分配和移除角色，以便可视化地管理用户权限。

#### 验收标准

1. WHEN UserRole_Page 加载时，THE RBAC_Frontend SHALL 调用 `GET /api/users` 获取用户列表，展示为可选择的用户列表或下拉框
2. WHEN 管理员选择某个用户时，THE RBAC_Frontend SHALL 调用 `GET /api/user-roles/:userId` 获取该用户已分配的角色列表并展示
3. WHEN 管理员点击"分配角色"按钮时，THE RBAC_Frontend SHALL 弹出 TDesign_Dialog，展示可选角色列表（来自 `GET /api/roles`），供管理员选择要分配的角色
4. WHEN 管理员确认分配角色时，THE RBAC_Frontend SHALL 调用 `POST /api/user-roles` 发送 `{ user_id, role_id }` 参数，成功后刷新该用户的角色列表
5. WHEN 管理员点击已分配角色的"移除"按钮时，THE RBAC_Frontend SHALL 弹出确认对话框，确认后调用 `DELETE /api/user-roles` 发送 `{ user_id, role_id }` 参数，成功后刷新该用户的角色列表
6. IF 分配角色时后端返回 400 错误（用户ID或角色ID不存在），THEN THE RBAC_Frontend SHALL 通过 TDesign_MessagePlugin 展示后端返回的错误信息

### 需求 6：角色路由分配页面

**用户故事：** 作为管理员，我希望在界面上为角色分配和移除路由权限，以便可视化地管理角色可访问的 API 端点。

#### 验收标准

1. WHEN RouterRole_Page 加载时，THE RBAC_Frontend SHALL 调用 `GET /api/roles` 获取角色列表，展示为可选择的角色列表或下拉框
2. WHEN 管理员选择某个角色时，THE RBAC_Frontend SHALL 调用 `GET /api/router-roles/:roleId` 获取该角色已分配的路由列表并展示
3. WHEN 管理员点击"分配路由"按钮时，THE RBAC_Frontend SHALL 弹出 TDesign_Dialog，展示可选路由列表（来自 `GET /api/routers`），供管理员选择要分配的路由
4. WHEN 管理员确认分配路由时，THE RBAC_Frontend SHALL 调用 `POST /api/router-roles` 发送 `{ router_id, role_id }` 参数，成功后刷新该角色的路由列表
5. WHEN 管理员点击已分配路由的"移除"按钮时，THE RBAC_Frontend SHALL 弹出确认对话框，确认后调用 `DELETE /api/router-roles` 发送 `{ router_id, role_id }` 参数，成功后刷新该角色的路由列表
6. IF 分配路由时后端返回 400 错误（路由ID或角色ID不存在），THEN THE RBAC_Frontend SHALL 通过 TDesign_MessagePlugin 展示后端返回的错误信息

### 需求 7：操作反馈与加载状态

**用户故事：** 作为管理员，我希望在操作过程中获得清晰的反馈，以便了解操作是否成功。

#### 验收标准

1. WHILE API_Client 正在请求数据时，THE RBAC_Frontend SHALL 在对应的表格区域展示加载状态（TDesign_Table 的 loading 属性）
2. WHEN 增删改操作成功时，THE RBAC_Frontend SHALL 通过 TDesign_MessagePlugin 展示成功提示
3. WHEN 增删改操作失败时，THE RBAC_Frontend SHALL 通过 TDesign_MessagePlugin 展示后端返回的错误信息
4. WHEN 管理员提交表单时，THE RBAC_Frontend SHALL 禁用提交按钮防止重复提交，请求完成后恢复按钮状态
