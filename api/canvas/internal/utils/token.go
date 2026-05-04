package utils

import (
	"time"

	"github.com/dgrijalva/jwt-go"
)

type CanvasClaims struct {
	UserId   int64
	ExpireAt time.Time
	Iap      time.Time
	jwt.StandardClaims
}

// GenerateToken 生成token
func GenerateToken(userId int64, secret string, iap, expiredAt time.Time) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, CanvasClaims{
		UserId:   userId,
		ExpireAt: expiredAt,
		Iap:      iap,
	}).SignedString([]byte(secret))
}

// RefreshToken 刷新token
func RefreshToken(refreshToken string, secret string) (string, error) {
	return "", nil
}

func ParseToken(token, secret string) (*CanvasClaims, error) {
	var claims CanvasClaims
	_, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	return &claims, nil
}
