package biz

import (
	"casbin-gin/internal/models"
	"casbin-gin/pkg/response"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	jwtv4 "github.com/golang-jwt/jwt/v4"
)

type UserInfoCase struct {
}

func NewUserInfoCase() *UserInfoCase {
	return &UserInfoCase{}
}

func (u *UserInfoCase) Login(ctx *gin.Context) {
	// todo: 验证登录名和密码以及验证码等参数
	type LoginParams struct {
		Name string `json:"name"`
		Pwd  string `json:"pwd"`
	}
	var loginParams LoginParams
	err := ctx.ShouldBindJSON(&loginParams)
	if err != nil {
		// 参数检验等
		response.BadRequest(ctx, loginParams, nil)
		return
	}
	loginName := loginParams.Name

	// 登录成功后生成jwt字符串并返回
	myClaims := models.UserInfoClaimsV2{
		Id:       1,
		UserName: loginParams.Name,
		// 嵌入的结构体
		RegisteredClaims: jwtv4.RegisteredClaims{
			ExpiresAt: jwtv4.NewNumericDate(time.Now().Add(time.Hour * 24)), // 设置JWT过期时间,此处设置为2小时
			IssuedAt:  jwtv4.NewNumericDate(time.Now()),
			Issuer:    "citybear", // 设置签发人
		},
	}
	slog.Info("[Login]#loginName:%s, myClaims:%+v", loginName, myClaims)

	claims := jwtv4.NewWithClaims(jwtv4.SigningMethodHS256, myClaims)
	// 加盐
	jwtStr, err := claims.SignedString([]byte(models.JwtSecretKey))
	if err != nil {
		response.InternalServerError(ctx, nil, nil)
	}
	response.Success(ctx, jwtStr, nil)
}
