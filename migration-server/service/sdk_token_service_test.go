package service_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/service"
	"github.com/HBulgat/migration-server/store/configstore"
)

func TestSDKTokenService_CreateVerifyDisableExpireAndDelete(t *testing.T) {
	ctx := context.Background()
	store := configstore.NewCachedStore(configstore.NewMemoryStore(), 10*time.Second)
	svc := service.NewSDKTokenService(store)

	// 1. 生成凭证：返回一次性明文（mg_sdk_ 前缀），持久化仅存哈希与脱敏前缀
	res, err := svc.Create(ctx, "order-service-prod", "线上订单服务", nil)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if !strings.HasPrefix(res.PlainToken, "mg_sdk_") || len(res.PlainToken) < 40 {
		t.Fatalf("unexpected plain token format: %q", res.PlainToken)
	}
	if res.Token.TokenID == "" || !strings.HasPrefix(res.Token.TokenPrefix, "mg_sdk_") || res.Token.TokenHash == res.PlainToken {
		t.Fatalf("unexpected token metadata: %+v", res.Token)
	}

	// 2. 有效凭证校验通过，错误凭证校验失败
	if !svc.Verify(ctx, res.PlainToken) {
		t.Fatalf("expected freshly created SDK token to verify")
	}
	if svc.Verify(ctx, "mg_sdk_wrong_token") {
		t.Fatalf("expected invalid SDK token to be rejected")
	}

	// 3. 停用后立即失效（即使经过 CachedStore 缓存）
	if _, err := svc.UpdateEnable(ctx, res.Token.TokenID, false); err != nil {
		t.Fatalf("UpdateEnable(false) failed: %v", err)
	}
	if svc.Verify(ctx, res.PlainToken) {
		t.Fatalf("expected disabled SDK token to be rejected immediately")
	}

	// 4. 重新启用后恢复有效
	if _, err := svc.UpdateEnable(ctx, res.Token.TokenID, true); err != nil {
		t.Fatalf("UpdateEnable(true) failed: %v", err)
	}
	if !svc.Verify(ctx, res.PlainToken) {
		t.Fatalf("expected re-enabled SDK token to verify")
	}

	// 5. 已过期的凭证校验失败
	past := time.Now().Add(-time.Minute)
	expiredRes, err := svc.Create(ctx, "expired-svc", "", &past)
	if err != nil {
		t.Fatalf("Create expired token failed: %v", err)
	}
	if svc.Verify(ctx, expiredRes.PlainToken) {
		t.Fatalf("expected expired SDK token to be rejected")
	}

	// 6. 删除后立即失效
	if err := svc.Delete(ctx, res.Token.TokenID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if svc.Verify(ctx, res.PlainToken) {
		t.Fatalf("expected deleted SDK token to be rejected")
	}
}
