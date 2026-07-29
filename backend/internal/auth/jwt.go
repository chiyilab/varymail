// Package auth JWT 签发与校验。JWT 有效期 24 小时，签发超过 2 小时后自动续签；
// Redis 只保存每个用户最新一次签发的 JWT（user_jwt:<id>），请求携带的与
// Redis 中不一致即视为已在别处登录，被挤下线。
package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

const (
	TokenTTL     = 24 * time.Hour // JWT 有效期
	RefreshAfter = 2 * time.Hour  // 签发超过该时长后自动续签
	keyPrefix    = "user_jwt:"
)

var (
	ErrInvalidToken = errors.New("无效的登录凭证")
	ErrKickedOut    = errors.New("账号已在其他设备登录")
)

type Claims struct {
	UserID uint   `json:"uid"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Issue 签发新 JWT 并写入 Redis（覆盖旧的，实现单点登录）。
func Issue(ctx context.Context, rdb *redis.Client, secret string, userID uint, name, role string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Name:   name,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(TokenTTL)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	if rdb == nil {
		return "", errors.New("redis 未连接")
	}
	if err := rdb.Set(ctx, keyPrefix+fmt.Sprint(userID), token, TokenTTL).Err(); err != nil {
		return "", err
	}
	return token, nil
}

// Validate 校验 JWT 与 Redis 中的一致性。
// 返回 claims 以及 newToken（签发超过 RefreshAfter 时自动续签的新 JWT，无需续签时为空）。
func Validate(ctx context.Context, rdb *redis.Client, secret, tokenStr string) (*Claims, string, error) {
	claims := &Claims{}
	tok, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil || !tok.Valid {
		return nil, "", ErrInvalidToken
	}

	if rdb == nil {
		return nil, "", ErrInvalidToken
	}
	stored, err := rdb.Get(ctx, keyPrefix+fmt.Sprint(claims.UserID)).Result()
	if err != nil || stored != tokenStr {
		return nil, "", ErrKickedOut
	}

	// 签发超过 RefreshAfter 自动续签
	if claims.IssuedAt != nil && time.Since(claims.IssuedAt.Time) > RefreshAfter {
		newToken, err := Issue(ctx, rdb, secret, claims.UserID, claims.Name, claims.Role)
		if err == nil {
			return claims, newToken, nil
		}
	}
	return claims, "", nil
}

// Revoke 注销：删除 Redis 中保存的 JWT。
func Revoke(ctx context.Context, rdb *redis.Client, userID uint) {
	if rdb != nil {
		rdb.Del(ctx, keyPrefix+fmt.Sprint(userID))
	}
}
