# casbin-gin

基于 [Gin](https://github.com/gin-gonic/gin) + [Casbin](https://github.com/casbin/casbin) + [JWT](https://github.com/golang-jwt/jwt) 的 Go Web 权限管理学习项目，演示了 RBAC 权限控制、JWT 认证、自定义中间件等常见后端实践。

## 技术栈

- Go 1.23
- Gin — HTTP 框架
- Casbin — RBAC 权限控制引擎
- GORM + MySQL — ORM 与数据库
- golang-jwt/jwt/v4 — JWT 认证
- slog — 结构化日志（JSON 格式，支持 TraceID 链路追踪）

## 项目结构

```
├── cmd/
│   ├── casbingorm/        # Casbin + GORM 权限示例（含数据库策略加载）
│   ├── internaljwt/       # JWT 认证示例（路由分组鉴权）
│   ├── hmiddleware/       # 中间件示例
│   ├── request/           # 请求处理示例
│   ├── requestbind/       # 请求参数绑定示例
│   ├── requestvalidate/   # 请求参数校验示例
│   ├── requsetvalidate2/  # 请求参数校验示例2
│   ├── response/          # 响应处理示例
│   └── responsejson/      # JSON 响应示例
├── conf/                  # Casbin 模型与策略配置文件
│   ├── model.conf         # 基础 ACL 模型
│   ├── model2.conf        # RBAC 模型
│   ├── model3.conf        # RBAC + 超级管理员自定义函数
│   ├── policy.csv         # ACL 策略
│   └── policy2.csv        # RBAC 策略（含角色分配）
├── constant/              # 常量定义
├── core/
│   ├── casbin.go          # Casbin 初始化、策略加载、超级管理员判断
│   └── db.go              # GORM MySQL 数据库初始化
├── internal/
│   ├── biz/               # 业务逻辑层（登录、JWT 签发）
│   └── models/            # 数据模型（JWT Claims）
├── middleware/
│   ├── authz.go           # Casbin 权限验证中间件
│   ├── gjwt.go            # JWT 解析验证中间件
│   ├── custom_recovery.go # 自定义 panic 恢复中间件
│   └── trace.go           # TraceID 注入与请求日志中间件
├── pkg/response/          # 统一 HTTP 响应封装
└── templates/             # HTML 模板
```

## 快速开始

### 前置条件

- Go >= 1.23
- MySQL（`cmd/casbingorm` 示例需要）

### 运行

```bash
# 克隆项目
git clone https://github.com/icitybear/casbin-gin.git
cd casbin-gin

# 安装依赖
go mod tidy
```

运行 JWT 认证示例（无需数据库）：

```bash
go run cmd/internaljwt/main.go
# 服务监听 127.0.0.1:8000
```

运行 Casbin + GORM 权限示例（需要 MySQL）：

```bash
# 先修改 core/db.go 中的数据库连接配置
go run cmd/casbingorm/main.go
# 服务监听 127.0.0.1:8080
```

### 接口测试

登录获取 JWT Token：

```bash
curl -X POST http://127.0.0.1:8000/loginIn \
  -H "Content-Type: application/json" \
  -d '{"name":"citybear","pwd":"123456"}'
```

携带 Token 访问受保护接口：

```bash
curl -X POST http://127.0.0.1:8000/web1 \
  -H "Authorization: Bearer <your_jwt_token>"
```

## 核心功能说明

### JWT 认证

- 登录接口签发 JWT，有效期 24 小时
- JWT 中间件解析并验证 Token，支持黑名单机制
- 通过路由分组实现公开路由与鉴权路由分离

### Casbin RBAC 权限控制

- 支持三种模型配置：基础 ACL、RBAC、RBAC + 超级管理员
- 策略可通过 CSV 文件或 GORM 数据库加载
- 自定义 `isSuper` 函数实现超级管理员跳过权限检查

### 中间件

- TraceID — 每个请求注入唯一追踪 ID，贯穿日志链路
- CustomRecovery — 捕获 panic，返回统一错误响应，记录堆栈信息
- JWT — Token 解析验证
- Authz — Casbin 权限校验

## License

MIT
