package configstore_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
)

func runSDKTokenContractTests(t *testing.T, newStore func(t *testing.T) configstore.Store) {
	t.Helper()
	ctx := context.Background()

	t.Run("sdk_token crud and hash lookup", func(t *testing.T) {
		s := newStore(t)
		exp := time.Now().Add(24 * time.Hour).Truncate(time.Second)

		tok := &model.SDKToken{
			TokenID:     "st-1",
			Name:        "order-service-prod",
			Description: "订单核心服务",
			TokenPrefix: "mg_sdk_abcd1234",
			TokenHash:   "hash-order-service-1",
			Enable:      true,
			ExpiresAt:   &exp,
		}
		if err := s.CreateSDKToken(ctx, tok); err != nil {
			t.Fatalf("CreateSDKToken failed: %v", err)
		}

		got, err := s.GetSDKTokenByHash(ctx, "hash-order-service-1")
		if err != nil {
			t.Fatalf("GetSDKTokenByHash failed: %v", err)
		}
		if got.TokenID != "st-1" || got.Name != "order-service-prod" || !got.Enable {
			t.Fatalf("unexpected token: %+v", got)
		}

		list, err := s.ListSDKTokens(ctx)
		if err != nil || len(list) != 1 {
			t.Fatalf("ListSDKTokens failed: list=%+v err=%v", list, err)
		}

		disabled, err := s.UpdateSDKTokenEnable(ctx, "st-1", false)
		if err != nil || disabled.Enable {
			t.Fatalf("UpdateSDKTokenEnable(false) failed: tok=%+v err=%v", disabled, err)
		}
		got2, err := s.GetSDKTokenByHash(ctx, "hash-order-service-1")
		if err != nil || got2.Enable {
			t.Fatalf("expected disabled token on re-read, got %+v err=%v", got2, err)
		}

		if err := s.DeleteSDKToken(ctx, "st-1"); err != nil {
			t.Fatalf("DeleteSDKToken failed: %v", err)
		}
		if _, err := s.GetSDKTokenByHash(ctx, "hash-order-service-1"); !errors.Is(err, model.ErrNotFound) {
			t.Fatalf("expected ErrNotFound after delete, got %v", err)
		}
	})
}

func TestSDKTokenStore_MemoryAndCached(t *testing.T) {
	runSDKTokenContractTests(t, func(t *testing.T) configstore.Store {
		return configstore.NewMemoryStore()
	})
	runSDKTokenContractTests(t, func(t *testing.T) configstore.Store {
		return configstore.NewCachedStore(configstore.NewMemoryStore(), 10*time.Second)
	})
}
