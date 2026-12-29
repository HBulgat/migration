package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/model"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// challengeStore 维护一次性登录挑战码，防止明文密码传输与重放攻击。
type challengeStore struct {
	mu     sync.Mutex
	nonces map[string]time.Time
}

func newChallengeStore() *challengeStore {
	return &challengeStore{nonces: make(map[string]time.Time)}
}

// issue 生成一个指定有效期的一次性随机挑战码。
func (cs *challengeStore) issue(ttl time.Duration) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	nonce := hex.EncodeToString(buf)
	now := time.Now()
	cs.mu.Lock()
	defer cs.mu.Unlock()
	for k, exp := range cs.nonces {
		if now.After(exp) {
			delete(cs.nonces, k)
		}
	}
	if len(cs.nonces) > 4096 {
		cs.nonces = make(map[string]time.Time)
	}
	cs.nonces[nonce] = now.Add(ttl)
	return nonce, nil
}

// consume 校验并立即销毁挑战码，确保每个挑战码仅能使用一次。
func (cs *challengeStore) consume(nonce string) bool {
	if nonce == "" {
		return false
	}
	now := time.Now()
	cs.mu.Lock()
	defer cs.mu.Unlock()
	exp, ok := cs.nonces[nonce]
	if !ok {
		return false
	}
	delete(cs.nonces, nonce)
	return now.Before(exp)
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// authHandler 处理管理端登录挑战、非明文登录、登出撤销与当前用户查询。
type AuthHandler struct {
	cfg        AuthConfig
	challenges *challengeStore
	blacklist  *middleware.TokenBlacklist
}

func NewAuthHandler(cfg AuthConfig, blacklist *middleware.TokenBlacklist) *AuthHandler {
	return &AuthHandler{
		cfg:        cfg,
		challenges: newChallengeStore(),
		blacklist:  blacklist,
	}
}

// Challenge 下发 60 秒有效的一次性登录挑战码。
func (h *AuthHandler) Challenge(c *gin.Context) {
	nonce, err := h.challenges.issue(60 * time.Second)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeInternalError, "failed to generate challenge"))
		return
	}
	c.JSON(http.StatusOK, model.OK(gin.H{
		"nonce":      nonce,
		"expires_in": 60,
	}))
}

// Login 校验 Challenge-Response 哈希凭证并签发 HS256 JWT（拒绝明文密码）。
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Username     string `json:"username"`
		Nonce        string `json:"nonce"`
		PasswordHash string `json:"password_hash"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	if req.Nonce == "" || req.PasswordHash == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "challenge nonce and password_hash are required (plaintext password is not accepted)"))
		return
	}
	if !h.challenges.consume(req.Nonce) {
		c.JSON(http.StatusOK, model.Fail(model.CodeUnauthorized, "invalid or expired login challenge"))
		return
	}
	expectedPassHash := sha256Hex(h.cfg.Username + ":" + h.cfg.Password)
	expectedProof := sha256Hex(expectedPassHash + ":" + req.Nonce)
	userOK := subtle.ConstantTimeCompare([]byte(req.Username), []byte(h.cfg.Username)) == 1
	proofOK := subtle.ConstantTimeCompare([]byte(strings.ToLower(req.PasswordHash)), []byte(expectedProof)) == 1
	if !userOK || !proofOK {
		c.JSON(http.StatusOK, model.Fail(model.CodeUnauthorized, "invalid username or password"))
		return
	}

	exp := h.cfg.JWTExpiration
	if exp <= 0 {
		exp = 24 * time.Hour
	}
	now := time.Now()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": req.Username,
		"iat": now.Unix(),
		"exp": now.Add(exp).Unix(),
	})
	signed, err := tok.SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeInternalError, "failed to sign token"))
		return
	}
	c.JSON(http.StatusOK, model.OK(gin.H{
		"token":        signed,
		"username":     req.Username,
		"display_name": h.cfg.DisplayName,
	}))
}

// Logout 将当前请求的 JWT 加入撤销黑名单，使其立即失效。
func (h *AuthHandler) Logout(c *gin.Context) {
	if raw, ok := c.Get(middleware.ContextTokenKey); ok {
		if tokStr, ok := raw.(string); ok {
			var exp time.Time
			if expVal, ok := c.Get(middleware.ContextExpKey); ok {
				exp, _ = expVal.(time.Time)
			}
			h.blacklist.Revoke(tokStr, exp)
		}
	}
	c.JSON(http.StatusOK, model.OK(true))
}

// CurrentUser 返回当前已认证管理员的基本信息。
func (h *AuthHandler) CurrentUser(c *gin.Context) {
	user, _ := c.Get(middleware.ContextUserKey)
	c.JSON(http.StatusOK, model.OK(gin.H{
		"username":     user,
		"display_name": h.cfg.DisplayName,
	}))
}
