# 技术设计文档：RBAC 管理前端

## 概述

本设计文档描述 RBAC 管理前端（rbac-frontend）的技术方案。该前端基于 Vue 3 (Composition API) + TDesign Vue Next + Vue Router + axios 构建，放置在 `web/` 目录下，提供路由管理、角色管理、用户管理、用户角色分配、角色路由分配五个功能模块的可视化操作界面。

前端通过 axios 调用后端 RESTful API（`http://127.0.0.1:8080`），后端统一返回 `{ code, msg, data }` 格式。前端负责数据展示、表单交互、操作反馈，不涉及鉴权逻辑。

## 架构

### 整体架构

```mermaid
graph TB
    subgraph "Vue 3 前端 (web/)"
        App[App.vue - 侧边栏布局]
        Router[Vue Router]
        Pages[页面组件]
        API[API 模块]
    end
    
    subgraph "页面组件"
        P1[RouterPage - 路由管理]
        P2[RolePage - 角色管理]
        P3[UserPage - 用户管理]
        P4[UserRolePage - 用户角色分配]
        P5[RouterRolePage - 角色路由分配]
    end
    
    subgraph "后端 API (Go/Gin)"
        BE["/api/routers, /api/roles, /api/users, /api/user-roles, /api/router-roles"]
    end
    
    App --> Router --> Pages
    Pages --> P1 & P2 & P3 & P4 & P5
    P1 & P2 & P3 & P4 & P5 --> API
    API -->|axios HTTP| BE
```

### 目录结构

```
web/
├── index.html
├── package.json
├── vite.config.js
├── src/
│   ├── main.js              # 入口，挂载 App + Router + TDesign
│   ├── App.vue               # 根组件，侧边栏导航布局
│   ├── router/
│   │   └── index.js          # Vue Router 路由配置
│   ├── api/
│   │   ├── request.js        # axios 实例封装
│   │   ├── router.js         # 路由 API
│   │   ├── role.js           # 角色 API
│   │   ├── user.js           # 用户 API
│   │   ├── userRole.js       # 用户角色 API
│   │   └── routerRole.js     # 角色路由 API
│   └── views/
│       ├── RouterPage.vue    # 路由管理页面
│       ├── RolePage.vue      # 角色管理页面
│       ├── UserPage.vue      # 用户管理页面
│       ├── UserRolePage.vue  # 用户角色分配页面
│       └── RouterRolePage.vue # 角色路由分配页面
```

### 设计决策

1. **不使用 Pinia/Vuex 状态管理**：各页面数据独立，无跨页面共享状态需求，直接在组件内管理状态即可。
2. **API 模块按资源拆分**：每个后端资源对应一个 API 文件，职责清晰。
3. **Composable 不单独抽取**：各页面 CRUD 逻辑相似但字段不同，直接在组件内实现，避免过度抽象。
4. **Vite 作为构建工具**：Vue 3 生态标准选择，开发体验好。

## 组件与接口

### API 客户端（`api/request.js`）

封装 axios 实例，统一配置和错误处理：

```javascript
import axios from 'axios'
import { MessagePlugin } from 'tdesign-vue-next'

const request = axios.create({
  baseURL: 'http://127.0.0.1:8080',
  timeout: 10000,
})

// 响应拦截器：非 2xx 时提取 msg 展示错误
request.interceptors.response.use(
  (response) => response.data,  // 直接返回 { code, msg, data }
  (error) => {
    const msg = error.response?.data?.msg || error.message || '请求失败'
    MessagePlugin.error(msg)
    return Promise.reject(error)
  }
)
```

### API 模块接口

每个 API 模块导出对应的 CRUD 函数：

| 模块 | 函数 | HTTP 方法 | 路径 |
|------|------|-----------|------|
| `api/router.js` | `getRouters()` | GET | `/api/routers` |
| | `createRouter(data)` | POST | `/api/routers` |
| | `updateRouter(id, data)` | PUT | `/api/routers/:id` |
| | `deleteRouter(id)` | DELETE | `/api/routers/:id` |
| `api/role.js` | `getRoles()` | GET | `/api/roles` |
| | `createRole(data)` | POST | `/api/roles` |
| | `updateRole(id, data)` | PUT | `/api/roles/:id` |
| | `deleteRole(id)` | DELETE | `/api/roles/:id` |
| `api/user.js` | `getUsers()` | GET | `/api/users` |
| | `createUser(data)` | POST | `/api/users` |
| | `updateUser(id, data)` | PUT | `/api/users/:id` |
| | `deleteUser(id)` | DELETE | `/api/users/:id` |
| `api/userRole.js` | `getUserRoles(userId)` | GET | `/api/user-roles/:userId` |
| | `assignUserRole(data)` | POST | `/api/user-roles` |
| | `removeUserRole(data)` | DELETE | `/api/user-roles` |
| `api/routerRole.js` | `getRoleRouters(roleId)` | GET | `/api/router-roles/:roleId` |
| | `assignRouterRole(data)` | POST | `/api/router-roles` |
| | `removeRouterRole(data)` | DELETE | `/api/router-roles` |

### 页面组件接口

每个 CRUD 页面（RouterPage、RolePage、UserPage）遵循统一模式：

```
Props: 无
State:
  - list: Array          // 列表数据
  - loading: boolean     // 表格加载状态
  - dialogVisible: boolean // 对话框显示状态
  - formData: Object     // 表单数据
  - isEdit: boolean      // 新增/编辑模式
  - submitting: boolean  // 提交中状态（防重复提交）

Methods:
  - fetchList()          // 加载列表
  - handleAdd()          // 打开新增对话框
  - handleEdit(row)      // 打开编辑对话框并回填数据
  - handleDelete(row)    // 确认删除
  - handleSubmit()       // 提交表单（新增或编辑）
```

关联分配页面（UserRolePage、RouterRolePage）模式：

```
State:
  - entityList: Array       // 用户/角色列表
  - selectedId: number|null // 当前选中的用户/角色 ID
  - assignedList: Array     // 已分配的角色/路由列表
  - loading: boolean
  - dialogVisible: boolean
  - availableList: Array    // 可选的角色/路由列表
  - submitting: boolean

Methods:
  - fetchEntities()         // 加载用户/角色列表
  - handleSelect(id)        // 选中实体，加载已分配列表
  - handleAssign()          // 打开分配对话框
  - confirmAssign(targetId) // 确认分配
  - handleRemove(item)      // 确认移除
```

### Vue Router 配置

```javascript
const routes = [
  { path: '/', redirect: '/routers' },
  { path: '/routers', component: () => import('../views/RouterPage.vue'), meta: { title: '路由管理' } },
  { path: '/roles', component: () => import('../views/RolePage.vue'), meta: { title: '角色管理' } },
  { path: '/users', component: () => import('../views/UserPage.vue'), meta: { title: '用户管理' } },
  { path: '/user-roles', component: () => import('../views/UserRolePage.vue'), meta: { title: '用户角色分配' } },
  { path: '/router-roles', component: () => import('../views/RouterRolePage.vue'), meta: { title: '角色路由分配' } },
]
```

## 数据模型

### 前端数据类型（与后端 JSON 字段对应）

```typescript
// 路由
interface Router {
  r_id: number
  r_name: string
  r_uri: string
  r_method: string   // GET | POST | PUT | DELETE
  r_status: number   // 0=禁用, 1=启用
}

// 角色
interface Role {
  role_id: number
  role_name: string
  role_pid: number      // 父角色 ID，0 表示顶级
  role_comment: string
}

// 用户
interface User {
  user_id: number
  user_name: string
}

// 用户角色关联
interface UserRole {
  id: number
  user_id: number
  role_id: number
}

// 路由角色关联
interface RouterRole {
  id: number
  router_id: number
  role_id: number
}

// 后端统一响应格式
interface ApiResponse<T> {
  code: number
  msg: string
  data: T
}
```

### 表单数据模型

| 页面 | 表单字段 | 校验规则 |
|------|---------|---------|
| RouterPage | r_name, r_uri, r_method, r_status | r_name 必填, r_uri 必填, r_method 必填（下拉选择） |
| RolePage | role_name, role_pid, role_comment | role_name 必填 |
| UserPage | user_name | user_name 必填 |
| UserRolePage | user_id, role_id | 通过选择操作确定，无需手动输入 |
| RouterRolePage | router_id, role_id | 通过选择操作确定，无需手动输入 |


## 正确性属性

*属性（Property）是指在系统所有合法执行中都应成立的特征或行为——本质上是对系统应做什么的形式化陈述。属性是人类可读规格说明与机器可验证正确性保证之间的桥梁。*

### 属性 1：API 错误信息统一展示

*对于任意* API 调用，当后端返回非 2xx HTTP 状态码时，响应体中的 `msg` 字段应被提取并通过 MessagePlugin.error 展示给用户。

**验证需求：1.5, 2.7, 7.3**

### 属性 2：创建操作流程完整性

*对于任意* CRUD 管理页面（路由、角色、用户）和任意合法的表单数据，提交新增表单后应满足：(1) 调用了正确的 POST API 端点并发送了表单数据，(2) 列表数据被刷新，(3) 对话框被关闭。

**验证需求：2.3, 3.3, 4.3**

### 属性 3：编辑对话框数据回填

*对于任意* CRUD 管理页面中的任意一行数据，点击编辑按钮后，弹出的对话框表单中各字段的值应与该行数据完全一致。

**验证需求：2.4, 3.4, 4.4**

### 属性 4：更新操作流程完整性

*对于任意* CRUD 管理页面和任意合法的编辑表单数据，提交编辑表单后应满足：(1) 调用了正确的 PUT API 端点并发送了更新数据，(2) 列表数据被刷新，(3) 对话框被关闭。

**验证需求：2.5, 3.5, 4.5**

### 属性 5：删除操作流程完整性

*对于任意* CRUD 管理页面中的任意一行数据，确认删除后应满足：(1) 调用了正确的 DELETE API 端点，(2) 列表数据被刷新。

**验证需求：2.6, 3.6, 4.6**

### 属性 6：选择实体后加载关联列表

*对于任意* 关联分配页面（用户角色、角色路由）和任意选中的实体 ID，选中后应调用对应的 GET API 获取已分配列表并展示。

**验证需求：5.2, 6.2**

### 属性 7：分配操作流程完整性

*对于任意* 关联分配页面和任意合法的分配参数，确认分配后应满足：(1) 调用了正确的 POST API 端点并发送了关联参数，(2) 已分配列表被刷新。

**验证需求：5.4, 6.4**

### 属性 8：移除操作流程完整性

*对于任意* 关联分配页面中的任意已分配项，确认移除后应满足：(1) 调用了正确的 DELETE API 端点并发送了关联参数，(2) 已分配列表被刷新。

**验证需求：5.5, 6.5**

### 属性 9：加载状态同步

*对于任意* 页面的 API 数据请求，请求进行中时对应表格的 loading 状态应为 true，请求完成后应为 false。

**验证需求：7.1**

### 属性 10：成功操作反馈

*对于任意* 成功的增删改操作，系统应通过 MessagePlugin.success 展示成功提示消息。

**验证需求：7.2**

### 属性 11：提交按钮防重复提交

*对于任意* 表单提交操作，提交按钮在请求进行中应处于禁用状态（submitting = true），请求完成后应恢复可用状态（submitting = false），无论请求成功或失败。

**验证需求：7.4**

## 错误处理

### API 层错误处理

1. **网络错误**：axios 响应拦截器捕获网络异常，展示通用错误提示"请求失败"
2. **HTTP 错误（4xx/5xx）**：拦截器从 `error.response.data.msg` 提取后端错误信息并展示
3. **超时**：axios 配置 10s 超时，超时后展示错误提示

### 页面层错误处理

1. **表单校验失败**：TDesign Form 组件内置校验，必填字段为空时阻止提交并展示校验提示
2. **删除角色存在子角色依赖**：后端返回 400，前端通过统一错误拦截器展示 msg（"存在子角色依赖，无法删除"）
3. **分配时 ID 不存在**：后端返回 400，前端通过统一错误拦截器展示 msg
4. **列表加载失败**：loading 状态恢复为 false，错误信息通过拦截器展示

### 状态恢复

- 所有操作失败后，`submitting` 状态恢复为 false，按钮可再次点击
- 对话框在操作失败时保持打开，用户可修改后重试
- `loading` 状态在请求完成（无论成功失败）后恢复为 false

## 测试策略

### 测试框架选择

- **单元测试 / 组件测试**：Vitest + @vue/test-utils + @testing-library/vue
- **属性测试**：fast-check（JavaScript 属性测试库）
- **API Mock**：msw（Mock Service Worker）或直接 mock axios

### 单元测试

单元测试聚焦于具体示例、边界情况和错误条件：

1. **API 模块测试**：验证各 API 函数调用了正确的 HTTP 方法和路径
2. **页面加载测试**：验证各页面挂载后调用了对应的列表 API
3. **对话框交互测试**：验证新增/编辑对话框的打开、关闭、数据回填
4. **删除确认测试**：验证删除操作弹出确认框
5. **错误展示测试**：验证 API 错误时 MessagePlugin.error 被调用
6. **角色删除依赖错误**：验证后端返回 400 时展示特定错误信息（边界情况）
7. **分配 ID 不存在错误**：验证后端返回 400 时展示错误信息（边界情况）

### 属性测试

属性测试使用 fast-check 库，每个属性测试至少运行 100 次迭代。每个测试通过注释引用设计文档中的属性编号。

标签格式：**Feature: rbac-frontend, Property {number}: {property_text}**

属性测试覆盖：

1. **属性 1 测试**：生成随机 HTTP 错误响应（随机状态码 400-599，随机 msg 字符串），验证拦截器提取并展示 msg
2. **属性 2 测试**：生成随机合法表单数据（随机字符串字段），验证创建流程的 API 调用、列表刷新、对话框关闭
3. **属性 3 测试**：生成随机行数据，验证编辑对话框回填值与行数据一致
4. **属性 4 测试**：生成随机合法编辑数据，验证更新流程的 API 调用、列表刷新、对话框关闭
5. **属性 5 测试**：生成随机行数据（随机 ID），验证删除流程的 API 调用和列表刷新
6. **属性 6 测试**：生成随机实体 ID，验证选中后调用正确的 GET API
7. **属性 7 测试**：生成随机关联参数（随机 user_id/role_id 或 router_id/role_id），验证分配流程
8. **属性 8 测试**：生成随机已分配项，验证移除流程
9. **属性 9 测试**：模拟随机延迟的 API 请求，验证 loading 状态在请求中为 true、完成后为 false
10. **属性 10 测试**：生成随机成功操作类型，验证 MessagePlugin.success 被调用
11. **属性 11 测试**：模拟随机延迟和随机成功/失败的请求，验证 submitting 状态在请求中为 true、完成后为 false

每个属性测试由单个 `fc.assert(fc.property(...))` 调用实现，对应设计文档中的一个正确性属性。
