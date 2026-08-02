// Package auth JWT 签发与校验。JWT 有效期 24 小时，签发超过 2 小时后自动续签；
// Redis 使用双槽位（:a / :b）存储 token，任一槽位命中即通过验证。
// 续签时新 token 写入对面槽位，旧槽位不立即删除，而是把 TTL 缩短为宽限期（5 分钟），
// 持有旧 token 的在途并发请求在宽限期内仍能命中，避免误判异地登录；
// 旧槽位剩余 TTL ≤ 宽限期即"已续签过"的标记，此时不再重复续签，
// 防止宽限期内的迟到请求把客户端已收到的新 token 覆盖掉。
// 续签前获取分布式锁（SETNX）防止并发续签覆盖。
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
	TokenTTL     = 24 * time.Hour
	RefreshAfter = 2 * time.Hour
	renewLockTTL = 5 * time.Second
	graceTTL     = 5 * time.Minute // 续签后旧 token 的宽限期，需大于前端最长请求耗时
	keyPrefix    = "user_jwt:"
	renewLockPre = "user_jwt_renew_lock:"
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

func slotKeyA(userID uint) string { return fmt.Sprintf("%s%d:a", keyPrefix, userID) }
func slotKeyB(userID uint) string { return fmt.Sprintf("%s%d:b", keyPrefix, userID) }
func lockKey(userID uint) string  { return fmt.Sprintf("%s%d", renewLockPre, userID) }

func newToken(secret string, userID uint, name, role string) (string, error) {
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
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// Issue 签发新 JWT：写入槽位 A，清空槽位 B（新会话挤掉旧会话）。
// Set + Del 用 MULTI/EXEC 原子提交：任一步失败则整体不生效、登录报错可重试，
// 避免出现"新 token 已写入但旧槽位没删掉"的中间态（旧会话残留并可能反挤新会话）。
func Issue(ctx context.Context, rdb *redis.Client, secret string, userID uint, name, role string) (string, error) {
	if rdb == nil {
		return "", errors.New("redis 未连接")
	}
	token, err := newToken(secret, userID, name, role)
	if err != nil {
		return "", err
	}
	pipe := rdb.TxPipeline()
	pipe.Set(ctx, slotKeyA(userID), token, TokenTTL)
	pipe.Del(ctx, slotKeyB(userID))
	if _, err := pipe.Exec(ctx); err != nil {
		return "", fmt.Errorf("写入登录态失败: %w", err)
	}
	return token, nil
}

// Validate 校验 JWT。任意槽位匹配即通过。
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

	uid := claims.UserID
	keyA, keyB := slotKeyA(uid), slotKeyB(uid)
	a, errA := rdb.Get(ctx, keyA).Result()
	b, errB := rdb.Get(ctx, keyB).Result()

	if a != tokenStr && b != tokenStr {
		// 区分"确实不存在"（redis.Nil）与"查不出来"（Redis 故障）：
		// 故障时 fail-open 放行——JWT 签名与有效期已校验通过，
		// 避免 Redis 短暂抖动把全员误判成异地登录（代价是故障期间单点登录不强制）。
		if (errA != nil && !errors.Is(errA, redis.Nil)) || (errB != nil && !errors.Is(errB, redis.Nil)) {
			return claims, "", nil
		}
		return nil, "", ErrKickedOut
	}

	if claims.IssuedAt != nil && time.Since(claims.IssuedAt.Time) > RefreshAfter {
		curKey, otherKey := keyA, keyB
		if b == tokenStr {
			curKey, otherKey = keyB, keyA
		}
		ttl, _ := rdb.TTL(ctx, curKey).Result()
		if ttl > graceTTL {
			// 正常续签：新 token 写对面槽位，旧槽位不删除，TTL 缩短为宽限期。
			// 宽限期内旧 token 仍可通过校验，并发在途请求不会被误判为异地登录。
			if ok, _ := rdb.SetNX(ctx, lockKey(uid), 1, renewLockTTL).Result(); ok {
				// 拿锁后重新检查 TTL：前面的检查和拿锁之间可能已被其他请求抢先续签
				if ttl2, _ := rdb.TTL(ctx, curKey).Result(); ttl2 <= graceTTL {
					if cur, err := rdb.Get(ctx, otherKey).Result(); err == nil && cur != "" {
						return claims, cur, nil
					}
					return claims, "", nil
				}
				newTok, err := newToken(secret, claims.UserID, claims.Name, claims.Role)
				if err != nil {
					return nil, "", err
				}
				// Set + Expire 原子提交：失败则本轮不续签（请求仍放行），
				// 避免出现"新 token 已写入但旧槽位未降级"的中间态。
				pipe := rdb.TxPipeline()
				pipe.Set(ctx, otherKey, newTok, TokenTTL)
				pipe.Expire(ctx, curKey, graceTTL)
				if _, err := pipe.Exec(ctx); err != nil {
					return claims, "", nil
				}
				return claims, newTok, nil
			}
		} else {
			// 当前槽位已处于宽限期 = 本轮已续签过。不再重复续签（避免覆盖新 token），
			// 并把对面槽位的当前有效 token 带回给客户端：若客户端之前没收到
			// 续签响应（网络抖动等），可借此自愈，避免宽限期结束后被挤下线。
			if cur, err := rdb.Get(ctx, otherKey).Result(); err == nil && cur != "" {
				return claims, cur, nil
			}
		}
	}
	return claims, "", nil
}

// Revoke 注销：清除两个槽位。
func Revoke(ctx context.Context, rdb *redis.Client, userID uint) {
	if rdb != nil {
		rdb.Del(ctx, slotKeyA(userID), slotKeyB(userID))
	}
}
