package main

import (
	"casbin-gin/pkg/response"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()
	gin.SetMode(gin.ReleaseMode)
	// /get1?id=123 // 查询参数的模式
	r.GET("get1", func(c *gin.Context) {
		id := c.Query("id") // tag: Query 只获取查询参数 ?id=xxx&&name=xxx
		fmt.Println(id)
		// type User struct {
		// 	Name string `uri:"name"` // 使用form tag一样识别
		// 	Age  int    `uri:"age"`
		// }
		// var user User
		// err := c.ShouldBindQuery(&user)
		// if err != nil {
		// 	panic(err)
		// }
		// response.Success(c, user, nil)

		type User2 struct {
			Name string `form:"name"`
			Age  int    `form:"age"`
		}
		var user2 User2
		err := c.ShouldBindQuery(&user2) // 只绑定 URL 查询参数
		if err != nil {
			panic(err)
		}
		response.Success(c, user2, nil)
	})
	r.GET("get2/:age/:name", func(c *gin.Context) {
		type User struct {
			Name string `uri:"name"`
			Age  int    `uri:"age"`
		}
		var user User
		err := c.ShouldBindUri(&user) //  只绑定路径参数
		if err != nil {
			panic(err)
		}
		response.Success(c, user, nil)
	})

	r.POST("post1", func(c *gin.Context) {
		id := c.Query("id")
		fmt.Println(id)
		type User struct {
			Name string `form:"name"`
			Age  int    `form:"age"`
			Id   int    `form:"id"` // 如果是查询参数 只有使用 x-www-form-urlencoded的时候会绑定
		}
		var user User
		// 自动识别 Content-Type，支持 form-data / urlencoded / json
		err := c.ShouldBind(&user) // form-data x-www-form-urlencoded json的时候都会绑定 json的时候一般使用json标签
		// 以前旧版不识别 json
		if err != nil {
			panic(err)
		}
		response.Success(c, user, nil)
	})

	r.POST("post2", func(c *gin.Context) {
		type User struct {
			Name string `json:"name"`
			Age  int    `json:"age"`
		}
		var user User
		err := c.ShouldBindJSON(&user) // form-data x-www-form-urlencoded
		// tag: json的时候都会绑定 json的时候一般使用json标签
		if err != nil {
			panic(err)
		}
		response.Success(c, user, nil)
	})

	r.POST("post3", func(c *gin.Context) {
		type User struct {
			Name string `json:"name"`
			Age  int    `json:"age"`
		}
		var user User
		err := c.ShouldBindBodyWithJSON(&user) // tag: ShouldBindBodyWithJSON 只接受 JSON 格式的 body 数据，而且请求的 Content-Type 必须是 application/json
		// tag: 阅后即焚
		// ShouldBindBodyWithJSON 读取 body 后会缓存起来，允许你多次绑定同一个 body（比如先绑定到 struct A 再绑定到 struct B）。
		// 而 ShouldBindJSON 读完 body 就消耗掉了，第二次绑定会拿到空数据。

		if err != nil {
			panic(err)
		}
		response.Success(c, user, nil)
	})

	r.POST("head1", func(c *gin.Context) {
		type User struct {
			// 自定义参数
			Token string `header:"token"`
			// 默认参数
			UserAgent   string `header:"User-Agent"`
			ContentType string `header:"Content-Type"`
		}
		var user User
		err := c.ShouldBindHeader(&user)
		if err != nil {
			panic(err)
		}
		response.Success(c, user, nil)
	})

	r.Run(":8080")
}
