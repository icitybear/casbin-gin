package middleware

import (
	"casbin-gin/pkg/response"
	"fmt"
	"net/http"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
)

// tag: 比较特殊 因为该中间会传入额外的参数casbin.Enforcer，使用一个结构体包含该参数
type BasicAuthorizer struct {
	enforcer *casbin.Enforcer
	// 用来提示
	user string
	msg  string
}

func NewAuthorizer(e *casbin.Enforcer) gin.HandlerFunc {
	a := &BasicAuthorizer{enforcer: e}

	// 注入中间件
	return func(c *gin.Context) {
		userInfo, ok := c.Get("user")
		if !ok {
			a.RequireExpire(c)
			return // tag: 不屑会继续执行
		}
		a.user, _ = userInfo.(string)
		// tag: 本质user信息通过前面的jwt解析验证通过后 传递进来
		if !a.CheckPermission(c.Request) {
			a.RequirePermission(c)
			return
		}
		c.Next()
	}
}

// Uri权限检验
func (a *BasicAuthorizer) CheckPermission(r *http.Request) bool {
	if r.URL.Path == "/loginIn" {
		return true
	}
	allowed, err := a.enforcer.Enforce(a.user, r.URL.Path, r.Method)
	a.msg = fmt.Sprintf("%s:%s:%s access:%v", a.user, r.URL.Path, r.Method, allowed)
	if err != nil {
		panic(err)
	}

	return allowed
}

func (a *BasicAuthorizer) RequirePermission(c *gin.Context) {
	c.Abort()
	// c.Request.RequestURI
	response.MethodNotAllowed(c, a.user, &response.ResponseOption{
		Msg: a.msg,
	})
}

func (a *BasicAuthorizer) RequireExpire(c *gin.Context) {
	c.Abort()
	response.BadRequest(c, "token expired", nil)
}
