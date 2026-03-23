package main

import (
	"casbin-gin/constant"
	"casbin-gin/internal/biz"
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

	baseHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	handler := &ContextHandler{Handler: baseHandler}
	jsonLogger := slog.New(handler)
	slog.SetDefault(jsonLogger) // 全局默认logger

	r := gin.New()

	r.Use(middleware.NewTrace())          // 注入traceId并打印请求日志 同时注入token
	r.Use(middleware.NewCustomRecovery()) // 使用自定义异常恢复中间件
	// r.Use(middleware.NewGJwt())  避免使用全局路由 只有需要鉴权的分组才使用
	// Gin 的 Group 本质上不是在做路由隔离，而是创建一个共享中间件链的路由集合。两个 Group 前缀一样，最终注册到路由树上的路径不会冲突，因为具体路径（/loginIn 和 /web1）是不同的。
	// Gin 内部是按完整路径 + HTTP 方法匹配的，跟 Group 前缀无关 所以只是个自定义命名

	public := r.Group("/")
	public.POST("/loginIn", func(c *gin.Context) {
		// 调用业务层 设置jwt信息
		biz.NewUserInfoCase().Login(c)
	})

	auth := r.Group("/")           // "/" 随意密码
	auth.Use(middleware.NewGJwt()) // tag: 只有需要鉴权的分组才使用 jwt解析中间件 还有 权限验证中间件等
	// auth.Use(middleware.NewAuthorizer(e))
	auth.POST("/web1", func(c *gin.Context) {
		// 调用业务层 设置jwt信息
		response.Success(c, nil, nil)
	})

	// 设置自定义 404 处理
	r.NoRoute(func(c *gin.Context) {
		response.NotFound(c, nil, nil)
	})

	// 设置自定义 405 处理（方法不允许）
	r.NoMethod(func(c *gin.Context) {
		response.MethodNotAllowed(c, nil, nil)
	})

	r.Run("127.0.0.1:8000")
}
