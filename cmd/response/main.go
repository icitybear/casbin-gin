package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type baseResponse1 struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func main() {
	// 1 初始化
	r := gin.Default()
	// 2 路由
	r.GET("/", func(c *gin.Context) {
		// c.String(200, "hello world") // 默认字符串

		// http.StatusOK = 200 这里是http服务返回的状态码
		c.JSON(http.StatusOK, baseResponse1{
			Code: 0,
			Msg:  "success",
			Data: "json data",
		})

		// 输出
		// {
		// "code": 0,
		// "msg": "success",
		// "data": "json data"
		// }

		// c.JSON(200, gin.H{
		// 	"code": 0,
		// 	"msg":  "ok",
		// })
	})

	// 加载模板 只有这里加载了模板，下面才能用 模板所在目录 tag: 相对于程序运行时的工作目录，不是相对于源文件位置
	//  go build ./cmd/response/main.go 生成的main未指定文件目录 默认就是项目根目录（因为终端命令是基于目录下执行）
	r.LoadHTMLGlob("templates/*")
	// code-runner.fileDirectoryAsCwd 控制的是 Code Runner 执行代码时的工作目录。
	// 设为 true：以当前文件所在的目录作为工作目录。比如你运行 main.go，工作目录就是 cmd/response/
	// 设为 false（默认）：以项目根目录作为工作目录

	r.GET("/index", func(c *gin.Context) {
		// 前后端分离比较使用后端返回模板 第三个参数是可以向HTML中传递数据
		c.HTML(200, "index.html", map[string]any{
			"title": "这是网页标题",
		})
	})
	gin.SetMode(gin.ReleaseMode) // 不想看到gin默认的那些debug输出 设置运行模式即可，默认是debug

	// 文件下载就是设置对应请求头信息
	r.GET("/down", func(c *gin.Context) {
		c.Header("Content-Type", "application/octet-stream") // 表示是文件流，唤起浏览器下载，一般设置了这个，就要设置文件名
		// c.Header("Content-Disposition", "attachment; filename=下载.txt") // 用来指定下载下来的文件名
		// c.File("文件下载.txt") // 路径错误也会404 c.File() 只会根据文件扩展名设置 Content-Type，不会设置 Content-Disposition
		// 手动读取文件再写入响应。
		c.FileAttachment("文件下载.txt", "下载1.txt")
	})

	// 3 监听运行 等价于 r.Run("0.0.0.0:8080")
	r.Run(":8080")
}
