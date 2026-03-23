package middleware

import (
	"casbin-gin/constant"
	"context"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// 用于注入 TraceID 和最后打印请求
func NewTrace() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 优先从请求头获取 TraceID，没有则生成新的
		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			traceID = uuid.New().String()
		}
		// tag: c.Request.Header.Get("Authorization") jwt的信息在权限验证中间件使用
		// tag: gin中间件传递参数 Gin 的 c.Set 只在 Gin 内部生效
		tmpParam := c.GetHeader("token")
		c.Set("user", tmpParam) // 可以先设置 如果有jwt中间件的就解析后再设置

		// 将 TraceID 注入到标准的 context.Context 中
		// slog 需要标准库的 Context
		ctx := context.WithValue(c.Request.Context(), constant.TraceIDKey, traceID) // "trace_id": "xxx" 绑定到该ctx了
		// 补充设置头信息
		c.Request = c.Request.WithContext(ctx)

		// tag: 将 TraceID 写入响应头，方便客户端追踪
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
