package migration_test

import (
	"testing"

	migration "github.com/HBulgat/migration-sdk-go"
)

func TestDefaultGrayMatcher(t *testing.T) {
	m := migration.NewDefaultGrayMatcher()

	t.Run("blacklist vetoes positive whitelist match", func(t *testing.T) {
		rules := []migration.GrayRule{
			{RuleType: migration.GrayRuleWhitelist, RuleValue: `["u1","u2"]`, Enable: true},
			{RuleType: migration.GrayRuleBlacklist, RuleValue: `["u1"]`, Enable: true},
		}
		if m.Match(rules, map[string]any{"userId": "u1"}) {
			t.Fatalf("expected u1 to be vetoed by blacklist")
		}
		if !m.Match(rules, map[string]any{"userId": "u2"}) {
			t.Fatalf("expected u2 to match whitelist")
		}
	})

	t.Run("only blacklist allows non-blacklisted user", func(t *testing.T) {
		rules := []migration.GrayRule{
			{RuleType: migration.GrayRuleBlacklist, RuleValue: `["blocked"]`, Enable: true},
		}
		if !m.Match(rules, map[string]any{"uid": "ok-user"}) {
			t.Fatalf("expected ok-user to pass when only blacklist is configured")
		}
		if m.Match(rules, map[string]any{"uid": "blocked"}) {
			t.Fatalf("expected blocked user to be rejected")
		}
	})

	t.Run("percentage 0 never hits and 100 always hits; mid percentage is stable", func(t *testing.T) {
		if m.Match([]migration.GrayRule{{RuleType: migration.GrayRulePercentage, RuleValue: "0", Enable: true}}, map[string]any{"user_id": "u1"}) {
			t.Fatalf("0%% should never hit")
		}
		if !m.Match([]migration.GrayRule{{RuleType: migration.GrayRulePercentage, RuleValue: "100", Enable: true}}, map[string]any{"user_id": "u1"}) {
			t.Fatalf("100%% should always hit")
		}
		rules := []migration.GrayRule{{RuleType: migration.GrayRulePercentage, RuleValue: "50", Enable: true}}
		first := m.Match(rules, map[string]any{"id": "stable-user"})
		for i := 0; i < 10; i++ {
			if m.Match(rules, map[string]any{"id": "stable-user"}) != first {
				t.Fatalf("percentage hashing must be deterministic")
			}
		}
	})

	t.Run("jmespath expression matches params", func(t *testing.T) {
		rules := []migration.GrayRule{
			{RuleType: migration.GrayRuleExpression, RuleValue: `region == 'cn' && level >= ` + "`2`", Enable: true},
		}
		if !m.Match(rules, map[string]any{"region": "cn", "level": 3}) {
			t.Fatalf("expected jmespath expression to match")
		}
		if m.Match(rules, map[string]any{"region": "us", "level": 3}) {
			t.Fatalf("expected jmespath expression not to match")
		}
	})
}

func TestDefaultGrayMatcher_CrossLanguageFNV1aVectors(t *testing.T) {
	m := migration.NewDefaultGrayMatcher()

	// 与 Java SDK DefaultGrayMatcher.fnv1aBucket 逐比特对齐的黄金向量
	// "u_vip_1" -> bucket 28; "user-1001" -> bucket 15
	if !m.Match([]migration.GrayRule{{RuleType: migration.GrayRulePercentage, RuleValue: "29", Enable: true}}, map[string]any{"userId": "u_vip_1"}) {
		t.Fatalf("expected u_vip_1 (bucket 28) to hit 29%%")
	}
	if m.Match([]migration.GrayRule{{RuleType: migration.GrayRulePercentage, RuleValue: "28", Enable: true}}, map[string]any{"userId": "u_vip_1"}) {
		t.Fatalf("expected u_vip_1 (bucket 28) to miss 28%%")
	}
	if !m.Match([]migration.GrayRule{{RuleType: migration.GrayRulePercentage, RuleValue: "16", Enable: true}}, map[string]any{"userId": "user-1001"}) {
		t.Fatalf("expected user-1001 (bucket 15) to hit 16%%")
	}
	if m.Match([]migration.GrayRule{{RuleType: migration.GrayRulePercentage, RuleValue: "15", Enable: true}}, map[string]any{"userId": "user-1001"}) {
		t.Fatalf("expected user-1001 (bucket 15) to miss 15%%")
	}
}
