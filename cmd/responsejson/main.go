package main

import (
	"casbin-gin/pkg/response"
	"context"
	"log/slog"
	"net"
	"net/http/httputil"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type contextKey string

const TraceIDKey contextKey = "trace_id"

// ContextHandler 从 context 中提取 TraceID 并添加到日志中
type ContextHandler struct {
	slog.Handler
}

func (h *ContextHandler) Handle(ctx context.Context, record slog.Record) error {
	if ctx != nil {
		if traceID, ok := ctx.Value(TraceIDKey).(string); ok && traceID != "" {
			record.AddAttrs(slog.String(string(TraceIDKey), traceID))
		}
	}
	return h.Handler.Handle(ctx, record)
}

func main() {
	gin.SetMode(gin.ReleaseMode) // 生产环境设为 ReleaseMode

	// 初始化 slog   除了标准输出也可以文件
	baseHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug, // 设置的日志等级 大于这个等级的才会打印
	})
	handler := &ContextHandler{Handler: baseHandler}
	jsonLogger := slog.New(handler)
	slog.SetDefault(jsonLogger)

	// tag: 使用 gin.New() 而不是 gin.Default()，避免内置日志干扰
	r := gin.New() // 不要用 gin.Default()

	// 添加 Logger 和 Recovery 中间件
	// r.Use(gin.Logger())     // gin日志中间件 默认打印到标准输出
	r.Use(SlogMiddleware()) // 注入traceId并打印请求日志
	r.Use(CustomRecovery()) // 使用自定义异常恢复中间件

	// 注册路由
	r.GET("/a1", func(c *gin.Context) {
		response.Success(c, nil, nil)
	})
	r.GET("/a2", func(c *gin.Context) {
		var respData = struct {
			Name string
		}{
			Name: "hello",
		}
		response.Success(c, respData, &response.ResponseOption{
			Msg: "how a successful response",
		})
	})
	r.GET("/b1", func(c *gin.Context) {
		response.UnprocessableEntity(c, nil, nil)
	})
	r.GET("/b2", func(c *gin.Context) {
		panic("panic something") // 有捕捉请求内部的panic程序不回崩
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

// SlogMiddleware 是一个 Gin 中间件，用于注入 TraceID
func SlogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 优先从请求头获取 TraceID，没有则生成新的
		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			traceID = uuid.New().String()
		}

		// 将 TraceID 注入到标准的 context.Context 中
		// 注意：Gin 的 c.Set 只在 Gin 内部生效，slog 需要标准库的 Context
		ctx := context.WithValue(c.Request.Context(), TraceIDKey, traceID) // "trace_id": "xxx" 绑定到该ctx了
		c.Request = c.Request.WithContext(ctx)

		// 将 TraceID 写入响应头，方便客户端追踪
		c.Header("X-Trace-ID", traceID)

		c.Next()

		// 请求结束后的汇总日志 日志等级info
		slog.InfoContext(c.Request.Context(), "请求信息",
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", c.Writer.Status()),
			slog.Int("body_size", c.Writer.Size()),
			slog.Duration("latency", time.Since(start)),
		)
	}
}

// CustomRecovery 自定义异常恢复中间件
func CustomRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				var brokenPipe bool
				// 检测是否是连接中断
				if ne, ok := err.(*net.OpError); ok {
					if se, ok := ne.Err.(*os.SyscallError); ok {
						if strings.Contains(strings.ToLower(se.Error()), "broken pipe") ||
							strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
							brokenPipe = true
						}
					}
				}

				// 获取堆栈信息
				stack := string(debug.Stack())

				// 获取原始请求内容（可选，方便排查是哪个参数导致的崩溃）
				httpRequest, _ := httputil.DumpRequest(c.Request, false)

				if brokenPipe {
					slog.ErrorContext(c.Request.Context(), "网络连接中断",
						slog.Any("error", err),
						slog.String("request", string(httpRequest)),
					)
					c.Abort()
					response.InternalServerError(c, nil, &response.ResponseOption{Msg: "network abort"})
					return
				}

				// tag: 获取traceId
				ctx := c.Request.Context()
				traceID, _ := ctx.Value(TraceIDKey).(string)
				// 除了打印 看是否赋值到返回json里
				slog.Error("exception catch", "error", err, "stack", stack, "traceID", traceID, "request", string(httpRequest))

				// c.AbortWithStatusJSON()
				c.Abort()
				response.InternalServerError(c, nil, &response.ResponseOption{Msg: "server internal error"})
			}
		}()
		c.Next()
	}
}
