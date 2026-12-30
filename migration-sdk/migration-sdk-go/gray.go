package migration

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
	"sync"

	jmespath "github.com/jmespath/go-jmespath"
)

const maxGrayCacheSize = 512

// GrayMatcher 定义灰度规则匹配器接口。
type GrayMatcher interface {
	Match(rules []GrayRule, params map[string]any) bool
}

type DefaultGrayMatcher struct {
	mu       sync.RWMutex
	exprs    map[string]*jmespath.JMESPath
	lists    map[string]map[string]struct{}
}

func NewDefaultGrayMatcher() *DefaultGrayMatcher {
	return &DefaultGrayMatcher{
		exprs: make(map[string]*jmespath.JMESPath),
		lists: make(map[string]map[string]struct{}),
	}
}

// Match 评估所有启用的灰度规则：黑名单优先否决，正向规则（白名单/百分比/表达式）任一命中即返回 true；
// 若仅配置了黑名单且未命中，则返回 true。
func (m *DefaultGrayMatcher) Match(rules []GrayRule, params map[string]any) bool {
	if len(rules) == 0 {
		return false
	}
	if params == nil {
		params = map[string]any{}
	}

	hasBlacklist := false
	hasPositive := false
	positiveMatched := false

	for _, rule := range rules {
		if !rule.Enable {
			continue
		}
		if rule.RuleType == GrayRuleBlacklist {
			hasBlacklist = true
			if m.matchCollection(rule.RuleValue, params) {
				return false
			}
			continue
		}

		hasPositive = true
		if !positiveMatched {
			switch rule.RuleType {
			case GrayRulePercentage:
				positiveMatched = matchPercentage(rule.RuleValue, params)
			case GrayRuleWhitelist:
				positiveMatched = m.matchCollection(rule.RuleValue, params)
			case GrayRuleExpression:
				positiveMatched = m.matchExpression(rule.RuleValue, params)
			}
		}
	}

	if hasPositive {
		return positiveMatched
	}
	return hasBlacklist
}

func matchPercentage(ruleValue string, params map[string]any) bool {
	pct, err := strconv.Atoi(strings.TrimSpace(ruleValue))
	if err != nil || pct <= 0 {
		return false
	}
	if pct >= 100 {
		return true
	}
	subject := extractSubject(params)
	h := fnv.New32a()
	_, _ = h.Write([]byte(subject))
	return int(h.Sum32()%100) < pct
}

func (m *DefaultGrayMatcher) matchCollection(ruleValue string, params map[string]any) bool {
	if strings.TrimSpace(ruleValue) == "" {
		return false
	}
	set, ok := m.getOrParseCollection(ruleValue)
	if !ok {
		return false
	}
	_, exists := set[extractSubject(params)]
	return exists
}

func (m *DefaultGrayMatcher) getOrParseCollection(raw string) (map[string]struct{}, bool) {
	m.mu.RLock()
	if cached, ok := m.lists[raw]; ok {
		m.mu.RUnlock()
		return cached, true
	}
	m.mu.RUnlock()

	var arr []any
	if err := json.Unmarshal([]byte(raw), &arr); err != nil {
		return nil, false
	}
	set := make(map[string]struct{}, len(arr))
	for _, item := range arr {
		if item != nil {
			set[fmt.Sprint(item)] = struct{}{}
		}
	}
	m.mu.Lock()
	if len(m.lists) >= maxGrayCacheSize {
		m.lists = make(map[string]map[string]struct{})
	}
	m.lists[raw] = set
	m.mu.Unlock()
	return set, true
}

func (m *DefaultGrayMatcher) matchExpression(expr string, params map[string]any) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return false
	}
	compiled, err := m.getOrCompileExpr(expr)
	if err != nil {
		return false
	}
	// 通过 JSON 往返归一化结构体/整型，确保与 JSON 输入在 JMESPath 中表现一致。
	raw, err := json.Marshal(params)
	if err != nil {
		return false
	}
	var normalized any
	if err := json.Unmarshal(raw, &normalized); err != nil {
		return false
	}
	res, err := compiled.Search(normalized)
	if err != nil || res == nil {
		return false
	}
	b, ok := res.(bool)
	return ok && b
}

func (m *DefaultGrayMatcher) getOrCompileExpr(expr string) (*jmespath.JMESPath, error) {
	m.mu.RLock()
	if cached, ok := m.exprs[expr]; ok {
		m.mu.RUnlock()
		return cached, nil
	}
	m.mu.RUnlock()

	compiled, err := jmespath.Compile(expr)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	if len(m.exprs) >= maxGrayCacheSize {
		m.exprs = make(map[string]*jmespath.JMESPath)
	}
	m.exprs[expr] = compiled
	m.mu.Unlock()
	return compiled, nil
}

func extractSubject(params map[string]any) string {
	for _, key := range []string{"userId", "user_id", "uid", "id"} {
		if v, ok := params[key]; ok && v != nil {
			return fmt.Sprint(v)
		}
	}
	return fmt.Sprint(params)
}
