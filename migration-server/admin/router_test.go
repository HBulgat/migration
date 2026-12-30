package admin_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/admin"
	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
)

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func doChallengeLogin(t *testing.T, r *gin.Engine, username, password string) (string, string, model.Result[struct {
	Token string `json:"token"`
}]) {
	t.Helper()
	cw := httptest.NewRecorder()
	r.ServeHTTP(cw, httptest.NewRequest(http.MethodGet, "/api/v1/auth/challenge", nil))
	var chResp model.Result[struct {
		Nonce string `json:"nonce"`
	}]
	if err := json.Unmarshal(cw.Body.Bytes(), &chResp); err != nil || chResp.Code != model.CodeSuccess || chResp.Data.Nonce == "" {
		t.Fatalf("unexpected challenge response: status=%d body=%s", cw.Code, cw.Body.String())
	}
	nonce := chResp.Data.Nonce
	passHash := sha256Hex(username + ":" + password)
	proof := sha256Hex(passHash + ":" + nonce)

	body, _ := json.Marshal(map[string]string{
		"username":      username,
		"nonce":         nonce,
		"password_hash": proof,
	})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	loginReq.Header.Set("Content-Type", "application/json")
	lw := httptest.NewRecorder()
	r.ServeHTTP(lw, loginReq)

	var loginResp model.Result[struct {
		Token string `json:"token"`
	}]
	if err := json.Unmarshal(lw.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("unmarshal login response failed: %v", err)
	}
	return nonce, proof, loginResp
}

func setupAdminRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	cfgStore := configstore.NewCachedStore(configstore.NewMemoryStore(), 10*time.Second)
	recStore := recordstore.NewMemoryStore()
	eng, err := diff.NewEngine()
	if err != nil {
		t.Fatalf("NewEngine failed: %v", err)
	}

	r := gin.New()
	admin.RegisterRoutes(r, admin.Deps{
		ConfigStore:  cfgStore,
		RecordStore:  recStore,
		CELValidator: eng,
		Auth: admin.AuthConfig{
			Username:      "admin",
			Password:      "secret123",
			DisplayName:   "System Admin",
			JWTSecret:     "0123456789abcdef0123456789abcdef",
			JWTExpiration: time.Hour,
		},
	})
	return r
}

func TestAdminAPI_AuthTaskAndCELValidation(t *testing.T) {
	r := setupAdminRouter(t)

	// 1. Unauthenticated request returns HTTP 200 with code 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/migration_task/list_all", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", w.Code)
	}
	var unauth model.Result[any]
	_ = json.Unmarshal(w.Body.Bytes(), &unauth)
	if unauth.Code != model.CodeUnauthorized {
		t.Fatalf("expected code %d, got %d", model.CodeUnauthorized, unauth.Code)
	}

	// 2. Plaintext password login must be rejected
	plainReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"admin","password":"secret123"}`))
	plainReq.Header.Set("Content-Type", "application/json")
	pw := httptest.NewRecorder()
	r.ServeHTTP(pw, plainReq)
	var plainResp model.Result[any]
	_ = json.Unmarshal(pw.Body.Bytes(), &plainResp)
	if plainResp.Code == model.CodeSuccess {
		t.Fatalf("expected plaintext password login to be rejected")
	}

	// 2b. Challenge-response login returns JWT token
	nonce, proof, loginResp := doChallengeLogin(t, r, "admin", "secret123")
	if loginResp.Code != model.CodeSuccess || loginResp.Data.Token == "" {
		t.Fatalf("unexpected login response: %+v", loginResp)
	}
	bearer := "Bearer " + loginResp.Data.Token

	// 2c. Replaying the same nonce must fail
	replayBody, _ := json.Marshal(map[string]string{"username": "admin", "nonce": nonce, "password_hash": proof})
	replayReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(replayBody))
	replayReq.Header.Set("Content-Type", "application/json")
	rw := httptest.NewRecorder()
	r.ServeHTTP(rw, replayReq)
	var replayResp model.Result[any]
	_ = json.Unmarshal(rw.Body.Bytes(), &replayResp)
	if replayResp.Code == model.CodeSuccess {
		t.Fatalf("expected replayed nonce login to fail")
	}

	// 3. Create migration task and update status
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/migration_task/create", bytes.NewBufferString(`{"migration_key":"order-query","description":"orders"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("Authorization", bearer)
	cw := httptest.NewRecorder()
	r.ServeHTTP(cw, createReq)
	var createResp model.Result[any]
	_ = json.Unmarshal(cw.Body.Bytes(), &createResp)
	if createResp.Code != model.CodeSuccess {
		t.Fatalf("expected create success, got %+v", createResp)
	}

	statusReq := httptest.NewRequest(http.MethodPost, "/api/v1/migration_task/update_status", bytes.NewBufferString(`{"migration_key":"order-query","status":3}`))
	statusReq.Header.Set("Content-Type", "application/json")
	statusReq.Header.Set("Authorization", bearer)
	sw := httptest.NewRecorder()
	r.ServeHTTP(sw, statusReq)
	var statusResp model.Result[any]
	_ = json.Unmarshal(sw.Body.Bytes(), &statusResp)
	if statusResp.Code != model.CodeSuccess {
		t.Fatalf("expected update_status success, got %+v", statusResp)
	}

	// 4. Creating a SCRIPT diff rule with invalid CEL expression is rejected
	badRuleReq := httptest.NewRequest(http.MethodPost, "/api/v1/diff_rule/create", bytes.NewBufferString(`{
		"migration_key":"order-query",
		"rule_type":"SCRIPT",
		"field_path":"*",
		"rule_value":"not valid(((",
		"enable":true,
		"weight":10
	}`))
	badRuleReq.Header.Set("Content-Type", "application/json")
	badRuleReq.Header.Set("Authorization", bearer)
	bw := httptest.NewRecorder()
	r.ServeHTTP(bw, badRuleReq)
	var badRuleResp model.Result[any]
	_ = json.Unmarshal(bw.Body.Bytes(), &badRuleResp)
	if badRuleResp.Code == model.CodeSuccess {
		t.Fatalf("expected invalid CEL rule to be rejected, got %+v", badRuleResp)
	}
}

func TestAdminAPI_LogoutRevokesJWT(t *testing.T) {
	r := setupAdminRouter(t)
	_, _, loginResp := doChallengeLogin(t, r, "admin", "secret123")
	if loginResp.Code != model.CodeSuccess || loginResp.Data.Token == "" {
		t.Fatalf("login failed: %+v", loginResp)
	}
	bearer := "Bearer " + loginResp.Data.Token

	// Logout revokes token
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutReq.Header.Set("Authorization", bearer)
	lw := httptest.NewRecorder()
	r.ServeHTTP(lw, logoutReq)

	// Subsequent call with revoked JWT must be rejected
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/query_current_user", nil)
	req.Header.Set("Authorization", bearer)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var resp model.Result[any]
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Code != model.CodeUnauthorized {
		t.Fatalf("expected revoked token to fail with %d, got %+v", model.CodeUnauthorized, resp)
	}
}
