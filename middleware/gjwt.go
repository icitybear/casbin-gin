package middleware

import (
	"casbin-gin/internal/models"
	"casbin-gin/pkg/response"
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	jwtv4 "github.com/golang-jwt/jwt/v4"
)

func NewGJwt() gin.HandlerFunc {

	// whitelist := map[string]bool{
	// 	"/loginIn": true,
	// }

	return func(c *gin.Context) {
		// // 不需要jwt验证的情况 一般路由分组的时候使用对应中间件
		// if whitelist[c.FullPath()] {
		// 	c.Next()
		// 	return
		// }

		// 获取jwt
		jwtStr := GetAuthorization(c.Request)
		if jwtStr == "" {
			c.Abort()
			response.BadRequest(c, "token empty", nil)
			return
		}
		// 解析jwt
		userInfo, err := CheckJWT(c, jwtStr)
		if err != nil {
			c.Abort()
			response.BadRequest(c, "token expired", nil)
			return
		}
		c.Set("user", userInfo.UserName)

		c.Next()
	}
}

// 从上下文获取用户信息
func GetAuthorization(r *http.Request) string {
	// Basic用户+密码 "Authorization", "Basic "+basicAuth(username, password)
	// Bearer令牌 jwt形式 headers = {'Authorization': 'Bearer eyJhbGciOiJ...'}
	// 存在各种自定义的字段
	bearer := r.Header.Get("Authorization")
	bearerArr := strings.SplitN(bearer, " ", 2)
	return bearerArr[1]
}

// CheckJWT 解析 是否符合models.UserInfoClaimsV2
func CheckJWT(ctx context.Context, tokenString string) (*models.UserInfoClaimsV2, error) {
	// 如果是自定义Claim结构体则需要使用 ParseWithClaims 方法
	token, err := jwtv4.ParseWithClaims(tokenString, &models.UserInfoClaimsV2{}, func(token *jwtv4.Token) (i interface{}, err error) {
		// 直接使用标准的Claim则可以直接使用Parse方法
		// token, err := jwt.Parse(tokenString, func(token *jwt.Token) (i interface{}, err error) {
		return []byte(models.JwtSecretKey), nil
	})
	if err != nil {
		return nil, fmt.Errorf("[CheckJWT]#[ParseWithClaims]#%v", err)
	}

	// 对token对象中的Claim进行类型断言
	if claims, ok := token.Claims.(*models.UserInfoClaimsV2); ok && token.Valid { // 校验token
		// 用户id黑名单模式 有效期小于该时间的都是无效的
		// claims.Id 如果拉黑失效 存储对应的缓存时间
		var blackTime int
		if blackTime > 0 {
			if claims.IssuedAt != nil && claims.IssuedAt.Unix() < int64(blackTime) {
				return nil, fmt.Errorf("[CheckJWT]#%s", fmt.Sprintf("token已失效:%d", blackTime))
			}
		}

		return claims, nil
	}

	return nil, fmt.Errorf("[CheckJWT]#%s", "invalid")
}
