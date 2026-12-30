package auth

import (
	"crypto/subtle"
	"errors"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	// ErrTokenRevoked 表示 JWT 已被登出撤销。
	ErrTokenRevoked = errors.New("token has been revoked")
	// ErrTokenInvalid 表示 JWT 签名无效、格式错误或已过期。
	ErrTokenInvalid = errors.New("invalid or expired token")
)

// Claims 表示通过校验后的 JWT 身份声明。
type Claims struct {
	Username  string
	ExpiresAt time.Time
}

// TokenBlacklist 记录已登出撤销的 JWT，并在令牌自然过期后自动清理。
type TokenBlacklist struct {
	mu      sync.RWMutex
	entries map[string]time.Time
}

// NewTokenBlacklist 创建进程内 JWT 撤销黑名单。
func NewTokenBlacklist() *TokenBlacklist {
	return &TokenBlacklist{entries: make(map[string]time.Time)}
}

// Revoke 将指定令牌加入撤销列表，直至其自然过期。
func (b *TokenBlacklist) Revoke(token string, exp time.Time) {
	if b == nil || token == "" {
		return
	}
	now := time.Now()
	if exp.IsZero() {
		exp = now.Add(24 * time.Hour)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for k, t := range b.entries {
		if now.After(t) {
			delete(b.entries, k)
		}
	}
	b.entries[token] = exp
}

// IsRevoked 判断令牌是否处于有效撤销期内。
func (b *TokenBlacklist) IsRevoked(token string) bool {
	if b == nil || token == "" {
		return false
	}
	b.mu.RLock()
	exp, ok := b.entries[token]
	b.mu.RUnlock()
	if !ok {
		return false
	}
	return time.Now().Before(exp)
}

// JWTService 统一封装 HS256 JWT 的签发、校验与撤销黑名单检查。
type JWTService struct {
	secret     []byte
	expiration time.Duration
	blacklist  *TokenBlacklist
}

// NewJWTService 创建统一 JWT 服务。
func NewJWTService(secret string, expiration time.Duration, blacklist *TokenBlacklist) *JWTService {
	if expiration <= 0 {
		expiration = 24 * time.Hour
	}
	return &JWTService{
		secret:     []byte(secret),
		expiration: expiration,
		blacklist:  blacklist,
	}
}

// Sign 为指定用户名签发 HS256 JWT。
func (s *JWTService) Sign(username string) (string, error) {
	now := time.Now()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": username,
		"iat": now.Unix(),
		"exp": now.Add(s.expiration).Unix(),
	})
	return tok.SignedString(s.secret)
}

// Verify 校验 JWT 签名、有效期与撤销状态，返回解析后的身份声明。
func (s *JWTService) Verify(raw string) (*Claims, error) {
	if raw == "" {
		return nil, ErrTokenInvalid
	}
	if s.blacklist != nil && s.blacklist.IsRevoked(raw) {
		return nil, ErrTokenRevoked
	}
	tok, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return s.secret, nil
	})
	if err != nil || !tok.Valid {
		return nil, ErrTokenInvalid
	}
	claims := &Claims{}
	if mc, ok := tok.Claims.(jwt.MapClaims); ok {
		if sub, _ := mc["sub"].(string); sub != "" {
			claims.Username = sub
		}
		if expFloat, ok := mc["exp"].(float64); ok {
			claims.ExpiresAt = time.Unix(int64(expFloat), 0)
		}
	}
	return claims, nil
}

// Revoke 撤销指定 JWT。
func (s *JWTService) Revoke(raw string, exp time.Time) {
	s.blacklist.Revoke(raw, exp)
}

// VerifyInternalToken 以恒定时间比较校验内部服务令牌。
func VerifyInternalToken(got, expected string) bool {
	if expected == "" || got == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(expected)) == 1
}
