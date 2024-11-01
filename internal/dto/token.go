package entity

import "github.com/golang-jwt/jwt"

type AccessTokenClaims struct {
	ID       uint64 `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Kind     uint8  `json:"kind"`

	jwt.StandardClaims
}

type RefreshTokenClaims struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	jwt.StandardClaims
}
