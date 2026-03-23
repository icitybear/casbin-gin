package models

import jwtv4 "github.com/golang-jwt/jwt/v4"

type UserInfoClaimsV2 struct {
	Id                     int    `json:"id"`
	UserName               string `json:"userName"`
	jwtv4.RegisteredClaims        // 内嵌标准的声明
}

const JwtSecretKey string = "secretKey"
