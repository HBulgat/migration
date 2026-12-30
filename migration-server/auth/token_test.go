package auth_test

import (
	"errors"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/auth"
)

func TestJWTService_SignVerifyAndRevoke(t *testing.T) {
	bl := auth.NewTokenBlacklist()
	svc := auth.NewJWTService("0123456789abcdef0123456789abcdef", time.Hour, bl)

	raw, err := svc.Sign("admin")
	if err != nil || raw == "" {
		t.Fatalf("Sign failed: token=%q err=%v", raw, err)
	}

	claims, err := svc.Verify(raw)
	if err != nil {
		t.Fatalf("Verify valid token failed: %v", err)
	}
	if claims.Username != "admin" || claims.ExpiresAt.Before(time.Now()) {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	// 撤销后立即失效并返回 ErrTokenRevoked
	svc.Revoke(raw, claims.ExpiresAt)
	if _, err := svc.Verify(raw); !errors.Is(err, auth.ErrTokenRevoked) {
		t.Fatalf("expected ErrTokenRevoked, got %v", err)
	}

	// 篡改签名或不同密钥应返回 ErrTokenInvalid
	other := auth.NewJWTService("fedcba9876543210fedcba9876543210", time.Hour, nil)
	if _, err := other.Verify(raw); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Fatalf("expected ErrTokenInvalid for wrong secret, got %v", err)
	}
}

func TestVerifyInternalToken(t *testing.T) {
	if !auth.VerifyInternalToken("secret-123", "secret-123") {
		t.Fatalf("expected matching internal tokens to succeed")
	}
	if auth.VerifyInternalToken("", "") {
		t.Fatalf("expected empty expected token to fail")
	}
	if auth.VerifyInternalToken("wrong", "secret-123") {
		t.Fatalf("expected mismatched token to fail")
	}
}
