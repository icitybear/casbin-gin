package main

import (
	"casbin-gin/pkg/response"
	"encoding/json"
	"fmt"
	"net"
	"reflect"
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

	// tag: 注册新标签 反射拿标签label
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		label := field.Tag.Get("label")
		if label == "" {
			label = field.Name
		}
		name := field.Tag.Get("json")
		return fmt.Sprintf("%s---%s", name, label)
	})

	// tag: 自定义函数验证规则 验证ip地址
	v.RegisterValidation("fip", func(fl validator.FieldLevel) bool {
		fmt.Println("fl.Field(): ", fl.Field())
		fmt.Println("fl.FieldName(): ", fl.FieldName())
		fmt.Println("fl.StructFieldName(): ", fl.StructFieldName())
		fmt.Println("fl.Parent(): ", fl.Parent())
		fmt.Println("fl.Top(): ", fl.Top())
		fmt.Println("fl.Param(): ", fl.Param())

		ip, ok := fl.Field().Interface().(string)
		if ok && ip != "" {
			// 传了值就去校验是不是IP地址
			ipObj := net.ParseIP(ip)
			return ipObj != nil // 是否正常返回id对象
		}
		return true
	})

	// fl.Field():  1232
	// fl.FieldName():  ip---ip地址
	// fl.StructFieldName():  Ip
	// fl.Parent():  { 12121@163.com 1232}
	// fl.Top():  &{ 12121@163.com 1232}
	// fl.Param():  1234
}

func ValidateErr(err error) any {
	errs, ok := err.(validator.ValidationErrors)
	if !ok {
		return err.Error()
	}
	var m = map[string]any{} // tag: 改造成返回map 把字段名翻译成对应label的中文名
	for _, e := range errs {
		msg := e.Translate(trans)

		tmpArr := strings.Split(msg, "---") // 对应标签注册时的分隔符
		m[tmpArr[0]] = tmpArr[1]
	}
	return m
}

func main() {

	r := gin.Default()
	gin.SetMode(gin.ReleaseMode)

	r.POST("post1", func(c *gin.Context) {
		type User struct {
			Name  string `json:"name" binding:"required" label:"用户名x"`
			Email string `json:"email" binding:"required,email"`
			Ip    string `json:"ip" binding:"fip=1234" label:"ip地址"` // tag: 自定义规则fip
		}
		var user User
		err := c.ShouldBindJSON(&user)
		if err != nil {
			msgBytes, _ := json.Marshal(ValidateErr(err))
			// 会存在参数验证失败 内置和自定义验证规则 ValidateErr获取失败的原因
			response.BadRequest(c, user, &response.ResponseOption{
				Msg: string(msgBytes), // tag: 验证的字符串
			})
			return
		}
		response.Success(c, user, nil)
	})

	r.Run(":8080")
}
