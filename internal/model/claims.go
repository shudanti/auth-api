package model

import "github.com/golang-jwt/jwt/v5"

type AccessTokenClaims struct {
	ID       uint64 `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Kind     int32  `json:"kind"`

	jwt.RegisteredClaims
}

type RefreshTokenClaims struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}
