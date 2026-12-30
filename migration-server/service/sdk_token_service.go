package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/utils"
)

const sdkTokenPrefix = "mg_sdk_"

// SDKTokenStore 定义线上服务 SDK 凭证所需的最小存储接口。
type SDKTokenStore interface {
	CreateSDKToken(ctx context.Context, tok *model.SDKToken) error
	GetSDKTokenByHash(ctx context.Context, tokenHash string) (*model.SDKToken, error)
	ListSDKTokens(ctx context.Context) ([]*model.SDKToken, error)
	UpdateSDKTokenEnable(ctx context.Context, tokenID string, enable bool) (*model.SDKToken, error)
	DeleteSDKToken(ctx context.Context, tokenID string) error
}

// SDKTokenService 封装线上服务 SDK 凭证的签发、列表、启停、吊销与鉴权校验逻辑。
type SDKTokenService struct {
	store SDKTokenStore
}

// NewSDKTokenService 创建 SDK 凭证应用服务。
func NewSDKTokenService(store SDKTokenStore) *SDKTokenService {
	return &SDKTokenService{store: store}
}

// Create 生成一个新的线上服务 SDK 凭证，仅持久化哈希与脱敏前缀，并一次性返回明文令牌。
func (s *SDKTokenService) Create(ctx context.Context, name, description string, expiresAt *time.Time) (*model.SDKTokenCreateResult, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("%w: name is required", model.ErrInvalidParam)
	}
	rawBytes := make([]byte, 24)
	if _, err := rand.Read(rawBytes); err != nil {
		return nil, fmt.Errorf("generate sdk token: %w", err)
	}
	plain := sdkTokenPrefix + hex.EncodeToString(rawBytes)
	tok := &model.SDKToken{
		TokenID:     utils.NewID("st"),
		Name:        name,
		Description: strings.TrimSpace(description),
		TokenPrefix: plain[:15] + "...",
		TokenHash:   hashSDKToken(plain),
		Enable:      true,
		ExpiresAt:   expiresAt,
	}
	if err := s.store.CreateSDKToken(ctx, tok); err != nil {
		return nil, err
	}
	return &model.SDKTokenCreateResult{
		Token:      tok,
		PlainToken: plain,
	}, nil
}

// List 返回全部 SDK 凭证元信息列表（不包含明文或哈希）。
func (s *SDKTokenService) List(ctx context.Context) ([]*model.SDKToken, error) {
	return s.store.ListSDKTokens(ctx)
}

// UpdateEnable 启用或停用指定的 SDK 凭证。
func (s *SDKTokenService) UpdateEnable(ctx context.Context, tokenID string, enable bool) (*model.SDKToken, error) {
	tokenID = strings.TrimSpace(tokenID)
	if tokenID == "" {
		return nil, fmt.Errorf("%w: token_id is required", model.ErrInvalidParam)
	}
	return s.store.UpdateSDKTokenEnable(ctx, tokenID, enable)
}

// Delete 永久删除指定的 SDK 凭证。
func (s *SDKTokenService) Delete(ctx context.Context, tokenID string) error {
	tokenID = strings.TrimSpace(tokenID)
	if tokenID == "" {
		return fmt.Errorf("%w: token_id is required", model.ErrInvalidParam)
	}
	return s.store.DeleteSDKToken(ctx, tokenID)
}

// Verify 校验线上服务携带的 SDK 凭证是否有效（存在、已启用且未过期）。
func (s *SDKTokenService) Verify(ctx context.Context, rawToken string) bool {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" || s.store == nil {
		return false
	}
	tok, err := s.store.GetSDKTokenByHash(ctx, hashSDKToken(rawToken))
	if err != nil || tok == nil || !tok.Enable {
		return false
	}
	if tok.ExpiresAt != nil && time.Now().After(*tok.ExpiresAt) {
		return false
	}
	return true
}

func hashSDKToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
