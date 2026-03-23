package main

import (
	"casbin-gin/pkg/response"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	zh_translations "github.com/go-playground/validator/v10/translations/zh"
)

var trans ut.Translator

func init() {
	// 创建翻译器 使用了中文包
	uni := ut.New(zh.New())
	trans, _ = uni.GetTranslator("zh")

	// 注册翻译器
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if ok {
		_ = zh_translations.RegisterDefaultTranslations(v, trans)
	}
}

func ValidateErr(err error) string {
	errs, ok := err.(validator.ValidationErrors)
	if !ok {
		return err.Error()
	}
	var list []string
	for _, e := range errs {
		list = append(list, e.Translate(trans))
	}
	return strings.Join(list, ";")
}

func main() {

	r := gin.Default()
	gin.SetMode(gin.ReleaseMode)

	r.POST("post1", func(c *gin.Context) {
		type User struct {
			Name  string `json:"name" binding:"required"`
			Email string `json:"email" binding:"required,email"`
		}
		var user User
		err := c.ShouldBindJSON(&user)
		if err != nil {
			// 会存在参数验证失败 内置和自定义验证规则 ValidateErr获取失败的原因
			response.BadRequest(c, user, &response.ResponseOption{
				Msg: ValidateErr(err), // tag: 验证的字符串
			})
			return
		}
		response.Success(c, user, nil)
	})

	r.Run(":8080")
}

// // 不能为空，并且不能没有这个字段
// required： 必填字段，如：binding:"required"

// // 针对字符串的长度
// min 最小长度，如：binding:"min=5"
// max 最大长度，如：binding:"max=10"
// len 长度，如：binding:"len=6"

// // 针对数字的大小
// eq 等于，如：binding:"eq=3"
// ne 不等于，如：binding:"ne=12"
// gt 大于，如：binding:"gt=10"
// gte 大于等于，如：binding:"gte=10"
// lt 小于，如：binding:"lt=10"
// lte 小于等于，如：binding:"lte=10"

// // 针对同级字段的
// eqfield 等于其他字段的值，如：PassWord string `binding:"eqfield=Password"`
// nefield 不等于其他字段的值

// - 忽略字段，如：binding:"-" 或者不写

// // 枚举  只能是red 或green
// oneof=red green

// // 字符串
// contains=fengfeng  // 包含fengfeng的字符串
// excludes // 不包含
// startswith  // 字符串前缀
// endswith  // 字符串后缀

// // 数组
// dive  // dive后面的验证就是针对数组中的每一个元素

// // 网络验证
// ip
// ipv4
// ipv6
// uri
// url
// // uri 在于I(Identifier)是统一资源标示符，可以唯一标识一个资源。
// // url 在于Locater，是统一资源定位符，提供找到该资源的确切路径

// // 日期验证  1月2号下午3点4分5秒在2006年
// datetime=2006-01-02
