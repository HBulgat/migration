package diff_test

import (
	"testing"

	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/model"
)

func TestEngine_BasicDiffAndLargeIntPrecision(t *testing.T) {
	eng, err := diff.NewEngine()
	if err != nil {
		t.Fatalf("NewEngine failed: %v", err)
	}

	t.Run("identical json has no diff", func(t *testing.T) {
		res, err := eng.Execute(`{"id":9007199254740993,"name":"alice"}`, `{"name":"alice","id":9007199254740993}`, nil)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if res.HasDiff || len(res.Items) != 0 {
			t.Fatalf("expected no diff, got %+v", res)
		}
	})

	t.Run("detects 64-bit snowflake id difference without float64 precision loss", func(t *testing.T) {
		res, err := eng.Execute(`{"id":9007199254740992}`, `{"id":9007199254740993}`, nil)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !res.HasDiff || len(res.Items) != 1 {
			t.Fatalf("expected 1 diff item, got %+v", res)
		}
		item := res.Items[0]
		if item.FieldPath != "id" || item.DiffType != model.DiffTypeModify {
			t.Fatalf("unexpected diff item: %+v", item)
		}
		if item.OldValue == nil || *item.OldValue != "9007199254740992" || item.NewValue == nil || *item.NewValue != "9007199254740993" {
			t.Fatalf("unexpected values: old=%v new=%v", item.OldValue, item.NewValue)
		}
	})

	t.Run("detects ADD REMOVE MODIFY on nested objects and arrays", func(t *testing.T) {
		oldJSON := `{"user":{"name":"alice","age":20},"items":[{"id":1,"price":10}]}`
		newJSON := `{"user":{"name":"bob","city":"shanghai"},"items":[{"id":1,"price":12}]}`
		res, err := eng.Execute(oldJSON, newJSON, nil)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !res.HasDiff || len(res.Items) != 4 {
			t.Fatalf("expected 4 diff items, got %d: %+v", len(res.Items), res.Items)
		}
		byPath := make(map[string]model.DiffItem, len(res.Items))
		for _, it := range res.Items {
			byPath[it.FieldPath] = it
		}
		if byPath["user.name"].DiffType != model.DiffTypeModify {
			t.Fatalf("expected MODIFY on user.name, got %+v", byPath["user.name"])
		}
		if byPath["user.age"].DiffType != model.DiffTypeRemove {
			t.Fatalf("expected REMOVE on user.age, got %+v", byPath["user.age"])
		}
		if byPath["user.city"].DiffType != model.DiffTypeAdd {
			t.Fatalf("expected ADD on user.city, got %+v", byPath["user.city"])
		}
		if byPath["items[0].price"].DiffType != model.DiffTypeModify {
			t.Fatalf("expected MODIFY on items[0].price, got %+v", byPath["items[0].price"])
		}
	})
}

func TestEngine_Rules(t *testing.T) {
	eng, err := diff.NewEngine()
	if err != nil {
		t.Fatalf("NewEngine failed: %v", err)
	}

	t.Run("SORT rule eliminates array order-only diff", func(t *testing.T) {
		oldJSON := `{"items":[{"id":2,"v":"b"},{"id":1,"v":"a"}]}`
		newJSON := `{"items":[{"id":1,"v":"a"},{"id":2,"v":"b"}]}`
		rules := []*model.DiffRule{
			{RuleType: model.DiffRuleSort, FieldPath: "$.items", RuleValue: "id", Enable: true},
		}
		res, err := eng.Execute(oldJSON, newJSON, rules)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if res.HasDiff {
			t.Fatalf("expected no diff after SORT, got %+v", res.Items)
		}
	})

	t.Run("IGNORE rule supports wildcard array and prefix", func(t *testing.T) {
		oldJSON := `{"meta":{"ts":100,"req":"a"},"items":[{"ts":1,"v":"x"},{"ts":2,"v":"y"}]}`
		newJSON := `{"meta":{"ts":200,"req":"b"},"items":[{"ts":9,"v":"x"},{"ts":8,"v":"y"}]}`
		rules := []*model.DiffRule{
			{RuleType: model.DiffRuleIgnore, FieldPath: "$.meta.*", Enable: true, Weight: 10},
			{RuleType: model.DiffRuleIgnore, FieldPath: "$.items[*].ts", Enable: true, Weight: 10},
		}
		res, err := eng.Execute(oldJSON, newJSON, rules)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if res.HasDiff {
			t.Fatalf("expected no diff after IGNORE, got %+v", res.Items)
		}
	})

	t.Run("TOLERANCE rule suppresses within-threshold MODIFY and reports above-threshold", func(t *testing.T) {
		oldJSON := `{"a":10.00,"b":10.00}`
		newJSON := `{"a":10.005,"b":10.05}`
		rules := []*model.DiffRule{
			{RuleType: model.DiffRuleTolerance, FieldPath: "*", RuleValue: "0.01", Enable: true},
		}
		res, err := eng.Execute(oldJSON, newJSON, rules)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !res.HasDiff || len(res.Items) != 1 || res.Items[0].FieldPath != "b" {
			t.Fatalf("expected only 'b' to be reported, got %+v", res.Items)
		}
	})

	t.Run("SCRIPT rule with google/cel-go filters diff and conservatively reports on error", func(t *testing.T) {
		oldJSON := `{"status":"OK","extra":"old"}`
		newJSON := `{"status":"OK","extra":"new","added":"x"}`
		rules := []*model.DiffRule{
			// Only report non-ADD diffs -> suppresses "added"
			{RuleType: model.DiffRuleScript, FieldPath: "*", RuleValue: "diffType != 'ADD'", Enable: true, Weight: 10},
		}
		res, err := eng.Execute(oldJSON, newJSON, rules)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !res.HasDiff || len(res.Items) != 1 || res.Items[0].FieldPath != "extra" {
			t.Fatalf("expected only 'extra' reported, got %+v", res.Items)
		}

		// Invalid CEL expression conservatively reports diff
		badRules := []*model.DiffRule{
			{RuleType: model.DiffRuleScript, FieldPath: "*", RuleValue: "invalid_syntax(((", Enable: true},
		}
		res2, err := eng.Execute(`{"a":1}`, `{"a":2}`, badRules)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !res2.HasDiff || len(res2.Items) != 1 {
			t.Fatalf("expected invalid CEL to conservatively report diff, got %+v", res2)
		}

		// ValidateCEL rejects invalid expression and accepts valid boolean expression
		if err := eng.ValidateCEL("invalid((("); err == nil {
			t.Fatalf("expected ValidateCEL to fail on invalid syntax")
		}
		if err := eng.ValidateCEL("diffType != 'ADD'"); err != nil {
			t.Fatalf("expected ValidateCEL to pass, got %v", err)
		}
	})
}
