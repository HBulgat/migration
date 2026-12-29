package admin

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/HBulgat/migration-server/utils"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthConfig struct {
	Username      string
	Password      string
	DisplayName   string
	JWTSecret     string
	JWTExpiration time.Duration
}

type Deps struct {
	ConfigStore    configstore.Store
	RecordStore    recordstore.Store
	DiffEngine     *diff.Engine
	TokenBlacklist *middleware.TokenBlacklist
	Auth           AuthConfig
}

type challengeStore struct {
	mu     sync.Mutex
	nonces map[string]time.Time
}

func newChallengeStore() *challengeStore {
	return &challengeStore{nonces: make(map[string]time.Time)}
}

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

// RegisterHTTP mounts all Admin API routes with full protocol compatibility.
func RegisterHTTP(r *gin.Engine, deps Deps) {
	challenges := newChallengeStore()
	blacklist := deps.TokenBlacklist
	if blacklist == nil {
		blacklist = middleware.NewTokenBlacklist()
	}

	// One-time login challenge (prevents plaintext password transmission and replay)
	r.GET("/api/v1/auth/challenge", func(c *gin.Context) {
		nonce, err := challenges.issue(60 * time.Second)
		if err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeInternalError, "failed to generate challenge"))
			return
		}
		c.JSON(http.StatusOK, model.OK(gin.H{
			"nonce":      nonce,
			"expires_in": 60,
		}))
	})

	// Public login endpoint (requires challenge-response hash; rejects plaintext password)
	r.POST("/api/v1/auth/login", func(c *gin.Context) {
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
		if !challenges.consume(req.Nonce) {
			c.JSON(http.StatusOK, model.Fail(model.CodeUnauthorized, "invalid or expired login challenge"))
			return
		}
		expectedPassHash := sha256Hex(deps.Auth.Username + ":" + deps.Auth.Password)
		expectedProof := sha256Hex(expectedPassHash + ":" + req.Nonce)
		userOK := subtle.ConstantTimeCompare([]byte(req.Username), []byte(deps.Auth.Username)) == 1
		proofOK := subtle.ConstantTimeCompare([]byte(strings.ToLower(req.PasswordHash)), []byte(expectedProof)) == 1
		if !userOK || !proofOK {
			c.JSON(http.StatusOK, model.Fail(model.CodeUnauthorized, "invalid username or password"))
			return
		}
		exp := deps.Auth.JWTExpiration
		if exp <= 0 {
			exp = 24 * time.Hour
		}
		now := time.Now()
		tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": req.Username,
			"iat": now.Unix(),
			"exp": now.Add(exp).Unix(),
		})
		signed, err := tok.SignedString([]byte(deps.Auth.JWTSecret))
		if err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeInternalError, "failed to sign token"))
			return
		}
		c.JSON(http.StatusOK, model.OK(gin.H{
			"token":        signed,
			"username":     req.Username,
			"display_name": deps.Auth.DisplayName,
		}))
	})

	protected := r.Group("/api/v1", middleware.JWTWithBlacklist(deps.Auth.JWTSecret, blacklist))

	// Auth
	protected.POST("/auth/logout", func(c *gin.Context) {
		if raw, ok := c.Get(middleware.ContextTokenKey); ok {
			if tokStr, ok := raw.(string); ok {
				var exp time.Time
				if expVal, ok := c.Get(middleware.ContextExpKey); ok {
					exp, _ = expVal.(time.Time)
				}
				blacklist.Revoke(tokStr, exp)
			}
		}
		c.JSON(http.StatusOK, model.OK(true))
	})
	protected.GET("/auth/query_current_user", func(c *gin.Context) {
		user, _ := c.Get(middleware.ContextUserKey)
		c.JSON(http.StatusOK, model.OK(gin.H{
			"username":     user,
			"display_name": deps.Auth.DisplayName,
		}))
	})

	registerTaskRoutes(protected, deps)
	registerGrayRuleRoutes(protected, deps)
	registerDiffRuleRoutes(protected, deps)
	registerDiffRecordRoutes(protected, deps)
	registerAlertRuleRoutes(protected, deps)
	registerAlertTemplateRoutes(protected, deps)
}

func registerTaskRoutes(g *gin.RouterGroup, deps Deps) {
	t := g.Group("/migration_task")
	t.POST("/create", func(c *gin.Context) {
		var req struct {
			MigrationKey string                    `json:"migration_key"`
			Status       model.MigrationTaskStatus `json:"status"`
			Description  string                    `json:"description"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.MigrationKey) == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
			return
		}
		status := req.Status
		if status == 0 {
			status = model.StatusOld
		}
		if !status.IsValid() {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "invalid status (must be 1-7)"))
			return
		}
		task := &model.MigrationTask{
			MigrationKey: strings.TrimSpace(req.MigrationKey),
			Status:       status,
			Description:  req.Description,
		}
		if err := deps.ConfigStore.CreateTask(c.Request.Context(), task); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(task))
	})

	t.POST("/update", func(c *gin.Context) {
		var req struct {
			MigrationKey string                    `json:"migration_key"`
			Status       model.MigrationTaskStatus `json:"status"`
			Description  string                    `json:"description"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.MigrationKey) == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
			return
		}
		existing, err := deps.ConfigStore.GetTask(c.Request.Context(), req.MigrationKey)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		if req.Status != 0 {
			if !req.Status.IsValid() {
				c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "invalid status (must be 1-7)"))
				return
			}
			existing.Status = req.Status
		}
		existing.Description = req.Description
		if err := deps.ConfigStore.UpdateTask(c.Request.Context(), existing); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(existing))
	})

	t.POST("/update_status", func(c *gin.Context) {
		var req struct {
			MigrationKey string                    `json:"migration_key"`
			Status       model.MigrationTaskStatus `json:"status"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.MigrationKey) == "" || !req.Status.IsValid() {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "valid migration_key and status (1-7) are required"))
			return
		}
		existing, err := deps.ConfigStore.GetTask(c.Request.Context(), req.MigrationKey)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		existing.Status = req.Status
		if err := deps.ConfigStore.UpdateTask(c.Request.Context(), existing); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(existing))
	})

	t.POST("/query", func(c *gin.Context) {
		var req struct {
			MigrationKey string `json:"migration_key"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
			return
		}
		task, err := deps.ConfigStore.GetTask(c.Request.Context(), req.MigrationKey)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(task))
	})

	t.POST("/delete", func(c *gin.Context) {
		var req struct {
			MigrationKey string `json:"migration_key"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
			return
		}
		if err := deps.ConfigStore.DeleteTask(c.Request.Context(), req.MigrationKey); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(true))
	})

	t.GET("/list_all", func(c *gin.Context) {
		tasks, err := deps.ConfigStore.ListTasks(c.Request.Context())
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(tasks))
	})

	t.GET("/list", func(c *gin.Context) {
		tasks, err := deps.ConfigStore.ListTasks(c.Request.Context())
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		page, pageSize := parsePagination(c)
		keyword := strings.TrimSpace(c.Query("migration_key"))
		filtered := make([]*model.MigrationTask, 0, len(tasks))
		for _, item := range tasks {
			if keyword != "" && !strings.Contains(item.MigrationKey, keyword) {
				continue
			}
			filtered = append(filtered, item)
		}
		c.JSON(http.StatusOK, model.OK(paginateSlice(filtered, page, pageSize)))
	})
}

func registerGrayRuleRoutes(g *gin.RouterGroup, deps Deps) {
	gr := g.Group("/gray_rule")
	gr.POST("/create", func(c *gin.Context) {
		var req model.GrayRule
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleType == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_type are required"))
			return
		}
		if req.RuleID == "" {
			req.RuleID = utils.NewID("gr")
		}
		if err := deps.ConfigStore.CreateGrayRule(c.Request.Context(), &req); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(&req))
	})

	gr.POST("/update", func(c *gin.Context) {
		var req model.GrayRule
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
			return
		}
		if err := deps.ConfigStore.UpdateGrayRule(c.Request.Context(), &req); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(&req))
	})

	gr.POST("/update_enable", func(c *gin.Context) {
		var req struct {
			MigrationKey string `json:"migration_key"`
			RuleID       string `json:"rule_id"`
			Enable       bool   `json:"enable"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
			return
		}
		rules, err := deps.ConfigStore.ListGrayRules(c.Request.Context(), req.MigrationKey)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		for _, r := range rules {
			if r.RuleID == req.RuleID {
				r.Enable = req.Enable
				if err := deps.ConfigStore.UpdateGrayRule(c.Request.Context(), r); err != nil {
					writeStoreErr(c, err)
					return
				}
				c.JSON(http.StatusOK, model.OK(r))
				return
			}
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeNotFound, "gray rule not found"))
	})

	gr.POST("/delete", func(c *gin.Context) {
		var req struct {
			MigrationKey string `json:"migration_key"`
			RuleID       string `json:"rule_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
			return
		}
		if err := deps.ConfigStore.DeleteGrayRule(c.Request.Context(), req.MigrationKey, req.RuleID); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(true))
	})

	gr.GET("/list", func(c *gin.Context) {
		key := c.Query("migration_key")
		rules, err := deps.ConfigStore.ListGrayRules(c.Request.Context(), key)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(rules))
	})
}

func registerDiffRuleRoutes(g *gin.RouterGroup, deps Deps) {
	dr := g.Group("/diff_rule")
	dr.POST("/create", func(c *gin.Context) {
		var req model.DiffRule
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleType == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_type are required"))
			return
		}
		if req.RuleType == model.DiffRuleScript && deps.DiffEngine != nil {
			if err := deps.DiffEngine.ValidateCEL(req.RuleValue); err != nil {
				c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "invalid CEL expression: "+err.Error()))
				return
			}
		}
		if req.RuleID == "" {
			req.RuleID = utils.NewID("dr")
		}
		if err := deps.ConfigStore.CreateDiffRule(c.Request.Context(), &req); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(&req))
	})

	dr.POST("/update", func(c *gin.Context) {
		var req model.DiffRule
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
			return
		}
		if req.RuleType == model.DiffRuleScript && deps.DiffEngine != nil {
			if err := deps.DiffEngine.ValidateCEL(req.RuleValue); err != nil {
				c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "invalid CEL expression: "+err.Error()))
				return
			}
		}
		if err := deps.ConfigStore.UpdateDiffRule(c.Request.Context(), &req); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(&req))
	})

	dr.POST("/update_enable", func(c *gin.Context) {
		var req struct {
			MigrationKey string `json:"migration_key"`
			RuleID       string `json:"rule_id"`
			Enable       bool   `json:"enable"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
			return
		}
		rules, err := deps.ConfigStore.ListDiffRules(c.Request.Context(), req.MigrationKey)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		for _, r := range rules {
			if r.RuleID == req.RuleID {
				r.Enable = req.Enable
				if err := deps.ConfigStore.UpdateDiffRule(c.Request.Context(), r); err != nil {
					writeStoreErr(c, err)
					return
				}
				c.JSON(http.StatusOK, model.OK(r))
				return
			}
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeNotFound, "diff rule not found"))
	})

	dr.POST("/delete", func(c *gin.Context) {
		var req struct {
			MigrationKey string `json:"migration_key"`
			RuleID       string `json:"rule_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
			return
		}
		if err := deps.ConfigStore.DeleteDiffRule(c.Request.Context(), req.MigrationKey, req.RuleID); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(true))
	})

	dr.GET("/list", func(c *gin.Context) {
		key := c.Query("migration_key")
		rules, err := deps.ConfigStore.ListDiffRules(c.Request.Context(), key)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(rules))
	})
}

func registerDiffRecordRoutes(g *gin.RouterGroup, deps Deps) {
	rec := g.Group("/diff_record")
	rec.GET("/list", func(c *gin.Context) {
		page, pageSize := parsePagination(c)
		filter := recordstore.ListFilter{
			MigrationKey: c.Query("migration_key"),
			TraceID:      c.Query("trace_id"),
			Page:         page,
			PageSize:     pageSize,
		}
		if raw := c.Query("has_diff"); raw != "" {
			b := raw == "1" || strings.EqualFold(raw, "true")
			filter.HasDiff = &b
		}
		res, err := deps.RecordStore.List(c.Request.Context(), filter)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(model.PageData[*model.DiffRecord]{
			Total:    res.Total,
			Page:     page,
			PageSize: pageSize,
			Records:  res.Records,
		}))
	})

	rec.GET("/detail", func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "valid id is required"))
			return
		}
		record, err := deps.RecordStore.GetByID(c.Request.Context(), id)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(record))
	})

	rec.GET("/statistics", func(c *gin.Context) {
		key := c.Query("migration_key")
		var start, end time.Time
		if raw := c.Query("start_time"); raw != "" {
			if t, err := time.Parse(time.RFC3339, raw); err == nil {
				start = t
			}
		}
		if raw := c.Query("end_time"); raw != "" {
			if t, err := time.Parse(time.RFC3339, raw); err == nil {
				end = t
			}
		}
		stats, err := deps.RecordStore.Statistics(c.Request.Context(), key, start, end)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(stats))
	})
}

func registerAlertRuleRoutes(g *gin.RouterGroup, deps Deps) {
	ar := g.Group("/alert-rules")
	ar.POST("/create", func(c *gin.Context) {
		var req model.AlertRule
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.Name == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and name are required"))
			return
		}
		if req.RuleID == "" {
			req.RuleID = utils.NewID("ar")
		}
		if err := deps.ConfigStore.CreateAlertRule(c.Request.Context(), &req); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(&req))
	})

	ar.POST("/update", func(c *gin.Context) {
		var req model.AlertRule
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
			return
		}
		if err := deps.ConfigStore.UpdateAlertRule(c.Request.Context(), &req); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(&req))
	})

	ar.POST("/update-enable", func(c *gin.Context) {
		var req struct {
			MigrationKey string `json:"migration_key"`
			RuleID       string `json:"rule_id"`
			Enable       bool   `json:"enable"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
			return
		}
		rules, err := deps.ConfigStore.ListAlertRules(c.Request.Context(), req.MigrationKey)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		for _, r := range rules {
			if r.RuleID == req.RuleID {
				r.Enable = req.Enable
				if err := deps.ConfigStore.UpdateAlertRule(c.Request.Context(), r); err != nil {
					writeStoreErr(c, err)
					return
				}
				c.JSON(http.StatusOK, model.OK(r))
				return
			}
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeNotFound, "alert rule not found"))
	})

	ar.POST("/delete", func(c *gin.Context) {
		var req struct {
			MigrationKey string `json:"migration_key"`
			RuleID       string `json:"rule_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
			return
		}
		if err := deps.ConfigStore.DeleteAlertRule(c.Request.Context(), req.MigrationKey, req.RuleID); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(true))
	})

	ar.POST("/list", func(c *gin.Context) {
		var req struct {
			MigrationKey string `json:"migration_key"`
		}
		_ = c.ShouldBindJSON(&req)
		rules, err := deps.ConfigStore.ListAlertRules(c.Request.Context(), req.MigrationKey)
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(rules))
	})
}

func registerAlertTemplateRoutes(g *gin.RouterGroup, deps Deps) {
	at := g.Group("/alert-templates")
	at.POST("/create", func(c *gin.Context) {
		var req model.AlertTemplate
		if err := c.ShouldBindJSON(&req); err != nil || req.TemplateKey == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "template_key is required"))
			return
		}
		if err := deps.ConfigStore.CreateAlertTemplate(c.Request.Context(), &req); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(&req))
	})

	at.POST("/update", func(c *gin.Context) {
		var req model.AlertTemplate
		if err := c.ShouldBindJSON(&req); err != nil || req.TemplateKey == "" {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "template_key is required"))
			return
		}
		if err := deps.ConfigStore.UpdateAlertTemplate(c.Request.Context(), &req); err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(&req))
	})

	at.POST("/list", func(c *gin.Context) {
		tpls, err := deps.ConfigStore.ListAlertTemplates(c.Request.Context())
		if err != nil {
			writeStoreErr(c, err)
			return
		}
		c.JSON(http.StatusOK, model.OK(tpls))
	})
}

func writeStoreErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeNotFound, err.Error()))
	case errors.Is(err, model.ErrAlreadyExists):
		c.JSON(http.StatusOK, model.Fail(model.CodeConflict, err.Error()))
	case errors.Is(err, model.ErrInvalidParam):
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeInternalError, err.Error()))
	}
}

func parsePagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}

func paginateSlice[T any](items []T, page, pageSize int) model.PageData[T] {
	total := int64(len(items))
	start := (page - 1) * pageSize
	if start >= len(items) {
		return model.PageData[T]{Total: total, Page: page, PageSize: pageSize, Records: []T{}}
	}
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}
	return model.PageData[T]{Total: total, Page: page, PageSize: pageSize, Records: items[start:end]}
}
