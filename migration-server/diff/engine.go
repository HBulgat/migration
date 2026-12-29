package diff

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/google/cel-go/cel"
	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/shopspring/decimal"
)

const (
	maxRuleCacheSize = 512
	maxCELLength     = 1024
	celCostLimit     = 10000
)

var tokenPattern = regexp.MustCompile(`^([\w$-]+)(?:\[(\*|\d+)\])?$`)

type Result struct {
	HasDiff    bool             `json:"has_diff"`
	Items      []model.DiffItem `json:"diff_items"`
	CostTimeMs int64            `json:"cost_time_ms"`
}

// Engine executes structured JSON diffs with SORT preprocessing and IGNORE/TOLERANCE/SCRIPT(CEL) rules.
type Engine struct {
	celEnv       *cel.Env
	celCache     *lru.Cache[string, cel.Program]
	patternCache *lru.Cache[string, *regexp.Regexp]
}

func NewEngine() (*Engine, error) {
	env, err := cel.NewEnv(
		cel.Variable("oldValue", cel.StringType),
		cel.Variable("newValue", cel.StringType),
		cel.Variable("fieldPath", cel.StringType),
		cel.Variable("diffType", cel.StringType),
	)
	if err != nil {
		return nil, fmt.Errorf("init cel env: %w", err)
	}
	celCache, err := lru.New[string, cel.Program](maxRuleCacheSize)
	if err != nil {
		return nil, err
	}
	patternCache, err := lru.New[string, *regexp.Regexp](maxRuleCacheSize)
	if err != nil {
		return nil, err
	}
	return &Engine{
		celEnv:       env,
		celCache:     celCache,
		patternCache: patternCache,
	}, nil
}

// ValidateCEL checks that a SCRIPT rule expression compiles and returns a boolean.
func (e *Engine) ValidateCEL(expr string) error {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return errors.New("cel expression is empty")
	}
	if len(expr) > maxCELLength {
		return fmt.Errorf("cel expression exceeds max length %d", maxCELLength)
	}
	ast, iss := e.celEnv.Compile(expr)
	if iss != nil && iss.Err() != nil {
		return iss.Err()
	}
	if ast.OutputType() != cel.BoolType {
		return fmt.Errorf("cel expression must return bool, got %s", ast.OutputType())
	}
	return nil
}

// Execute compares oldJSON and newJSON after applying SORT rules and filtering with IGNORE/TOLERANCE/SCRIPT rules.
func (e *Engine) Execute(oldJSON, newJSON string, rules []*model.DiffRule) (*Result, error) {
	start := time.Now()

	sortedRules := make([]*model.DiffRule, 0, len(rules))
	for _, r := range rules {
		if r != nil && r.Enable {
			sortedRules = append(sortedRules, r)
		}
	}
	sort.SliceStable(sortedRules, func(i, j int) bool {
		return sortedRules[i].Weight > sortedRules[j].Weight
	})

	oldVal, err := parseJSON(oldJSON)
	if err != nil {
		return nil, fmt.Errorf("invalid old_json: %w", err)
	}
	newVal, err := parseJSON(newJSON)
	if err != nil {
		return nil, fmt.Errorf("invalid new_json: %w", err)
	}

	applySortRules(oldVal, sortedRules)
	applySortRules(newVal, sortedRules)

	var rawItems []model.DiffItem
	diffValues("", oldVal, newVal, &rawItems)

	filtered := e.applyFilterRules(rawItems, sortedRules)
	if filtered == nil {
		filtered = []model.DiffItem{}
	}

	return &Result{
		HasDiff:    len(filtered) > 0,
		Items:      filtered,
		CostTimeMs: time.Since(start).Milliseconds(),
	}, nil
}

func parseJSON(payload string) (any, error) {
	trimmed := strings.TrimSpace(payload)
	if trimmed == "" {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewBufferString(trimmed))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return nil, errors.New("unexpected trailing json content")
	}
	return v, nil
}

func diffValues(path string, oldVal, newVal any, out *[]model.DiffItem) {
	if oldVal == nil && newVal == nil {
		return
	}
	if oldVal == nil {
		nv := formatValue(newVal)
		*out = append(*out, model.DiffItem{
			FieldPath: nonEmptyPath(path),
			NewValue:  &nv,
			DiffType:  model.DiffTypeAdd,
		})
		return
	}
	if newVal == nil {
		ov := formatValue(oldVal)
		*out = append(*out, model.DiffItem{
			FieldPath: nonEmptyPath(path),
			OldValue:  &ov,
			DiffType:  model.DiffTypeRemove,
		})
		return
	}

	switch o := oldVal.(type) {
	case map[string]any:
		n, ok := newVal.(map[string]any)
		if !ok {
			appendModify(path, oldVal, newVal, out)
			return
		}
		keys := mergedSortedKeys(o, n)
		for _, k := range keys {
			childPath := k
			if path != "" {
				childPath = path + "." + k
			}
			ov, hasOld := o[k]
			nv, hasNew := n[k]
			switch {
			case !hasOld:
				s := formatValue(nv)
				*out = append(*out, model.DiffItem{
					FieldPath: childPath,
					NewValue:  &s,
					DiffType:  model.DiffTypeAdd,
				})
			case !hasNew:
				s := formatValue(ov)
				*out = append(*out, model.DiffItem{
					FieldPath: childPath,
					OldValue:  &s,
					DiffType:  model.DiffTypeRemove,
				})
			default:
				diffValues(childPath, ov, nv, out)
			}
		}
	case []any:
		n, ok := newVal.([]any)
		if !ok {
			appendModify(path, oldVal, newVal, out)
			return
		}
		maxLen := len(o)
		if len(n) > maxLen {
			maxLen = len(n)
		}
		for i := 0; i < maxLen; i++ {
			elemPath := fmt.Sprintf("%s[%d]", path, i)
			switch {
			case i >= len(o):
				s := formatValue(n[i])
				*out = append(*out, model.DiffItem{
					FieldPath: elemPath,
					NewValue:  &s,
					DiffType:  model.DiffTypeAdd,
				})
			case i >= len(n):
				s := formatValue(o[i])
				*out = append(*out, model.DiffItem{
					FieldPath: elemPath,
					OldValue:  &s,
					DiffType:  model.DiffTypeRemove,
				})
			default:
				diffValues(elemPath, o[i], n[i], out)
			}
		}
	default:
		if !scalarsEqual(oldVal, newVal) {
			appendModify(path, oldVal, newVal, out)
		}
	}
}

func appendModify(path string, oldVal, newVal any, out *[]model.DiffItem) {
	ov := formatValue(oldVal)
	nv := formatValue(newVal)
	*out = append(*out, model.DiffItem{
		FieldPath: nonEmptyPath(path),
		OldValue:  &ov,
		NewValue:  &nv,
		DiffType:  model.DiffTypeModify,
	})
}

func scalarsEqual(a, b any) bool {
	if an, okA := a.(json.Number); okA {
		if bn, okB := b.(json.Number); okB {
			if an.String() == bn.String() {
				return true
			}
			da, errA := decimal.NewFromString(an.String())
			db, errB := decimal.NewFromString(bn.String())
			if errA == nil && errB == nil {
				return da.Equal(db)
			}
			return false
		}
		return false
	}
	return a == b
}

func formatValue(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case json.Number:
		return x.String()
	case bool:
		return strconv.FormatBool(x)
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return fmt.Sprint(x)
		}
		return string(b)
	}
}

func nonEmptyPath(p string) string {
	if p == "" {
		return "$"
	}
	return p
}

func mergedSortedKeys(a, b map[string]any) []string {
	set := make(map[string]struct{}, len(a)+len(b))
	for k := range a {
		set[k] = struct{}{}
	}
	for k := range b {
		set[k] = struct{}{}
	}
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// --- SORT preprocessing ---

func applySortRules(root any, rules []*model.DiffRule) {
	for _, r := range rules {
		if r.RuleType != model.DiffRuleSort {
			continue
		}
		arrPath := normalizeRulePath(r.FieldPath)
		if arrPath == "" {
			sortSlice(root, r.RuleValue)
			continue
		}
		tokens := strings.Split(arrPath, ".")
		traverseAndSort(root, tokens, 0, r.RuleValue)
	}
}

func traverseAndSort(curr any, tokens []string, idx int, sortField string) {
	if curr == nil {
		return
	}
	if idx >= len(tokens) {
		sortSlice(curr, sortField)
		return
	}
	m := tokenPattern.FindStringSubmatch(tokens[idx])
	if len(m) == 0 {
		return
	}
	field, arrFlag := m[1], m[2]
	obj, ok := curr.(map[string]any)
	if !ok {
		return
	}
	child, exists := obj[field]
	if !exists || child == nil {
		return
	}
	if arrFlag == "" {
		traverseAndSort(child, tokens, idx+1, sortField)
		return
	}
	arr, ok := child.([]any)
	if !ok {
		return
	}
	if arrFlag == "*" {
		for _, elem := range arr {
			traverseAndSort(elem, tokens, idx+1, sortField)
		}
		return
	}
	pos, err := strconv.Atoi(arrFlag)
	if err == nil && pos >= 0 && pos < len(arr) {
		traverseAndSort(arr[pos], tokens, idx+1, sortField)
	}
}

type sortEntry struct {
	elem any
	num  *decimal.Decimal
	str  *string
}

func sortSlice(target any, sortField string) {
	arr, ok := target.([]any)
	if !ok || len(arr) <= 1 {
		return
	}
	dotPath := normalizeRulePath(sortField)
	entries := make([]sortEntry, len(arr))
	for i, elem := range arr {
		entries[i] = extractSortEntry(elem, dotPath)
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return compareSortEntries(entries[i], entries[j]) < 0
	})
	for i, e := range entries {
		arr[i] = e.elem
	}
}

func extractSortEntry(elem any, dotPath string) sortEntry {
	entry := sortEntry{elem: elem}
	if dotPath == "" {
		return entry
	}
	curr := elem
	for _, part := range strings.Split(dotPath, ".") {
		obj, ok := curr.(map[string]any)
		if !ok {
			return entry
		}
		curr = obj[part]
		if curr == nil {
			return entry
		}
	}
	switch v := curr.(type) {
	case json.Number:
		if d, err := decimal.NewFromString(v.String()); err == nil {
			entry.num = &d
			return entry
		}
		s := v.String()
		entry.str = &s
	case string:
		entry.str = &v
	default:
		s := formatValue(v)
		entry.str = &s
	}
	return entry
}

func compareSortEntries(a, b sortEntry) int {
	aNil := a.num == nil && a.str == nil
	bNil := b.num == nil && b.str == nil
	if aNil && bNil {
		return 0
	}
	if aNil {
		return 1
	}
	if bNil {
		return -1
	}
	if a.num != nil && b.num != nil {
		return a.num.Cmp(*b.num)
	}
	as := ""
	if a.num != nil {
		as = a.num.String()
	} else {
		as = *a.str
	}
	bs := ""
	if b.num != nil {
		bs = b.num.String()
	} else {
		bs = *b.str
	}
	return strings.Compare(as, bs)
}

// --- Rule filtering ---

func (e *Engine) applyFilterRules(items []model.DiffItem, rules []*model.DiffRule) []model.DiffItem {
	result := make([]model.DiffItem, 0, len(items))
	for _, item := range items {
		shouldReport := true
		for _, rule := range rules {
			if rule.RuleType == model.DiffRuleSort {
				continue
			}
			if !e.matchesPath(item.FieldPath, rule.FieldPath) {
				continue
			}
			if !e.shouldReport(item, rule) {
				shouldReport = false
				break
			}
		}
		if shouldReport {
			result = append(result, item)
		}
	}
	return result
}

func (e *Engine) shouldReport(item model.DiffItem, rule *model.DiffRule) bool {
	switch rule.RuleType {
	case model.DiffRuleIgnore:
		return false
	case model.DiffRuleTolerance:
		if item.DiffType != model.DiffTypeModify || item.OldValue == nil || item.NewValue == nil {
			return true
		}
		tol, err := decimal.NewFromString(strings.TrimSpace(rule.RuleValue))
		if err != nil || tol.IsNegative() {
			return true
		}
		ov, err1 := decimal.NewFromString(*item.OldValue)
		nv, err2 := decimal.NewFromString(*item.NewValue)
		if err1 != nil || err2 != nil {
			return true
		}
		return nv.Sub(ov).Abs().GreaterThan(tol)
	case model.DiffRuleScript:
		return e.evalCEL(item, rule.RuleValue)
	default:
		return true
	}
}

func (e *Engine) evalCEL(item model.DiffItem, expr string) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" || len(expr) > maxCELLength {
		return true
	}
	prg, err := e.getOrCompileCEL(expr)
	if err != nil {
		return true
	}
	oldVal := ""
	if item.OldValue != nil {
		oldVal = *item.OldValue
	}
	newVal := ""
	if item.NewValue != nil {
		newVal = *item.NewValue
	}
	out, _, err := prg.Eval(map[string]any{
		"oldValue":  oldVal,
		"newValue":  newVal,
		"fieldPath": item.FieldPath,
		"diffType":  string(item.DiffType),
	})
	if err != nil {
		return true
	}
	b, ok := out.Value().(bool)
	if !ok {
		return true
	}
	return b
}

func (e *Engine) getOrCompileCEL(expr string) (cel.Program, error) {
	if cached, ok := e.celCache.Get(expr); ok {
		return cached, nil
	}
	ast, iss := e.celEnv.Compile(expr)
	if iss != nil && iss.Err() != nil {
		return nil, iss.Err()
	}
	prg, err := e.celEnv.Program(ast, cel.CostLimit(celCostLimit))
	if err != nil {
		return nil, err
	}
	e.celCache.Add(expr, prg)
	return prg, nil
}

func (e *Engine) matchesPath(fieldPath, rawRulePath string) bool {
	rulePath := normalizeRulePath(rawRulePath)
	if rulePath == "*" || rulePath == fieldPath {
		return true
	}
	if strings.HasSuffix(rulePath, ".*") {
		prefix := strings.TrimSuffix(rulePath, ".*")
		if strings.Contains(prefix, "[*]") {
			re := e.getOrCompilePattern("^" + toArrayWildcardRegex(prefix) + `(?:$|\..+|\[\d+\].+)$`)
			return re != nil && re.MatchString(fieldPath)
		}
		return fieldPath == prefix || strings.HasPrefix(fieldPath, prefix+".") || strings.HasPrefix(fieldPath, prefix+"[")
	}
	if strings.Contains(rulePath, "[*]") {
		re := e.getOrCompilePattern("^" + toArrayWildcardRegex(rulePath) + "$")
		return re != nil && re.MatchString(fieldPath)
	}
	return false
}

func (e *Engine) getOrCompilePattern(expr string) *regexp.Regexp {
	if cached, ok := e.patternCache.Get(expr); ok {
		return cached
	}
	compiled, err := regexp.Compile(expr)
	if err != nil {
		return nil
	}
	e.patternCache.Add(expr, compiled)
	return compiled
}

func toArrayWildcardRegex(normalized string) string {
	parts := strings.Split(normalized, "[*]")
	var sb strings.Builder
	for i, part := range parts {
		if part != "" {
			sb.WriteString(regexp.QuoteMeta(part))
		}
		if i < len(parts)-1 {
			sb.WriteString(`\[\d+\]`)
		}
	}
	return sb.String()
}

func normalizeRulePath(raw string) string {
	p := strings.TrimSpace(raw)
	if strings.HasPrefix(p, "$.") {
		return p[2:]
	}
	if strings.HasPrefix(p, "$") {
		return p[1:]
	}
	return p
}
