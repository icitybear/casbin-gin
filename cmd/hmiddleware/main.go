package main

import (
	"casbin-gin/pkg/response"
	"fmt"

	"github.com/gin-gonic/gin"
)

func Get1(c *gin.Context) {
	fmt.Println("Get1")
	token, _ := c.Get("token") // tag: 获取中间件传输的参数
	fmt.Println(token)
	response.Success(c, "get1", nil)
}
func M1(c *gin.Context) {
	fmt.Println("M1 请求部分")
	c.Next()
	fmt.Println("M1 响应部分")
}
func M2(c *gin.Context) {
	fmt.Println("M2 请求部分")
	c.Next()
	fmt.Println("M2 响应部分")
}

// 全局中间件 主要看使用方式
func GM1(c *gin.Context) {
	fmt.Println("GM1 请求部分")
	c.Next()
	fmt.Println("GM1 响应部分")
}

func GM2(c *gin.Context) {
	fmt.Println("GM2 请求部分")
	c.Next()
	fmt.Println("GM2 响应部分")
}

func G1(c *gin.Context) {
	fmt.Println("G1 请求部分")
	c.Set("token", "abc123") // 设置参数 绑定在gin.Context的字段Keys map[any]any
	c.Next()                 // tag: 执行下一个中间件
	fmt.Println("G1 响应部分")
}
func G2(c *gin.Context) {
	fmt.Println("G2 请求部分")
	c.Next()
	fmt.Println("G2 响应部分")
}

func main() {

	r := gin.Default()
	gin.SetMode(gin.ReleaseMode)

	// tag: 顺序很重要 全局 > 组局部 > 指定
	// tag: 关于中间件可以使用 New包一层 返回值为对应闭包
	r.Use(G1) // 全局
	r.Use(G2)
	// tag: func(c *gin.Context) {} 本质就是Get1中间件
	r.GET("/get1", M1, M2, Get1) // 局部
	// G1 请求部分
	// G2 请求部分
	// M1 请求部分
	// M2 请求部分
	// Get1
	// M2 响应部分
	// M1 响应部分
	// G2 响应部分
	// G1 响应部分

	// 根据路由分组
	g := r.Group("api")
	g.Use(GM1, GM2) // tag: 该分组使用中间件
	g.GET("get1", func(c *gin.Context) {
		response.Success(c, "api/get1", nil)
	})
	// 请求 api/get1
	// G1 请求部分
	// G2 请求部分
	// GM1 请求部分
	// GM2 请求部分
	// GM2 响应部分
	// GM1 响应部分
	// G2 响应部分
	// G1 响应部分

	r.Run(":8080")
}
