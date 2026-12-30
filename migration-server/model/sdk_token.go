package model

import "time"

// SDKToken 表示签发给线上业务服务（Go/Java SDK）专用的长期接入凭证，仅持久化哈希与脱敏前缀。
type SDKToken struct {
	TokenID     string     `json:"token_id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	TokenPrefix string     `json:"token_prefix"`
	TokenHash   string     `json:"-"`
	Enable      bool       `json:"enable"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreateTime  time.Time  `json:"create_time"`
	UpdateTime  time.Time  `json:"update_time"`
}

// SDKTokenCreateResult 封装新建 SDK 凭证的元信息与仅展示一次的明文令牌。
type SDKTokenCreateResult struct {
	Token      *SDKToken `json:"token"`
	PlainToken string    `json:"plain_token"`
}
