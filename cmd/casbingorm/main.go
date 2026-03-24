package main

import (
	"casbin-gin/constant"
	"casbin-gin/core"
	"casbin-gin/internal/biz"
	"casbin-gin/internal/models"
	"casbin-gin/middleware"
	"casbin-gin/pkg/response"
	"context"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
)

// ContextHandler 从 context 中提取 TraceID 并添加到日志中
type ContextHandler struct {
	slog.Handler
}

func (h *ContextHandler) Handle(ctx context.Context, record slog.Record) error {
	if ctx != nil {
		if traceID, ok := ctx.Value(constant.TraceIDKey).(string); ok && traceID != "" {
			record.AddAttrs(slog.String(string(constant.TraceIDKey), traceID))
		}
	}
	return h.Handler.Handle(ctx, record)
}

func main() {
	gin.SetMode(gin.ReleaseMode) // 生产环境设为 ReleaseMode

	// 初始化 slog  目前使用json 除了标准输出也可以文件
	baseHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug, // 设置的日志等级 大于这个等级的才会打印
	})
	handler := &ContextHandler{Handler: baseHandler} // 包一层slog.Handler
	jsonLogger := slog.New(handler)
	// slog.SetDefault() 会把你创建的 logger 设置为全局默认logger。之后在项目任何地方直接调用 slog.Info()、slog.Error() 等包级别函数，都会走这个 JSON 格式的 logger，包括中间件和其他包里的调用。
	// 不调用 slog.SetDefault()，那这个 logger 就只是一个局部变量，只有显式传递 jsonLogger.Info(...) 才
	slog.SetDefault(jsonLogger) // 整个进程里，不管哪个包、哪个文件，只要用 slog.Info()、slog.Error() 这些包级别函数，拿到的都是同一个 logger 实例，不会创建新的

	db, err := core.InitDatabase()
	if err != nil {
		panic(err)
	}
	// db.AutoMigrate(&gormadapter.CasbinRule{}) // 建表语句
	if err := db.AutoMigrate(&models.Router{}, &models.Role{}, &models.User{}, &models.RouterRole{}, &models.UserRole{}); err != nil {
		panic(err)
	}
	enforce, err := core.NewCasbinAdapter(db)
	if err != nil {
		panic(err)
	}

	// 启动时全量同步 Casbin 策略
	casbinSync := biz.NewCasbinSync(db, enforce)
	if err := casbinSync.LoadAll(); err != nil {
		slog.Error("casbin sync load all failed", "error", err)
	}

	// 初始化所有 Biz 实例
	routerBiz := biz.NewRouterBiz(db, enforce)
	roleBiz := biz.NewRoleBiz(db, enforce)
	userBiz := biz.NewUserBiz(db, enforce)
	userRoleBiz := biz.NewUserRoleBiz(db, enforce)
	routerRoleBiz := biz.NewRouterRoleBiz(db, enforce)

	// tag: 使用 gin.New() 而不是 gin.Default()，避免内置日志干扰
	r := gin.New() // 不要用 gin.Default()

	r.Use(middleware.NewTrace())             // 注入traceId并打印请求日志 同时注入token
	r.Use(middleware.NewCustomRecovery())    // 使用自定义异常恢复中间件
	r.Use(middleware.NewAuthorizer(enforce)) // 权限验证中间件

	// 注册 RBAC 管理 API 路由组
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

	r.GET("/web1", func(c *gin.Context) {
		response.Success(c, "web1 get success", nil)
	})

	r.GET("/web2", func(c *gin.Context) {
		response.Success(c, "web2 get success", nil)
	})
	r.POST("/web2", func(c *gin.Context) {
		response.Success(c, "web2 post success", nil)
	})

	// 设置自定义 404 处理
	r.NoRoute(func(c *gin.Context) {
		response.NotFound(c, nil, nil)
	})

	// 设置自定义 405 处理（方法不允许）
	r.NoMethod(func(c *gin.Context) {
		response.MethodNotAllowed(c, nil, nil)
	})

	r.Run("127.0.0.1:8080")
}

// 在正式项目中，可以统一放到中间件的模块中
