package admin

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/HBulgat/migration-server/auth"
	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/model"
	"github.com/gin-gonic/gin"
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

// AuthHandler 处理管理端登录挑战、非明文登录、登出撤销与当前用户查询。
type AuthHandler struct {
	cfg        AuthConfig
	challenges *challengeStore
	jwtSvc     *auth.JWTService
}

// NewAuthHandler 创建管理端认证处理器。
func NewAuthHandler(cfg AuthConfig, blacklist *middleware.TokenBlacklist) *AuthHandler {
	return &AuthHandler{
		cfg:        cfg,
		challenges: newChallengeStore(),
		jwtSvc:     auth.NewJWTService(cfg.JWTSecret, cfg.JWTExpiration, blacklist),
	}
}

// Challenge 下发 60 秒有效的一次性登录挑战码。
// @Summary      获取登录挑战码
// @Description  获取 60 秒有效的一次性随机 nonce，用于前端与 CLI 执行非明文 Challenge-Response 登录
// @Tags         auth
// @Produce      json
// @Success      200  {object}  model.Result[ChallengeResponse]
// @Router       /api/v1/auth/challenge [get]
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
// @Summary      管理员非明文登录
// @Description  校验 SHA-256(SHA-256(username:password):nonce) 凭证并签发 HS256 JWT
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      LoginRequest  true  "登录挑战凭证"
// @Success      200   {object}  model.Result[LoginResponse]
// @Router       /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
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

	signed, err := h.jwtSvc.Sign(req.Username)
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
// @Summary      退出登录并撤销 JWT
// @Description  将当前 Bearer JWT 写入撤销黑名单，使其在 Admin API、CLI 与 MCP 中立即失效
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  model.Result[bool]
// @Router       /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	if raw, ok := c.Get(middleware.ContextTokenKey); ok {
		if tokStr, ok := raw.(string); ok {
			var exp time.Time
			if expVal, ok := c.Get(middleware.ContextExpKey); ok {
				exp, _ = expVal.(time.Time)
			}
			h.jwtSvc.Revoke(tokStr, exp)
		}
	}
	c.JSON(http.StatusOK, model.OK(true))
}

// CurrentUser 返回当前已认证管理员的基本信息。
// @Summary      查询当前登录管理员信息
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  model.Result[CurrentUserResponse]
// @Router       /api/v1/auth/query_current_user [get]
func (h *AuthHandler) CurrentUser(c *gin.Context) {
	user, _ := c.Get(middleware.ContextUserKey)
	c.JSON(http.StatusOK, model.OK(gin.H{
		"username":     user,
		"display_name": h.cfg.DisplayName,
	}))
}
