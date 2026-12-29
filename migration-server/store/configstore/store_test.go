package configstore_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
)

func runTaskContractTests(t *testing.T, newStore func(t *testing.T) configstore.Store) {
	t.Helper()
	ctx := context.Background()

	t.Run("create get update list delete task", func(t *testing.T) {
		s := newStore(t)

		// Get missing returns ErrNotFound
		_, err := s.GetTask(ctx, "order-query")
		if !errors.Is(err, model.ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}

		// Create succeeds
		task := &model.MigrationTask{
			MigrationKey: "order-query",
			Status:       model.StatusOld,
			Description:  "order query migration",
		}
		if err := s.CreateTask(ctx, task); err != nil {
			t.Fatalf("CreateTask failed: %v", err)
		}

		// Duplicate create returns ErrAlreadyExists
		if err := s.CreateTask(ctx, task); !errors.Is(err, model.ErrAlreadyExists) {
			t.Fatalf("expected ErrAlreadyExists on duplicate create, got %v", err)
		}

		// Get returns created task
		got, err := s.GetTask(ctx, "order-query")
		if err != nil {
			t.Fatalf("GetTask failed: %v", err)
		}
		if got.MigrationKey != "order-query" || got.Status != model.StatusOld || got.Description != "order query migration" {
			t.Fatalf("unexpected task: %+v", got)
		}
		if got.CreateTime.IsZero() || got.UpdateTime.IsZero() {
			t.Fatalf("expected timestamps to be populated, got %+v", got)
		}

		// Update changes status and description
		got.Status = model.StatusValidationGray
		got.Description = "updated desc"
		if err := s.UpdateTask(ctx, got); err != nil {
			t.Fatalf("UpdateTask failed: %v", err)
		}

		updated, err := s.GetTask(ctx, "order-query")
		if err != nil {
			t.Fatalf("GetTask after update failed: %v", err)
		}
		if updated.Status != model.StatusValidationGray || updated.Description != "updated desc" {
			t.Fatalf("unexpected updated task: %+v", updated)
		}

		// List returns the task
		list, err := s.ListTasks(ctx)
		if err != nil {
			t.Fatalf("ListTasks failed: %v", err)
		}
		if len(list) != 1 || list[0].MigrationKey != "order-query" {
			t.Fatalf("unexpected task list: %+v", list)
		}

		// Delete removes the task
		if err := s.DeleteTask(ctx, "order-query"); err != nil {
			t.Fatalf("DeleteTask failed: %v", err)
		}
		if _, err := s.GetTask(ctx, "order-query"); !errors.Is(err, model.ErrNotFound) {
			t.Fatalf("expected ErrNotFound after delete, got %v", err)
		}
	})
}

func runRulesAndAlertContractTests(t *testing.T, newStore func(t *testing.T) configstore.Store) {
	t.Helper()
	ctx := context.Background()

	t.Run("gray rule crud", func(t *testing.T) {
		s := newStore(t)

		rule := &model.GrayRule{
			RuleID:       "gr-1",
			MigrationKey: "order-query",
			RuleType:     model.GrayRulePercentage,
			RuleValue:    "20",
			Enable:       true,
		}
		if err := s.CreateGrayRule(ctx, rule); err != nil {
			t.Fatalf("CreateGrayRule failed: %v", err)
		}

		list, err := s.ListGrayRules(ctx, "order-query")
		if err != nil {
			t.Fatalf("ListGrayRules failed: %v", err)
		}
		if len(list) != 1 || list[0].RuleID != "gr-1" || !list[0].Enable {
			t.Fatalf("unexpected gray rules: %+v", list)
		}

		list[0].Enable = false
		list[0].RuleValue = "50"
		if err := s.UpdateGrayRule(ctx, list[0]); err != nil {
			t.Fatalf("UpdateGrayRule failed: %v", err)
		}

		afterUpdate, err := s.ListGrayRules(ctx, "order-query")
		if err != nil || len(afterUpdate) != 1 || afterUpdate[0].Enable || afterUpdate[0].RuleValue != "50" {
			t.Fatalf("unexpected updated gray rules: %+v, err=%v", afterUpdate, err)
		}

		if err := s.DeleteGrayRule(ctx, "order-query", "gr-1"); err != nil {
			t.Fatalf("DeleteGrayRule failed: %v", err)
		}
		afterDel, err := s.ListGrayRules(ctx, "order-query")
		if err != nil || len(afterDel) != 0 {
			t.Fatalf("expected empty gray rules after delete, got %+v, err=%v", afterDel, err)
		}
	})

	t.Run("diff rule crud", func(t *testing.T) {
		s := newStore(t)

		rule := &model.DiffRule{
			RuleID:       "dr-1",
			MigrationKey: "order-query",
			RuleType:     model.DiffRuleIgnore,
			FieldPath:    "$.trace_id",
			RuleValue:    "",
			Enable:       true,
			Weight:       100,
		}
		if err := s.CreateDiffRule(ctx, rule); err != nil {
			t.Fatalf("CreateDiffRule failed: %v", err)
		}

		list, err := s.ListDiffRules(ctx, "order-query")
		if err != nil || len(list) != 1 || list[0].Weight != 100 {
			t.Fatalf("unexpected diff rules: %+v, err=%v", list, err)
		}

		list[0].Weight = 200
		list[0].Enable = false
		if err := s.UpdateDiffRule(ctx, list[0]); err != nil {
			t.Fatalf("UpdateDiffRule failed: %v", err)
		}
		afterUpdate, err := s.ListDiffRules(ctx, "order-query")
		if err != nil || len(afterUpdate) != 1 || afterUpdate[0].Weight != 200 || afterUpdate[0].Enable {
			t.Fatalf("unexpected updated diff rules: %+v, err=%v", afterUpdate, err)
		}

		if err := s.DeleteDiffRule(ctx, "order-query", "dr-1"); err != nil {
			t.Fatalf("DeleteDiffRule failed: %v", err)
		}
		afterDel, err := s.ListDiffRules(ctx, "order-query")
		if err != nil || len(afterDel) != 0 {
			t.Fatalf("expected empty diff rules after delete, got %+v, err=%v", afterDel, err)
		}
	})

	t.Run("alert rule and template crud", func(t *testing.T) {
		s := newStore(t)

		tpl := &model.AlertTemplate{
			TemplateKey: "feishu-default",
			Name:        "Feishu Default",
			Channel:     model.AlertChannelFeishu,
			Template:    `{"msg_type":"text","text":"alert ${migrationKey}"}`,
		}
		if err := s.CreateAlertTemplate(ctx, tpl); err != nil {
			t.Fatalf("CreateAlertTemplate failed: %v", err)
		}
		gotTpl, err := s.GetAlertTemplate(ctx, "feishu-default")
		if err != nil || gotTpl.Name != "Feishu Default" {
			t.Fatalf("unexpected template: %+v, err=%v", gotTpl, err)
		}
		gotTpl.Name = "Feishu Updated"
		if err := s.UpdateAlertTemplate(ctx, gotTpl); err != nil {
			t.Fatalf("UpdateAlertTemplate failed: %v", err)
		}
		tpls, err := s.ListAlertTemplates(ctx)
		if err != nil || len(tpls) != 1 || tpls[0].Name != "Feishu Updated" {
			t.Fatalf("unexpected template list: %+v, err=%v", tpls, err)
		}

		ar := &model.AlertRule{
			RuleID:       "ar-1",
			MigrationKey: "order-query",
			Name:         "diff alert",
			Enable:       true,
			Channel:      model.AlertChannelFeishu,
			TemplateKey:  "feishu-default",
			Receivers:    []string{"https://open.feishu.cn/hook/1"},
		}
		if err := s.CreateAlertRule(ctx, ar); err != nil {
			t.Fatalf("CreateAlertRule failed: %v", err)
		}
		ars, err := s.ListAlertRules(ctx, "order-query")
		if err != nil || len(ars) != 1 || len(ars[0].Receivers) != 1 {
			t.Fatalf("unexpected alert rules: %+v, err=%v", ars, err)
		}
		ars[0].Enable = false
		if err := s.UpdateAlertRule(ctx, ars[0]); err != nil {
			t.Fatalf("UpdateAlertRule failed: %v", err)
		}
		if err := s.DeleteAlertRule(ctx, "order-query", "ar-1"); err != nil {
			t.Fatalf("DeleteAlertRule failed: %v", err)
		}
		arsAfterDel, err := s.ListAlertRules(ctx, "order-query")
		if err != nil || len(arsAfterDel) != 0 {
			t.Fatalf("expected empty alert rules after delete, got %+v, err=%v", arsAfterDel, err)
		}
	})
}

func TestMemoryStore_Contract(t *testing.T) {
	runTaskContractTests(t, func(t *testing.T) configstore.Store {
		return configstore.NewMemoryStore()
	})
	runRulesAndAlertContractTests(t, func(t *testing.T) configstore.Store {
		return configstore.NewMemoryStore()
	})
}

type countingStore struct {
	configstore.Store
	getTaskCalls       atomic.Int32
	listGrayRuleCalls  atomic.Int32
	listDiffRuleCalls  atomic.Int32
}

func (c *countingStore) GetTask(ctx context.Context, key string) (*model.MigrationTask, error) {
	c.getTaskCalls.Add(1)
	return c.Store.GetTask(ctx, key)
}

func (c *countingStore) ListGrayRules(ctx context.Context, key string) ([]*model.GrayRule, error) {
	c.listGrayRuleCalls.Add(1)
	return c.Store.ListGrayRules(ctx, key)
}

func (c *countingStore) ListDiffRules(ctx context.Context, key string) ([]*model.DiffRule, error) {
	c.listDiffRuleCalls.Add(1)
	return c.Store.ListDiffRules(ctx, key)
}

func TestCachedStore_ContractAndInvalidation(t *testing.T) {
	runTaskContractTests(t, func(t *testing.T) configstore.Store {
		return configstore.NewCachedStore(configstore.NewMemoryStore(), 10*time.Second)
	})
	runRulesAndAlertContractTests(t, func(t *testing.T) configstore.Store {
		return configstore.NewCachedStore(configstore.NewMemoryStore(), 10*time.Second)
	})

	t.Run("caches reads and invalidates on write", func(t *testing.T) {
		ctx := context.Background()
		spy := &countingStore{Store: configstore.NewMemoryStore()}
		cached := configstore.NewCachedStore(spy, 10*time.Second)

		if err := cached.CreateTask(ctx, &model.MigrationTask{
			MigrationKey: "k1",
			Status:       model.StatusOld,
		}); err != nil {
			t.Fatalf("CreateTask failed: %v", err)
		}

		// Two reads should hit underlying store only once
		if _, err := cached.GetTask(ctx, "k1"); err != nil {
			t.Fatalf("GetTask 1 failed: %v", err)
		}
		if _, err := cached.GetTask(ctx, "k1"); err != nil {
			t.Fatalf("GetTask 2 failed: %v", err)
		}
		if got := spy.getTaskCalls.Load(); got != 1 {
			t.Fatalf("expected 1 underlying GetTask call, got %d", got)
		}

		// Update invalidates cache so next read observes new status
		if err := cached.UpdateTask(ctx, &model.MigrationTask{
			MigrationKey: "k1",
			Status:       model.StatusGoLiveAll,
		}); err != nil {
			t.Fatalf("UpdateTask failed: %v", err)
		}
		task, err := cached.GetTask(ctx, "k1")
		if err != nil {
			t.Fatalf("GetTask after update failed: %v", err)
		}
		if task.Status != model.StatusGoLiveAll {
			t.Fatalf("expected status %d, got %d", model.StatusGoLiveAll, task.Status)
		}
		if got := spy.getTaskCalls.Load(); got != 2 {
			t.Fatalf("expected 2 underlying GetTask calls after invalidation, got %d", got)
		}
	})
}
