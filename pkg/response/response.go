package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type baseResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

type ResponseOption struct {
	Msg string `json:"msg"`
}

// Success 返回200状态码, 默认返回成功
func Success(c *gin.Context, data any, opts *ResponseOption) {
	if opts == nil {
		opts = &ResponseOption{
			Msg: "success",
		}
	}
	c.JSON(http.StatusOK, baseResponse{
		Code: http.StatusOK,
		Msg:  opts.Msg,
		Data: data,
	})
}

// SuccessCreated 返回201状态码, 表示创建成功。常用于新增数据
func SuccessCreated(c *gin.Context, data any, opts *ResponseOption) {
	if opts == nil {
		opts = &ResponseOption{
			Msg: "success",
		}
	}
	c.JSON(http.StatusCreated, baseResponse{
		Code: http.StatusCreated,
		Msg:  opts.Msg,
		Data: data,
	})
}

// BadRequest 返回400错误, 常用于参数校验失败
func BadRequest(c *gin.Context, data any, opts *ResponseOption) {
	if opts == nil {
		opts = &ResponseOption{
			Msg: "bad request",
		}
	}
	c.JSON(http.StatusBadRequest, baseResponse{
		Code: http.StatusBadRequest,
		Msg:  opts.Msg,
		Data: data,
	})
}

// Unauthorized 401错误, 常用于权限校验失败
func Unauthorized(c *gin.Context, data any, opts *ResponseOption) {
	if opts == nil {
		opts = &ResponseOption{
			Msg: "unauthorized",
		}
	}
	c.JSON(http.StatusUnauthorized, baseResponse{
		Code: http.StatusUnauthorized,
		Msg:  opts.Msg,
		Data: data,
	})
}

// Forbidden 403错误, 常用于权限不足
func Forbidden(c *gin.Context, data any, opts *ResponseOption) {
	if opts == nil {
		opts = &ResponseOption{
			Msg: "forbidden",
		}
	}
	c.JSON(http.StatusForbidden, baseResponse{
		Code: http.StatusForbidden,
		Msg:  opts.Msg,
		Data: data,
	})
}

// NotFound 404错误, 常用于资源不存在
func NotFound(c *gin.Context, data any, opts *ResponseOption) {
	if opts == nil {
		opts = &ResponseOption{
			Msg: "not found",
		}
	}
	c.JSON(http.StatusNotFound, baseResponse{
		Code: http.StatusNotFound,
		Msg:  opts.Msg,
		Data: data,
	})
}

func MethodNotAllowed(c *gin.Context, data any, opts *ResponseOption) {
	if opts == nil {
		opts = &ResponseOption{
			Msg: "method not allowed",
		}
	}
	c.JSON(http.StatusMethodNotAllowed, baseResponse{
		Code: http.StatusMethodNotAllowed,
		Msg:  opts.Msg,
		Data: data,
	})
}

// UnprocessableEntity 422错误, 常用于客户端参数导致业务逻辑处理异常
func UnprocessableEntity(c *gin.Context, data any, opts *ResponseOption) {
	if opts == nil {
		opts = &ResponseOption{
			Msg: "unprocessable entity",
		}
	}
	c.JSON(http.StatusUnprocessableEntity, baseResponse{
		Code: http.StatusUnprocessableEntity,
		Msg:  opts.Msg,
		Data: data,
	})
}

// InternalServerError 500错误, 常用于服务器内部错误
func InternalServerError(c *gin.Context, data any, opts *ResponseOption) {
	if opts == nil {
		opts = &ResponseOption{
			Msg: "internal server error",
		}
	}
	c.JSON(http.StatusInternalServerError, baseResponse{
		Code: http.StatusInternalServerError,
		Msg:  opts.Msg,
		Data: data,
	})
}
