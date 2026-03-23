package middleware

import (
	"casbin-gin/constant"
	"casbin-gin/pkg/response"
	"log/slog"
	"net"
	"net/http/httputil"
	"os"
	"runtime/debug"
	"strings"

	"github.com/gin-gonic/gin"
)

// 自定义异常恢复中间件
func NewCustomRecovery() gin.HandlerFunc {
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
				traceID, _ := ctx.Value(constant.TraceIDKey).(string)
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
