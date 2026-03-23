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
		response.Success(c, id, nil)
	})

	// /get2/123/xxx // 动态参数模式 路由匹配就要按顺序对应且参数不能少 不然无法匹配
	r.GET("get2/:id/:name", func(c *gin.Context) {
		id := c.Param("id") // tag: Param 只获取路径参数（如 /post2/:id
		name := c.Param("name")

		response.Success(c, []string{id, name}, nil)
	})

	// tag: form表单提交
	// form-data格式（不管是get提交还是post提交）
	// ----------------------------853882779395683818968400
	// Content-Disposition: form-data; name="name"

	// xxx
	// ----------------------------853882779395683818968400
	// Content-Disposition: form-data; name="字段名"

	// 字段值
	// ----------------------------853882779395683818968400--
	// 对应的分隔符
	// Content-Type:[multipart/form-data; boundary=--------------------------052455317193517003536866]

	// x-www-form-urlencoded 提交方式只能是post url编码的方式
	// id=123&name=%E6%9E%AB%E6%9E%AB

	// PostForm获取表单数据（form-data 或 x-www-form-urlencoded），对 JSON 请求体是无效的
	// form-data格式 提交方式get
	r.GET("post1", func(c *gin.Context) {
		id := c.Query("id")
		name, ok := c.GetPostForm("name") // PostForm默认不使用ok PostForm数据一样能获取到只要是表单数据
		if !ok {
			fmt.Println("name empty")
		}
		response.Success(c, []string{id, name}, nil)
	})

	// form-data格式 提交方式post
	r.POST("post2", func(c *gin.Context) {
		id := c.Query("id")
		name := c.PostForm("name") // PostForm默认不使用ok

		response.Success(c, []string{id, name}, nil)
	})
	// x-www-form-urlencoded 提交方式只能是post
	// tag: url编码的表单数据是放在请求体里的，所以路由必须是 POST（或 PUT/PATCH），不能是 GET
	r.POST("post3", func(c *gin.Context) {
		id := c.Query("id")
		name := c.PostForm("name") // PostForm默认不使用ok

		response.Success(c, []string{id, name}, nil)
	})
	// json 数据 GET和POST都可以提交
	// {
	// 	"name": "xxx1"
	// }
	// 获取 JSON 数据需要用 c.ShouldBindJSON() 或 c.BindJSON() 把请求体绑定到一个结构体 PostForm获取不到json数据
	r.GET("post4", func(c *gin.Context) {
		id := c.Query("id")

		// tag: JSON 数据是结构化的，不像表单那样是简单的键值对，所以 Gin 需要通过反序列化把 JSON 映射到 Go 结构体。
		// ShouldBindJSON 内部就是调用 json.Unmarshal，同时会校验 Content-Type 是否为 application/json
		var req struct {
			Name string `json:"name"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Success(c, "参数错误", nil)
			return
		}

		response.Success(c, []any{id, req}, nil)
	})

	// 单文件上传 只能是post 表单form-data格式
	r.POST("file1", func(c *gin.Context) {
		fileHeader, err := c.FormFile("file1") // FormFile获取表单文件 文件默认字段名
		if err != nil {
			response.BadRequest(c, "参数错误", nil)
			return
		}
		// fileHeader的数据
		// "Filename": "风月.png", // 文件名
		// "Header": {
		//     "Content-Disposition": [
		//         "form-data; name=\"file1\"; filename=\"风月.png\"; filename*=UTF-8''%E9%A3%8E%E6%9C%88.png"
		//     ],
		//     "Content-Type": [
		//         "image/png"
		//     ]
		// },
		// "Size": 55406  // 文件大小，单位是字节
		err = c.SaveUploadedFile(fileHeader, "uploads/"+fileHeader.Filename)
		// file, _ := fileHeader.Open()
		// byteData, _ := io.ReadAll(file)
		// err = os.WriteFile("uploads/test1.png", byteData, 0666) // 写到文件里
		if err != nil {
			response.InternalServerError(c, "参数错误", nil)
			return
		}

		response.Success(c, fileHeader, nil)
	})
	// 多文件上传
	r.POST("file2", func(c *gin.Context) {
		form, err := c.MultipartForm() // MultipartForm 获取多文件的切片
		if err != nil {
			fmt.Println(err)
			return
		}
		for _, headers := range form.File {
			for _, fileHeader := range headers {
				c.SaveUploadedFile(fileHeader, "uploads/"+fileHeader.Filename)
			}
		}
		response.Success(c, "文件上传成功", nil)
	})

	// tag: 阅后即焚解决思路是：先把 body 读出来，然后用 io.NopCloser 包一个新的 bytes.Reader 塞回去，这样后续还能再读。
	// byteData, _ := io.ReadAll(c.Request.Body)
	// fmt.Println(string(byteData))
	// // 读了之后，body就没了，阅后即焚
	// c.Request.Body = io.NopCloser(bytes.NewReader(byteData))
	r.Run(":8080")
}
